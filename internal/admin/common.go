package admin

import (
	"errors"
	"net/mail"
	"strings"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"gorm.io/gorm"
)

func normalizeList(input ListInput) (ListInput, error) {
	if input.Page == 0 {
		input.Page = 1
	}
	if input.PageSize == 0 {
		input.PageSize = 20
	}
	if input.Page < 1 || input.Page > 1000000 || input.PageSize < 1 || input.PageSize > 200 {
		return input, auth.Invalid("Page must be 1–1000000 and pageSize must be 1–200")
	}
	if len(input.Keyword) > 256 {
		return input, auth.Invalid("Keyword must not exceed 256 bytes")
	}
	return input, nil
}
func newPage[T any](input ListInput) Page[T] {
	return Page[T]{Items: []T{}, Page: input.Page, PageSize: input.PageSize}
}
func lookupError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return auth.NotFound()
	}
	return err
}
func validateProfile(displayName, email string) error {
	if len(displayName) > 128 || len(email) > 254 {
		return auth.Invalid("Display name or email is too long")
	}
	if email == "" {
		return nil
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return auth.Invalid("Invalid email address")
	}
	return nil
}
func escapeLike(value string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(value)
}
func loadUser(tx *gorm.DB, id int64) (model.User, error) {
	var user model.User
	if id <= 0 {
		return user, auth.Invalid("Invalid user ID")
	}
	err := tx.First(&user, id).Error
	return user, lookupError(err)
}
func loadRole(tx *gorm.DB, id int64) (model.Role, error) {
	var role model.Role
	if id <= 0 {
		return role, auth.Invalid("Invalid role ID")
	}
	err := tx.First(&role, id).Error
	return role, lookupError(err)
}
func hasAdmin(tx *gorm.DB, userID int64) (bool, error) {
	var count int64
	err := tx.Table("sf_role_binding AS binding").Joins("JOIN sf_role AS role ON role.id = binding.role_id").Joins("JOIN sf_user AS usr ON usr.id = binding.user_id").Where("binding.user_id = ? AND role.name = ? AND role.builtin = ? AND usr.status = ?", userID, "admin", true, "active").Count(&count).Error
	return count > 0, err
}
func preserveAdmin(tx *gorm.DB, wasAdmin bool) error {
	if !wasAdmin {
		return nil
	}
	var count int64
	err := tx.Table("sf_role_binding AS binding").Joins("JOIN sf_role AS role ON role.id = binding.role_id").Joins("JOIN sf_user AS usr ON usr.id = binding.user_id").Where("role.name = ? AND role.builtin = ? AND usr.status = ?", "admin", true, "active").Distinct("usr.id").Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		return auth.Conflict("The last active administrator must be retained")
	}
	return nil
}
