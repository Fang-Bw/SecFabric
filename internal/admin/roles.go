package admin

import (
	"context"
	"encoding/json"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

func publicRole(row model.Role) (Role, error) {
	var permissions []string
	if err := json.Unmarshal([]byte(row.Permissions), &permissions); err != nil {
		return Role{}, err
	}
	return Role{row.ID, row.Name, row.DisplayName, row.Description, row.Builtin, rbac.NewPermissionSet(permissions...).List(), row.CreatedAt, row.UpdatedAt}, nil
}
func validateRole(displayName, description string, permissions []string) error {
	if len(displayName) > 128 || len(description) > 2048 {
		return auth.Invalid("Role display name or description is too long")
	}
	if err := rbac.ValidatePermissions(permissions); err != nil {
		return auth.Invalid("Unknown permission")
	}
	return nil
}
func (s *Service) Roles(ctx context.Context) ([]Role, error) {
	result := []Role{}
	err := s.auth.WithActor(ctx, rbac.RoleManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var rows []model.Role
		if err := tx.Order("id ASC").Find(&rows).Error; err != nil {
			return err
		}
		var err error
		result, err = publicRoles(rows)
		return err
	})
	return result, err
}
func (s *Service) CreateRole(ctx context.Context, input CreateRoleInput) (Role, error) {
	var result Role
	err := s.auth.WithActor(ctx, rbac.RoleManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if !p.Scope.All {
			return auth.Forbidden()
		}
		if err := auth.ValidateName(input.Name); err != nil {
			return err
		}
		if err := validateRole(input.DisplayName, input.Description, input.Permissions); err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&model.Role{}).Where("name = ?", input.Name).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return auth.Conflict("Role name already exists")
		}
		data, err := json.Marshal(rbac.NewPermissionSet(input.Permissions...).List())
		if err != nil {
			return err
		}
		row := model.Role{Name: input.Name, DisplayName: input.DisplayName, Description: input.Description, Permissions: string(data), CreatedAt: s.auth.Now(), UpdatedAt: s.auth.Now()}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := s.auth.RecordTx(ctx, tx, p, "role.create", "role", row.ID, "success"); err != nil {
			return err
		}
		result, err = publicRole(row)
		return err
	})
	return result, err
}
func (s *Service) UpdateRole(ctx context.Context, id int64, input UpdateRoleInput) (Role, error) {
	var result Role
	err := s.auth.WithActor(ctx, rbac.RoleManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if !p.Scope.All {
			return auth.Forbidden()
		}
		row, err := loadRole(tx, id)
		if err != nil {
			return err
		}
		if row.Builtin {
			return auth.Conflict("Built-in roles are immutable")
		}
		role, err := publicRole(row)
		if err != nil {
			return err
		}
		if input.DisplayName != nil {
			row.DisplayName = *input.DisplayName
		}
		if input.Description != nil {
			row.Description = *input.Description
		}
		if input.Permissions != nil {
			role.Permissions = *input.Permissions
		}
		if err := validateRole(row.DisplayName, row.Description, role.Permissions); err != nil {
			return err
		}
		data, err := json.Marshal(rbac.NewPermissionSet(role.Permissions...).List())
		if err != nil {
			return err
		}
		if err := tx.Model(&row).Updates(map[string]any{"display_name": row.DisplayName, "description": row.Description, "permissions": string(data), "updated_at": s.auth.Now()}).Error; err != nil {
			return err
		}
		if err := s.auth.RecordTx(ctx, tx, p, "role.update", "role", id, "success"); err != nil {
			return err
		}
		result, err = publicRole(row)
		return err
	})
	return result, err
}
func (s *Service) DeleteRole(ctx context.Context, id int64) error {
	return s.auth.WithActor(ctx, rbac.RoleManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if !p.Scope.All {
			return auth.Forbidden()
		}
		role, err := loadRole(tx, id)
		if err != nil {
			return err
		}
		if role.Builtin {
			return auth.Conflict("Built-in roles are immutable")
		}
		if err := s.auditRoleBindingDeletes(ctx, tx, p, id); err != nil {
			return err
		}
		if err := tx.Delete(&role).Error; err != nil {
			return err
		}
		return s.auth.RecordTx(ctx, tx, p, "role.delete", "role", id, "success")
	})
}
func (s *Service) auditRoleBindingDeletes(ctx context.Context, tx *gorm.DB, p *rbac.Principal, roleID int64) error {
	var bindings []model.RoleBinding
	if err := tx.Where("role_id = ?", roleID).Find(&bindings).Error; err != nil {
		return err
	}
	for _, binding := range bindings {
		if err := s.auth.RecordTx(ctx, tx, p, "binding.delete", "binding", binding.ID, "success"); err != nil {
			return err
		}
	}
	return nil
}

func publicRoles(rows []model.Role) ([]Role, error) {
	result := make([]Role, 0, len(rows))
	for _, row := range rows {
		value, err := publicRole(row)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}
