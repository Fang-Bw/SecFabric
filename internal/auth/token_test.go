package auth

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func (f *fixture) ready(t *testing.T) context.Context {
	t.Helper()
	f.bootstrap(t)
	ctx, _ := f.login(t)
	require.NoError(t, f.s.ChangePassword(ctx, fakePassword, "fake-changed-password"))
	return ctx
}
func TestTokenStoredHashSubsetScopeAndCurrentPermissions(t *testing.T) {
	f := setup(t)
	ctx := f.ready(t)
	created, err := f.s.CreateToken(ctx, CreateTokenInput{Name: "automation", Scopes: []string{rbac.DeviceRead}, Selector: `{"labels":{"zone":["boundary"]}}`})
	require.NoError(t, err)
	require.Len(t, created.Secret, 47)
	require.Equal(t, "sfp_", created.Secret[:4])
	require.Equal(t, created.Secret[:8], created.Token.Prefix)
	var stored model.APIToken
	require.NoError(t, f.db.First(&stored, created.Token.ID).Error)
	require.Equal(t, tokenHash(created.Secret), stored.TokenHash)
	require.NotEqual(t, created.Secret, stored.TokenHash)
	p, err := f.s.AuthenticateToken(context.Background(), created.Secret)
	require.NoError(t, err)
	require.Equal(t, []string{rbac.DeviceRead}, p.Permissions.List())
	require.True(t, p.Scope.Matches(map[string]string{"zone": "boundary"}))
	require.False(t, p.Scope.Matches(map[string]string{"zone": "internal"}))
	list, err := f.s.Tokens(ctx, false)
	require.NoError(t, err)
	require.Len(t, list, 1)
	bytes, _ := json.Marshal(list)
	require.NotContains(t, string(bytes), created.Secret)
	require.NotContains(t, string(bytes), stored.TokenHash)
	tokenCtx := rbac.WithPrincipal(context.Background(), p)
	_, err = f.s.CreateToken(tokenCtx, CreateTokenInput{Name: "escalation", Scopes: []string{rbac.UserManage}})
	require.Error(t, err)
	child, err := f.s.CreateToken(tokenCtx, CreateTokenInput{Name: "child", Scopes: []string{rbac.DeviceRead}})
	require.NoError(t, err)
	cp, err := f.s.AuthenticateToken(context.Background(), child.Secret)
	require.NoError(t, err)
	require.False(t, cp.Scope.Matches(map[string]string{"zone": "internal"}))
	require.True(t, cp.Scope.Matches(map[string]string{"zone": "boundary"}))
	_, err = f.s.CreateToken(tokenCtx, CreateTokenInput{Name: "empty-intersection", Scopes: []string{rbac.DeviceRead}, Selector: `{"labels":{"zone":["internal"]}}`})
	require.Error(t, err)
	require.NoError(t, f.db.Model(&model.Role{}).Where("name = ?", "admin").Update("permissions", `["package:read"]`).Error)
	p, err = f.s.AuthenticateToken(context.Background(), created.Secret)
	require.NoError(t, err)
	require.Empty(t, p.Permissions)
	require.NoError(t, f.db.Model(&model.Role{}).Where("name = ?", "admin").Update("permissions", `["device:read","user:manage"]`).Error)
	p, err = f.s.AuthenticateToken(context.Background(), created.Secret)
	require.NoError(t, err)
	require.Equal(t, []string{rbac.DeviceRead}, p.Permissions.List())
	require.NoError(t, f.db.Where("user_id = ?", p.UserID).Delete(&model.RoleBinding{}).Error)
	p, err = f.s.AuthenticateToken(context.Background(), created.Secret)
	require.NoError(t, err)
	require.False(t, p.Scope.All)
	require.Empty(t, p.Scope.Selectors)
}
func TestTokenExpiryDisableRevokeAndPasswordChange(t *testing.T) {
	f := setup(t)
	ctx := f.ready(t)
	expiry := f.now.Add(time.Hour)
	created, err := f.s.CreateToken(ctx, CreateTokenInput{Name: "expires", Scopes: []string{rbac.DeviceRead}, ExpiresAt: &expiry})
	require.NoError(t, err)
	f.now = expiry
	_, err = f.s.AuthenticateToken(context.Background(), created.Secret)
	require.Error(t, err)
	created, err = f.s.CreateToken(ctx, CreateTokenInput{Name: "disabled", Scopes: []string{rbac.DeviceRead}})
	require.NoError(t, err)
	require.NoError(t, f.db.Model(&model.User{}).Where("username = ?", "admin").Update("status", "disabled").Error)
	_, err = f.s.AuthenticateToken(context.Background(), created.Secret)
	require.Error(t, err)
	require.NoError(t, f.db.Model(&model.User{}).Where("username = ?", "admin").Update("status", "active").Error)
	require.NoError(t, f.s.RevokeToken(ctx, created.Token.ID, false))
	_, err = f.s.AuthenticateToken(context.Background(), created.Secret)
	require.Error(t, err)
	created, err = f.s.CreateToken(ctx, CreateTokenInput{Name: "revoked-by-change", Scopes: []string{rbac.DeviceRead}})
	require.NoError(t, err)
	require.NoError(t, f.s.ChangePassword(ctx, "fake-changed-password", "fake-another-password"))
	_, err = f.s.AuthenticateToken(context.Background(), created.Secret)
	require.Error(t, err)
}
func TestTokenRejectsInvalidInputAndForcedPasswordChange(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	ctx, _ := f.login(t)
	_, err := f.s.CreateToken(ctx, CreateTokenInput{Name: "premature"})
	require.Error(t, err)
	var safe *Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_PASSWORD_CHANGE_REQUIRED", safe.Code)
	_, err = f.s.Sessions(ctx)
	require.Error(t, err)
	require.NoError(t, f.s.ChangePassword(ctx, fakePassword, "fake-changed-password"))
	past := f.now
	for _, input := range []CreateTokenInput{{Name: ""}, {Name: "bad-permission", Scopes: []string{"unknown:secret"}}, {Name: "bad-selector", Selector: `{"labels":{"zone":"boundary"}}`}, {Name: "bad-expiry", ExpiresAt: &past}} {
		_, err := f.s.CreateToken(ctx, input)
		require.Error(t, err)
	}
	for _, secret := range []string{"", "sfp_fake", "Bearer sfp_fake"} {
		_, err := f.s.AuthenticateToken(context.Background(), secret)
		require.Error(t, err)
	}
}

func TestChildTokenCannotOutliveParentExpiryAndLastUsedIsThrottled(t *testing.T) {
	f := setup(t)
	ctx := f.ready(t)
	parentExpiry := f.now.Add(time.Hour)
	parent, err := f.s.CreateToken(ctx, CreateTokenInput{Name: "short-lived", Scopes: []string{rbac.DeviceRead}, ExpiresAt: &parentExpiry})
	require.NoError(t, err)
	p, err := f.s.AuthenticateToken(context.Background(), parent.Secret)
	require.NoError(t, err)
	var stored model.APIToken
	require.NoError(t, f.db.First(&stored, parent.Token.ID).Error)
	require.NotNil(t, stored.LastUsedAt)
	firstUsed := *stored.LastUsedAt

	// Within 1 minute, last_used_at is throttled (no unnecessary write lock).
	f.now = f.now.Add(30 * time.Second)
	_, err = f.s.AuthenticateToken(context.Background(), parent.Secret)
	require.NoError(t, err)
	require.NoError(t, f.db.First(&stored, parent.Token.ID).Error)
	require.Equal(t, firstUsed, *stored.LastUsedAt)

	// After 1 minute, last_used_at advances.
	f.now = f.now.Add(31 * time.Second)
	p, err = f.s.AuthenticateToken(context.Background(), parent.Secret)
	require.NoError(t, err)
	require.NoError(t, f.db.First(&stored, parent.Token.ID).Error)
	require.True(t, stored.LastUsedAt.After(firstUsed))

	// Child token cannot omit expiry or exceed parent's expiry.
	tokenCtx := rbac.WithPrincipal(context.Background(), p)
	_, err = f.s.CreateToken(tokenCtx, CreateTokenInput{Name: "permanent-child", Scopes: []string{rbac.DeviceRead}})
	require.Error(t, err)
	tooLate := parentExpiry.Add(time.Minute)
	_, err = f.s.CreateToken(tokenCtx, CreateTokenInput{Name: "longer-child", Scopes: []string{rbac.DeviceRead}, ExpiresAt: &tooLate})
	require.Error(t, err)
	shorter := parentExpiry.Add(-10 * time.Minute)
	child, err := f.s.CreateToken(tokenCtx, CreateTokenInput{Name: "bounded-child", Scopes: []string{rbac.DeviceRead}, ExpiresAt: &shorter})
	require.NoError(t, err)
	require.NotNil(t, child.Token.ExpiresAt)
}

func TestCrossBindingScopeDoesNotBleedAcrossPermissions(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	var viewerRole, operatorRole model.Role
	require.NoError(t, f.db.Where("name = ?", "viewer").First(&viewerRole).Error)
	require.NoError(t, f.db.Where("name = ?", "operator").First(&operatorRole).Error)
	// Create a user with viewer@all + operator@staging.
	hash, err := HashPassword(fakePassword)
	require.NoError(t, err)
	user := model.User{Username: "mixed", PasswordHash: hash, Status: "active", CreatedAt: f.now, UpdatedAt: f.now}
	require.NoError(t, f.db.Create(&user).Error)
	staging := `{"labels":{"zone":["staging"]}}`
	require.NoError(t, f.db.Create(&model.RoleBinding{UserID: user.ID, RoleID: viewerRole.ID, Scope: nil, CreatedAt: f.now}).Error)
	require.NoError(t, f.db.Create(&model.RoleBinding{UserID: user.ID, RoleID: operatorRole.ID, Scope: &staging, CreatedAt: f.now}).Error)

	session, err := f.s.Login(context.Background(), "mixed", fakePassword)
	require.NoError(t, err)
	principal, err := f.s.AuthenticateSession(context.Background(), session.SessionToken)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), principal)
	// Display union scope (/auth/me) remains All, while WithActor narrows
	// each permission strictly to the bindings that conferred it.
	me, err := f.s.Current(ctx)
	require.NoError(t, err)
	require.True(t, me.Scope.All)

	require.NoError(t, f.s.WithActor(ctx, rbac.DeviceRead, false, func(_ *gorm.DB, p *rbac.Principal) error {
		require.True(t, p.Scope.Matches(map[string]string{"zone": "prod"}))
		return nil
	}))
	require.NoError(t, f.s.WithActor(ctx, rbac.ChangeCreate, false, func(_ *gorm.DB, p *rbac.Principal) error {
		require.True(t, p.Scope.Matches(map[string]string{"zone": "staging"}))
		require.False(t, p.Scope.Matches(map[string]string{"zone": "prod"}))
		return nil
	}))

	// Token with only change:create and no selector still inherits staging-only scope.
	tok, err := f.s.CreateToken(ctx, CreateTokenInput{Name: "op-token", Scopes: []string{rbac.ChangeCreate}})
	require.NoError(t, err)
	tp, err := f.s.AuthenticateToken(context.Background(), tok.Secret)
	require.NoError(t, err)
	tCtx := rbac.WithPrincipal(context.Background(), tp)
	require.NoError(t, f.s.WithActor(tCtx, rbac.ChangeCreate, false, func(_ *gorm.DB, p *rbac.Principal) error {
		require.True(t, p.Scope.Matches(map[string]string{"zone": "staging"}))
		require.False(t, p.Scope.Matches(map[string]string{"zone": "prod"}))
		return nil
	}))
}
