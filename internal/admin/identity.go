package admin

import (
	"context"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

type BindingUser struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

// BindingUser intentionally exposes only identity confirmation fields and exact matches.
func (s *Service) BindingUser(ctx context.Context, username string) (BindingUser, error) {
	var result BindingUser
	err := s.auth.WithActor(ctx, rbac.RoleManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if err := auth.ValidateName(username); err != nil {
			return err
		}
		var user model.User
		if err := tx.Where("username = ?", username).First(&user).Error; err != nil {
			return lookupError(err)
		}
		result = BindingUser{user.ID, user.Username, user.DisplayName}
		return nil
	})
	return result, err
}
func (s *Service) initialRoles(ctx context.Context, tx *gorm.DB, p *rbac.Principal, userID int64, roles []int64) error {
	if len(roles) == 0 {
		return nil
	}
	if !p.Permissions.Has(rbac.RoleManage) {
		return auth.Forbidden()
	}
	seen := map[int64]bool{}
	for _, id := range roles {
		if seen[id] {
			continue
		}
		seen[id] = true
		if _, err := loadRole(tx, id); err != nil {
			return err
		}
		row := model.RoleBinding{UserID: userID, RoleID: id, CreatedAt: s.auth.Now()}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := s.auth.RecordTx(ctx, tx, p, "binding.create", "binding", row.ID, "success"); err != nil {
			return err
		}
	}
	return nil
}

type UserOverview struct {
	Sessions int64 `json:"sessions"`
	Tokens   int64 `json:"tokens"`
}

func (s *Service) UserOverview(ctx context.Context, id int64) (UserOverview, error) {
	var result UserOverview
	err := s.auth.WithActor(ctx, rbac.UserManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if _, err := loadUser(tx, id); err != nil {
			return err
		}
		now := s.auth.Now()
		if err := tx.Model(&model.Session{}).Where("user_id = ? AND revoked_at IS NULL AND expires_at > ? AND last_seen_at > ?", id, now, now.Add(-s.auth.SessionIdleTimeout())).Count(&result.Sessions).Error; err != nil {
			return err
		}
		return tx.Model(&model.APIToken{}).Where("user_id = ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > ?)", id, now).Count(&result.Tokens).Error
	})
	return result, err
}
