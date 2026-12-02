package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/JimWen/secfabric/internal/audit"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

// Error is safe to expose; database and credential errors are never wrapped into it.
type Error struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Status  int            `json:"-"`
	Details map[string]any `json:"details,omitempty"`
}

func (e *Error) Error() string { return e.Message }
func Invalid(message string) error {
	return &Error{Code: "SF_INVALID_ARGUMENT", Message: message, Status: 400}
}
func Forbidden() error {
	return &Error{Code: "SF_FORBIDDEN", Message: "Permission denied", Status: 403}
}
func Unauthenticated() error {
	return &Error{Code: "SF_UNAUTHENTICATED", Message: "Authentication failed", Status: 401}
}
func NotFound() error {
	return &Error{Code: "SF_NOT_FOUND", Message: "Resource not found", Status: 404}
}
func Conflict(message string) error {
	return &Error{Code: "SF_CONFLICT", Message: message, Status: 409}
}
func SafeError(err error) error {
	if err == nil {
		return nil
	}
	var safe *Error
	if errors.As(err, &safe) {
		return safe
	}
	return &Error{Code: "SF_INTERNAL", Message: "Operation could not be completed", Status: 500}
}

type RequestInfo struct{ IP, UserAgent, RequestID string }
type requestInfoKey struct{}

func WithRequestInfo(ctx context.Context, info RequestInfo) context.Context {
	return context.WithValue(ctx, requestInfoKey{}, info)
}
func RequestInfoFromContext(ctx context.Context) RequestInfo {
	info, _ := ctx.Value(requestInfoKey{}).(RequestInfo)
	return info
}
func New(db *gorm.DB, config Config, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	if config.SessionIdleTimeout <= 0 {
		config.SessionIdleTimeout = 2 * time.Hour
	}
	if config.SessionAbsoluteTimeout <= 0 {
		config.SessionAbsoluteTimeout = 12 * time.Hour
	}
	if config.LoginMaxFailures <= 0 {
		config.LoginMaxFailures = 10
	}
	if config.LoginLockDuration <= 0 {
		config.LoginLockDuration = 15 * time.Minute
	}
	return &Service{db: db, config: config, now: now, verifyPassword: verifyLoginPassword}
}
func (s *Service) Now() time.Time { return s.now().UTC().Truncate(time.Microsecond) }

// ReadSnapshot runs a read-only snapshot transaction without acquiring the
// global identity write lock. On PostgreSQL it uses REPEATABLE READ so multi-row
// scans (such as full-chain audit verification) see one consistent snapshot.
func (s *Service) ReadSnapshot(ctx context.Context, fn func(*gorm.DB) error) error {
	opts := &sql.TxOptions{ReadOnly: true}
	if s.db.Dialector.Name() == "postgres" {
		opts.Isolation = sql.LevelRepeatableRead
	}
	return SafeError(s.db.WithContext(ctx).Transaction(fn, opts))
}

// Transaction serializes identity state changes before any reads. PostgreSQL's
// transaction lock covers replicas; SQLite's single metadata connection covers
// this process. The identity lock always precedes the audit append lock.
func (s *Service) Transaction(ctx context.Context, fn func(*gorm.DB) error) error {
	return SafeError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockIdentity(tx); err != nil {
			return err
		}
		return fn(tx)
	}))
}

// WithActor rebuilds a context principal from persisted credentials inside the
// same transaction as authorization and mutation, preventing stale privilege use.
func (s *Service) WithActor(ctx context.Context, permission string, allowPasswordChange bool, fn func(*gorm.DB, *rbac.Principal) error) error {
	return s.Transaction(ctx, func(tx *gorm.DB) error {
		actor, ok := rbac.PrincipalFromContext(ctx)
		if !ok {
			return Unauthenticated()
		}
		current, err := s.resolveContextActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		if current.MustChangePassword && !allowPasswordChange {
			return &Error{Code: "SF_PASSWORD_CHANGE_REQUIRED", Message: "Password change required", Status: 403}
		}
		if permission != "" {
			if !current.Permissions.Has(permission) {
				return Forbidden()
			}
			current = current.WithScope(current.ScopeFor(permission))
		}
		return fn(tx, current)
	})
}
func (s *Service) RecordTx(ctx context.Context, tx *gorm.DB, p *rbac.Principal, action, kind string, id int64, result string) error {
	info := RequestInfoFromContext(ctx)
	event := audit.Event{TS: s.Now(), ActorKind: "system", Action: action, ResourceKind: kind, Result: result, IP: info.IP, RequestID: info.RequestID}
	if id != 0 {
		event.ResourceID = strconv.FormatInt(id, 10)
	}
	if p != nil {
		event.ActorKind = p.Kind
		event.ActorID = p.UserID
		event.ActorName = p.Username
	}
	return audit.New(s.db).RecordTx(ctx, tx, event)
}
func PublicUser(user model.User) User {
	return User{user.ID, user.Username, user.DisplayName, user.Email, user.Status, user.MustChangePassword, user.CreatedAt, user.UpdatedAt, user.LastLoginAt}
}
func RandomSecret() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", SafeError(err)
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}
func tokenHash(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}
func validOpaque(value string) bool {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(value)
	return err == nil && len(raw) == 32
}
func (s *Service) resolveUser(tx *gorm.DB, id int64) (*rbac.Principal, error) {
	var user model.User
	if err := tx.First(&user, id).Error; err != nil {
		return nil, missingAs(err, Unauthenticated())
	}
	if user.Status != "active" {
		return nil, Unauthenticated()
	}
	var bindings []model.RoleBinding
	if err := tx.Where("user_id = ?", id).Find(&bindings).Error; err != nil {
		return nil, err
	}
	permissions := rbac.NewPermissionSet()
	selectors := make([]*rbac.Selector, 0, len(bindings))
	byPermission := make(map[string][]*rbac.Selector)
	for _, binding := range bindings {
		var role model.Role
		if err := tx.First(&role, binding.RoleID).Error; err != nil {
			return nil, err
		}
		var values []string
		if err := json.Unmarshal([]byte(role.Permissions), &values); err != nil {
			return nil, err
		}
		raw := ""
		if binding.Scope != nil {
			raw = *binding.Scope
		}
		selector, err := rbac.ParseSelector(raw)
		if err != nil {
			return nil, err
		}
		rolePerms := rbac.NewPermissionSet(values...)
		permissions = permissions.Union(rolePerms)
		selectors = append(selectors, selector)
		for perm := range rolePerms {
			byPermission[perm] = append(byPermission[perm], selector)
		}
	}
	permScopes := make(map[string]rbac.Scope, len(byPermission))
	for perm, list := range byPermission {
		permScopes[perm] = rbac.UnionScopes(list...)
	}
	return &rbac.Principal{UserID: user.ID, Username: user.Username, Permissions: permissions, Scope: rbac.UnionScopes(selectors...), PermissionScopes: permScopes, MustChangePassword: user.MustChangePassword}, nil
}
func (s *Service) resolveActor(tx *gorm.DB, actor *rbac.Principal) (*rbac.Principal, error) {
	if actor.Kind == rbac.KindToken {
		var token model.APIToken
		if err := tx.Where("id = ? AND user_id = ?", actor.TokenID, actor.UserID).First(&token).Error; err != nil {
			return nil, missingAs(err, Unauthenticated())
		}
		return s.tokenPrincipal(tx, token)
	}
	if actor.Kind != rbac.KindSession {
		return nil, Unauthenticated()
	}
	var session model.Session
	if err := tx.Where("id = ? AND user_id = ?", actor.SessionID, actor.UserID).First(&session).Error; err != nil {
		return nil, missingAs(err, Unauthenticated())
	}
	return s.sessionPrincipal(tx, session)
}

func lockIdentity(tx *gorm.DB) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	return tx.Exec("SELECT pg_advisory_xact_lock(?)", int64(0x53464944454e54)).Error
}
func missingAs(err, replacement error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return replacement
	}
	return err
}
