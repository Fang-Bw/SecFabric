package auth

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

type CreateTokenInput struct {
	Name      string
	Scopes    []string
	Selector  string
	ExpiresAt *time.Time
}
type Token struct {
	ID         int64          `json:"id"`
	UserID     int64          `json:"userId"`
	Name       string         `json:"name"`
	Prefix     string         `json:"prefix"`
	Scopes     []string       `json:"scopes"`
	Selector   *rbac.Selector `json:"selector"`
	ExpiresAt  *time.Time     `json:"expiresAt"`
	LastUsedAt *time.Time     `json:"lastUsedAt"`
	RevokedAt  *time.Time     `json:"revokedAt"`
	CreatedAt  time.Time      `json:"createdAt"`
}
type CreatedToken struct {
	Token  Token  `json:"token"`
	Secret string `json:"secret"`
}

func (s *Service) CreateToken(ctx context.Context, input CreateTokenInput) (CreatedToken, error) {
	var created CreatedToken
	err := s.WithActor(ctx, "", false, func(tx *gorm.DB, p *rbac.Principal) error {
		if strings.TrimSpace(input.Name) == "" || len(input.Name) > 128 {
			return Invalid("Token name must contain 1–128 bytes")
		}
		if err := rbac.ValidatePermissions(input.Scopes); err != nil {
			return Invalid("Unknown permission")
		}
		requested := rbac.NewPermissionSet(input.Scopes...)
		if !p.Permissions.ContainsAll(requested) {
			return Forbidden()
		}
		if input.ExpiresAt != nil && !input.ExpiresAt.After(s.Now()) {
			return Invalid("Token expiry must be in the future")
		}
		selector, err := rbac.ParseSelector(input.Selector)
		if err != nil {
			return Invalid("Invalid token selector")
		}
		selector, err = s.childConstraints(tx, p, selector, input.ExpiresAt)
		if err != nil {
			return err
		}
		selectorJSON, err := encodeSelector(selector)
		if err != nil {
			return err
		}
		secret, err := RandomSecret()
		if err != nil {
			return err
		}
		secret = "sfp_" + secret
		scopes, err := json.Marshal(requested.List())
		if err != nil {
			return err
		}
		row := model.APIToken{UserID: p.UserID, Name: input.Name, Prefix: secret[:8], TokenHash: tokenHash(secret), Scopes: string(scopes), Selector: selectorJSON, ExpiresAt: input.ExpiresAt, CreatedAt: s.Now()}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := s.RecordTx(ctx, tx, p, "token.create", "token", row.ID, "success"); err != nil {
			return err
		}
		public, err := publicToken(row)
		if err != nil {
			return err
		}
		created = CreatedToken{public, secret}
		return nil
	})
	if err != nil {
		return CreatedToken{}, err
	}
	return created, nil
}
func encodeSelector(selector *rbac.Selector) (*string, error) {
	if selector == nil {
		return nil, nil
	}
	bytes, err := json.Marshal(selector)
	if err != nil {
		return nil, err
	}
	value := string(bytes)
	return &value, nil
}
func parseStoredSelector(value *string) (*rbac.Selector, error) {
	if value == nil {
		return nil, nil
	}
	return rbac.ParseSelector(*value)
}
func (s *Service) childConstraints(tx *gorm.DB, p *rbac.Principal, requested *rbac.Selector, expiresAt *time.Time) (*rbac.Selector, error) {
	if p.Kind != rbac.KindToken {
		return requested, nil
	}
	var parent model.APIToken
	if err := tx.First(&parent, p.TokenID).Error; err != nil {
		return nil, err
	}
	if parent.ExpiresAt != nil && (expiresAt == nil || expiresAt.After(*parent.ExpiresAt)) {
		return nil, Invalid("Child token expiry must not exceed the caller's token expiry")
	}
	restriction, err := parseStoredSelector(parent.Selector)
	if err != nil {
		return nil, err
	}
	if restriction == nil {
		return requested, nil
	}
	if requested == nil {
		return restriction, nil
	}
	intersection := rbac.UnionScopes(restriction).Intersect(requested)
	if len(intersection.Selectors) == 0 {
		return nil, Invalid("Token selector has no overlap with the caller's selector")
	}
	return &intersection.Selectors[0], nil
}
func publicToken(row model.APIToken) (Token, error) {
	var scopes []string
	if err := json.Unmarshal([]byte(row.Scopes), &scopes); err != nil {
		return Token{}, err
	}
	selector, err := parseStoredSelector(row.Selector)
	if err != nil {
		return Token{}, err
	}
	return Token{row.ID, row.UserID, row.Name, row.Prefix, rbac.NewPermissionSet(scopes...).List(), selector, row.ExpiresAt, row.LastUsedAt, row.RevokedAt, row.CreatedAt}, nil
}
func (s *Service) tokenPrincipal(tx *gorm.DB, row model.APIToken) (*rbac.Principal, error) {
	if row.RevokedAt != nil || (row.ExpiresAt != nil && !s.Now().Before(*row.ExpiresAt)) {
		return nil, Unauthenticated()
	}
	p, err := s.resolveUser(tx, row.UserID)
	if err != nil {
		return nil, err
	}
	var scopes []string
	if err := json.Unmarshal([]byte(row.Scopes), &scopes); err != nil {
		return nil, err
	}
	selector, err := parseStoredSelector(row.Selector)
	if err != nil {
		return nil, err
	}
	p.Kind = rbac.KindToken
	p.TokenID = row.ID
	p.Permissions = p.Permissions.Intersect(rbac.NewPermissionSet(scopes...))
	p.Scope = p.Scope.Intersect(selector)
	nextScopes := make(map[string]rbac.Scope, len(p.Permissions))
	for perm := range p.Permissions {
		nextScopes[perm] = p.ScopeFor(perm).Intersect(selector)
	}
	p.PermissionScopes = nextScopes
	return p, nil
}

const tokenActivityInterval = time.Minute

func (s *Service) AuthenticateToken(ctx context.Context, secret string) (*rbac.Principal, error) {
	if !strings.HasPrefix(secret, "sfp_") || !validOpaque(strings.TrimPrefix(secret, "sfp_")) {
		return nil, Unauthenticated()
	}
	var row model.APIToken
	var principal *rbac.Principal
	if err := s.ReadSnapshot(ctx, func(tx *gorm.DB) error {
		if err := tx.Where("token_hash = ?", tokenHash(secret)).First(&row).Error; err != nil {
			return missingAs(err, Unauthenticated())
		}
		var err error
		principal, err = s.tokenPrincipal(tx, row)
		return err
	}); err != nil {
		return nil, err
	}
	now := s.Now()
	if row.LastUsedAt != nil && !now.Before(*row.LastUsedAt) && now.Sub(*row.LastUsedAt) < tokenActivityInterval {
		return principal, nil
	}
	err := s.Transaction(ctx, func(tx *gorm.DB) error {
		// Revalidate after acquiring the identity lock so a revoked or expired
		// token is never updated or accepted across concurrent requests.
		if err := tx.First(&row, row.ID).Error; err != nil {
			return missingAs(err, Unauthenticated())
		}
		var err error
		principal, err = s.tokenPrincipal(tx, row)
		if err != nil {
			return err
		}
		now := s.Now()
		if row.LastUsedAt != nil && !now.Before(*row.LastUsedAt) && now.Sub(*row.LastUsedAt) < tokenActivityInterval {
			return nil
		}
		return tx.Model(&row).Update("last_used_at", now).Error
	})
	if err != nil {
		return nil, err
	}
	return principal, nil
}
func (s *Service) Tokens(ctx context.Context, all bool) ([]Token, error) {
	result := []Token{}
	permission := ""
	if all {
		permission = rbac.TokenManage
	}
	err := s.WithActor(ctx, permission, false, func(tx *gorm.DB, p *rbac.Principal) error {
		query := tx.Model(&model.APIToken{})
		if !all {
			query = query.Where("user_id = ?", p.UserID)
		}
		var rows []model.APIToken
		if err := query.Order("id DESC").Find(&rows).Error; err != nil {
			return err
		}
		var err error
		result, err = publicTokens(rows)
		return err
	})
	return result, err
}
func (s *Service) RevokeToken(ctx context.Context, id int64, all bool) error {
	permission := ""
	if all {
		permission = rbac.TokenManage
	}
	return s.WithActor(ctx, permission, false, func(tx *gorm.DB, p *rbac.Principal) error {
		query := tx.Where("id = ?", id)
		if !all {
			query = query.Where("user_id = ?", p.UserID)
		}
		var row model.APIToken
		if err := query.First(&row).Error; err != nil {
			return missingAs(err, NotFound())
		}
		if err := tx.Model(&row).Update("revoked_at", s.Now()).Error; err != nil {
			return err
		}
		return s.RecordTx(ctx, tx, p, "token.revoke", "token", id, "success")
	})
}

func publicTokens(rows []model.APIToken) ([]Token, error) {
	result := make([]Token, 0, len(rows))
	for _, row := range rows {
		value, err := publicToken(row)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}
