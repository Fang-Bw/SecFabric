package admin

import (
	"context"
	"encoding/json"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

func publicBinding(row model.RoleBinding) (Binding, error) {
	var selector *rbac.Selector
	var err error
	if row.Scope != nil {
		selector, err = rbac.ParseSelector(*row.Scope)
	}
	return Binding{row.ID, row.UserID, row.RoleID, selector, row.CreatedAt}, err
}
func (s *Service) Bindings(ctx context.Context, userID int64) ([]Binding, error) {
	result := []Binding{}
	err := s.auth.WithActor(ctx, rbac.RoleManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if _, err := loadUser(tx, userID); err != nil {
			return err
		}
		var rows []model.RoleBinding
		if err := tx.Where("user_id = ?", userID).Order("id ASC").Find(&rows).Error; err != nil {
			return err
		}
		var err error
		result, err = publicBindings(rows)
		return err
	})
	return result, err
}
func (s *Service) CreateBinding(ctx context.Context, userID, roleID int64, rawScope string) (Binding, error) {
	var result Binding
	err := s.auth.WithActor(ctx, rbac.RoleManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if _, err := loadUser(tx, userID); err != nil {
			return err
		}
		roleRow, err := loadRole(tx, roleID)
		if err != nil {
			return err
		}
		selector, err := rbac.ParseSelector(rawScope)
		if err != nil {
			return auth.Invalid("Invalid role binding scope")
		}
		if !p.Scope.Contains(selector) {
			return auth.Forbidden()
		}
		if !p.Scope.All {
			if userID == p.UserID {
				return auth.Forbidden()
			}
			role, err := publicRole(roleRow)
			if err != nil {
				return err
			}
			for _, perm := range role.Permissions {
				if rbac.IsGlobalPermission(perm) {
					return auth.Forbidden()
				}
			}
		}
		scope, err := selectorJSON(selector)
		if err != nil {
			return err
		}
		row := model.RoleBinding{UserID: userID, RoleID: roleID, Scope: scope, CreatedAt: s.auth.Now()}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := s.auth.RecordTx(ctx, tx, p, "binding.create", "binding", row.ID, "success"); err != nil {
			return err
		}
		result, err = publicBinding(row)
		return err
	})
	return result, err
}
func (s *Service) DeleteBinding(ctx context.Context, id int64) error {
	return s.auth.WithActor(ctx, rbac.RoleManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var row model.RoleBinding
		if err := tx.First(&row, id).Error; err != nil {
			return lookupError(err)
		}
		var existingSelector *rbac.Selector
		if row.Scope != nil {
			var err error
			existingSelector, err = rbac.ParseSelector(*row.Scope)
			if err != nil {
				return err
			}
		}
		if !p.Scope.Contains(existingSelector) {
			return auth.Forbidden()
		}
		wasAdmin, err := hasAdmin(tx, row.UserID)
		if err != nil {
			return err
		}
		if err := tx.Delete(&row).Error; err != nil {
			return err
		}
		if err := preserveAdmin(tx, wasAdmin); err != nil {
			return err
		}
		return s.auth.RecordTx(ctx, tx, p, "binding.delete", "binding", id, "success")
	})
}

func selectorJSON(selector *rbac.Selector) (*string, error) {
	if selector == nil {
		return nil, nil
	}
	data, err := json.Marshal(selector)
	if err != nil {
		return nil, err
	}
	value := string(data)
	return &value, nil
}
func publicBindings(rows []model.RoleBinding) ([]Binding, error) {
	result := make([]Binding, 0, len(rows))
	for _, row := range rows {
		value, err := publicBinding(row)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}
