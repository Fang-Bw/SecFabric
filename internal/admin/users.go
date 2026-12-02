package admin

import (
	"context"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

func (s *Service) Users(ctx context.Context, input ListInput) (Page[auth.User], error) {
	input, err := normalizeList(input)
	if err != nil {
		return Page[auth.User]{}, err
	}
	result := newPage[auth.User](input)
	err = s.auth.WithActor(ctx, rbac.UserManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		query := tx.Model(&model.User{})
		if input.Keyword != "" {
			pattern := "%" + escapeLike(input.Keyword) + "%"
			query = query.Where("LOWER(username) LIKE LOWER(?) ESCAPE '!' OR LOWER(display_name) LIKE LOWER(?) ESCAPE '!' OR LOWER(email) LIKE LOWER(?) ESCAPE '!'", pattern, pattern, pattern)
		}
		if err := query.Count(&result.Total).Error; err != nil {
			return err
		}
		var users []model.User
		if err := query.Order("id ASC").Offset((input.Page - 1) * input.PageSize).Limit(input.PageSize).Find(&users).Error; err != nil {
			return err
		}
		for _, user := range users {
			result.Items = append(result.Items, auth.PublicUser(user))
		}
		return nil
	})
	return result, err
}
func (s *Service) User(ctx context.Context, id int64) (auth.User, error) {
	var result auth.User
	err := s.auth.WithActor(ctx, rbac.UserManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		user, err := loadUser(tx, id)
		if err != nil {
			return err
		}
		result = auth.PublicUser(user)
		return nil
	})
	return result, err
}
func (s *Service) CreateUser(ctx context.Context, input CreateUserInput) (UserCredential, error) {
	var result UserCredential
	err := s.auth.WithActor(ctx, rbac.UserManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if err := auth.ValidateName(input.Username); err != nil {
			return err
		}
		if err := validateProfile(input.DisplayName, input.Email); err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&model.User{}).Where("username = ?", input.Username).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return auth.Conflict("Username already exists")
		}
		hash, temporary, err := s.newPassword(input.Username, input.Password)
		if err != nil {
			return err
		}
		user := model.User{Username: input.Username, DisplayName: input.DisplayName, Email: input.Email, PasswordHash: hash, Status: "active", MustChangePassword: true, CreatedAt: s.auth.Now(), UpdatedAt: s.auth.Now()}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		if err := s.auth.RecordTx(ctx, tx, p, "user.create", "user", user.ID, "success"); err != nil {
			return err
		}
		if err := s.initialRoles(ctx, tx, p, user.ID, input.RoleIDs); err != nil {
			return err
		}
		result = UserCredential{auth.PublicUser(user), temporary}
		return nil
	})
	if err != nil {
		return UserCredential{}, err
	}
	return result, nil
}
func (s *Service) UpdateUser(ctx context.Context, id int64, input UpdateUserInput) (auth.User, error) {
	var result auth.User
	err := s.auth.WithActor(ctx, rbac.UserManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		user, err := loadUser(tx, id)
		if err != nil {
			return err
		}
		wasAdmin, err := hasAdmin(tx, id)
		if err != nil {
			return err
		}
		if input.DisplayName != nil {
			user.DisplayName = *input.DisplayName
		}
		if input.Email != nil {
			user.Email = *input.Email
		}
		if input.Status != nil {
			user.Status = *input.Status
		}
		if err := validateProfile(user.DisplayName, user.Email); err != nil {
			return err
		}
		if user.Status != "active" && user.Status != "disabled" {
			return auth.Invalid("Status must be active or disabled")
		}
		if user.ID == p.UserID && user.Status == "disabled" {
			return auth.Conflict("You cannot disable your own account")
		}
		updates := map[string]any{"display_name": user.DisplayName, "email": user.Email, "status": user.Status, "updated_at": s.auth.Now()}
		if err := tx.Model(&user).Updates(updates).Error; err != nil {
			return err
		}
		if err := preserveAdmin(tx, wasAdmin); err != nil {
			return err
		}
		if err := s.revokeDisabled(tx, user); err != nil {
			return err
		}
		if err := s.auth.RecordTx(ctx, tx, p, "user.update", "user", id, "success"); err != nil {
			return err
		}
		result = auth.PublicUser(user)
		return nil
	})
	return result, err
}
func (s *Service) DeleteUser(ctx context.Context, id int64) error {
	return s.auth.WithActor(ctx, rbac.UserManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if id == p.UserID {
			return auth.Conflict("You cannot delete your own account")
		}
		user, err := loadUser(tx, id)
		if err != nil {
			return err
		}
		wasAdmin, err := hasAdmin(tx, id)
		if err != nil {
			return err
		}
		if err := tx.Delete(&user).Error; err != nil {
			return err
		}
		if err := preserveAdmin(tx, wasAdmin); err != nil {
			return err
		}
		return s.auth.RecordTx(ctx, tx, p, "user.delete", "user", id, "success")
	})
}
func (s *Service) ResetPassword(ctx context.Context, id int64) (UserCredential, error) {
	var result UserCredential
	err := s.auth.WithActor(ctx, rbac.UserManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		user, err := loadUser(tx, id)
		if err != nil {
			return err
		}
		password, err := s.auth.NewPassword(user.Username)
		if err != nil {
			return err
		}
		if err := s.auth.ValidatePassword(user.Username, password); err != nil {
			return err
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			return err
		}
		if err := tx.Model(&user).Updates(map[string]any{"password_hash": hash, "must_change_password": true, "failed_attempts": 0, "locked_until": nil, "updated_at": s.auth.Now()}).Error; err != nil {
			return err
		}
		if err := s.auth.RevokeCredentialsTx(tx, id, 0); err != nil {
			return err
		}
		if err := s.auth.RecordTx(ctx, tx, p, "user.password.reset", "user", id, "success"); err != nil {
			return err
		}
		result = UserCredential{auth.PublicUser(user), password}
		return nil
	})
	if err != nil {
		return UserCredential{}, err
	}
	return result, nil
}

func (s *Service) newPassword(username, password string) (string, string, error) {
	temporary := ""
	if password == "" {
		var err error
		password, err = s.auth.NewPassword(username)
		if err != nil {
			return "", "", err
		}
		temporary = password
	}
	if err := s.auth.ValidatePassword(username, password); err != nil {
		return "", "", err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", "", auth.Invalid("Password must contain between 1 and 1024 bytes")
	}
	return hash, temporary, nil
}
func (s *Service) revokeDisabled(tx *gorm.DB, user model.User) error {
	if user.Status != "disabled" {
		return nil
	}
	return s.auth.RevokeCredentialsTx(tx, user.ID, 0)
}
