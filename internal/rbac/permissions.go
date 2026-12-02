// Package rbac defines permission and data-scope primitives shared by all callers.
package rbac

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/JimWen/secfabric/internal/dal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	DeviceRead           = "device:read"
	DeviceWrite          = "device:write"
	PackageRead          = "package:read"
	PackageImport        = "package:import"
	PackageManage        = "package:manage"
	DispatchRead         = "dispatch:read"
	DispatchWrite        = "dispatch:write"
	DispatchExecute      = "dispatch:execute"
	DataSearch           = "data:search"
	QueryExecute         = "query:execute"
	ChangeRead           = "change:read"
	ChangeCreate         = "change:create"
	ChangeApprove        = "change:approve"
	ChangeRollback       = "change:rollback"
	ChangeInternalTarget = "change:internal_target"
	AuditRead            = "audit:read"
	UserManage           = "user:manage"
	RoleManage           = "role:manage"
	TokenManage          = "token:manage"
	SettingsManage       = "settings:manage"
	ProtectedManage      = "protected:manage"
)

type PermissionSet map[string]bool
type BuiltinRole struct {
	Name        string
	DisplayName string
	Description string
	Permissions []string
}

func AllPermissions() []string {
	return []string{DispatchRead, DispatchWrite, DispatchExecute, DataSearch, DeviceRead, DeviceWrite, PackageRead, PackageImport, PackageManage, QueryExecute, ChangeRead, ChangeCreate, ChangeApprove, ChangeRollback, ChangeInternalTarget, AuditRead, UserManage, RoleManage, TokenManage, SettingsManage, ProtectedManage}
}

// IsGlobalPermission reports whether a permission operates across the whole
// platform rather than being bounded by device label selectors.
func IsGlobalPermission(permission string) bool {
	switch permission {
	case UserManage, RoleManage, TokenManage, AuditRead, SettingsManage, ProtectedManage, PackageImport, PackageManage:
		return true
	default:
		return false
	}
}

func ValidatePermissions(permissions []string) error {
	known := NewPermissionSet(AllPermissions()...)
	for _, permission := range permissions {
		if !known.Has(permission) {
			return fmt.Errorf("unknown permission %q", permission)
		}
	}
	return nil
}

func NewPermissionSet(values ...string) PermissionSet {
	set := make(PermissionSet, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}
func (p PermissionSet) Has(permission string) bool { return p[permission] }
func (p PermissionSet) List() []string {
	values := make([]string, 0, len(p))
	for permission, enabled := range p {
		if enabled {
			values = append(values, permission)
		}
	}
	sort.Strings(values)
	return values
}
func (p PermissionSet) Union(other PermissionSet) PermissionSet {
	return NewPermissionSet(append(p.List(), other.List()...)...)
}
func (p PermissionSet) Intersect(other PermissionSet) PermissionSet {
	result := NewPermissionSet()
	for permission, enabled := range p {
		if enabled && other.Has(permission) {
			result[permission] = true
		}
	}
	return result
}
func (p PermissionSet) ContainsAll(other PermissionSet) bool {
	for permission, enabled := range other {
		if enabled && !p.Has(permission) {
			return false
		}
	}
	return true
}

// BuiltinRoles returns fresh definitions so callers cannot change the authority
// used by subsequent synchronization or permission checks.
func BuiltinRoles() []BuiltinRole {
	return []BuiltinRole{
		{"admin", "Administrator", "All platform permissions", AllPermissions()},
		{"operator", "Operator", "Query devices and request changes", []string{DispatchRead, DispatchExecute, DataSearch, DeviceRead, PackageRead, QueryExecute, ChangeRead, ChangeCreate, ChangeRollback}},
		{"approver", "Approver", "Review and approve changes", []string{DispatchRead, DeviceRead, ChangeRead, ChangeApprove}},
		{"auditor", "Auditor", "Read platform resources and audit events", []string{DispatchRead, DeviceRead, PackageRead, ChangeRead, AuditRead}},
		{"viewer", "Viewer", "Read devices, packages and changes", []string{DispatchRead, DeviceRead, PackageRead, ChangeRead}},
	}
}

// SyncBuiltinRoles creates or refreshes builtins without changing their IDs or bindings.
func SyncBuiltinRoles(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, definition := range BuiltinRoles() {
			if err := syncBuiltinRole(tx, definition); err != nil {
				return err
			}
		}
		return nil
	})
}

func syncBuiltinRole(db *gorm.DB, definition BuiltinRole) error {
	permissions, err := json.Marshal(NewPermissionSet(definition.Permissions...).List())
	if err != nil {
		return err
	}
	role := model.Role{Name: definition.Name, DisplayName: definition.DisplayName, Description: definition.Description, Builtin: true, Permissions: string(permissions)}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}},
		DoUpdates: clause.AssignmentColumns([]string{"display_name", "description", "builtin", "permissions", "updated_at"}),
	}).Create(&role).Error
}
