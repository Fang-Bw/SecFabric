package auth

import (
	"context"
	"regexp"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

var validName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)

func ValidateName(value string) error {
	if !validName.MatchString(value) {
		return Invalid("Name must be 1–64 letters, numbers, dots, underscores or hyphens")
	}
	return nil
}
func (s *Service) Bootstrap(ctx context.Context, password string, output func(string)) (bool, error) {
	created := false
	generated := ""
	err := s.Transaction(ctx, func(tx *gorm.DB) error {
		if err := rbac.SyncBuiltinRoles(ctx, tx); err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&model.User{}).Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return nil
		}
		_, secret, err := s.createAdminTx(ctx, tx, "admin", password)
		if err != nil {
			return err
		}
		generated = secret
		created = true
		return nil
	})
	if err != nil {
		return false, err
	}
	if created && generated != "" && output != nil {
		output(generated)
	}
	return created, nil
}

// CreateAdmin is a trusted CLI/startup entry point; HTTP handlers must use the
// permission-checked administration service instead. Empty password is random.
func (s *Service) CreateAdmin(ctx context.Context, username, password string) (User, string, error) {
	var user User
	var secret string
	err := s.Transaction(ctx, func(tx *gorm.DB) error {
		if err := rbac.SyncBuiltinRoles(ctx, tx); err != nil {
			return err
		}
		var err error
		user, secret, err = s.createAdminTx(ctx, tx, username, password)
		return err
	})
	if err != nil {
		return User{}, "", err
	}
	return user, secret, nil
}
func (s *Service) createAdminTx(ctx context.Context, tx *gorm.DB, username, password string) (User, string, error) {
	if err := ValidateName(username); err != nil {
		return User{}, "", err
	}
	var count int64
	if err := tx.Model(&model.User{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return User{}, "", err
	}
	if count > 0 {
		return User{}, "", Conflict("Username already exists")
	}
	generated := ""
	if password == "" {
		var err error
		password, err = s.NewPassword(username)
		if err != nil {
			return User{}, "", err
		}
		generated = password
	}
	if err := s.ValidatePassword(username, password); err != nil {
		return User{}, "", err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return User{}, "", Invalid("Password must contain between 1 and 1024 bytes")
	}
	user := model.User{Username: username, PasswordHash: hash, Status: "active", MustChangePassword: true, CreatedAt: s.Now(), UpdatedAt: s.Now()}
	if err := tx.Create(&user).Error; err != nil {
		return User{}, "", err
	}
	var role model.Role
	if err := tx.Where("name = ? AND builtin = ?", "admin", true).First(&role).Error; err != nil {
		return User{}, "", err
	}
	if err := tx.Create(&model.RoleBinding{UserID: user.ID, RoleID: role.ID, CreatedAt: s.Now()}).Error; err != nil {
		return User{}, "", err
	}
	if err := s.RecordTx(ctx, tx, nil, "user.create", "user", user.ID, "success"); err != nil {
		return User{}, "", err
	}
	if err := s.RecordTx(ctx, tx, nil, "binding.create", "user", user.ID, "success"); err != nil {
		return User{}, "", err
	}
	return PublicUser(user), generated, nil
}
