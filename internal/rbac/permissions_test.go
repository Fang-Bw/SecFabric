package rbac_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestPermissionsValidationUnionAndIntersection(t *testing.T) {
	require.NoError(t, rbac.ValidatePermissions([]string{"device:read", "audit:read"}))
	require.Error(t, rbac.ValidatePermissions([]string{"device:root"}))
	a := rbac.NewPermissionSet(rbac.DeviceRead, rbac.AuditRead)
	b := rbac.NewPermissionSet(rbac.DeviceRead, rbac.RoleManage)
	require.Equal(t, []string{"audit:read", "device:read", "role:manage"}, a.Union(b).List())
	require.Equal(t, []string{"device:read"}, a.Intersect(b).List())
	require.True(t, a.ContainsAll(rbac.NewPermissionSet(rbac.AuditRead)))
	require.False(t, a.ContainsAll(b))
	require.False(t, a.Has(rbac.RoleManage), "set operations must not mutate their input")
}

func TestBuiltinRolesSyncRestoresCodePermissions(t *testing.T) {
	db, err := dal.Open(dal.Config{DSN: filepath.Join(t.TempDir(), "roles.db")})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	require.NoError(t, rbac.SyncBuiltinRoles(context.Background(), db))
	var count int64
	require.NoError(t, db.Table("sf_role").Count(&count).Error)
	require.EqualValues(t, 5, count)
	require.NoError(t, db.Exec("UPDATE sf_role SET permissions = '[]', builtin = FALSE WHERE name = 'admin'").Error)
	require.NoError(t, rbac.SyncBuiltinRoles(context.Background(), db))
	var row struct {
		Permissions string
		Builtin     bool
	}
	require.NoError(t, db.Table("sf_role").Select("permissions", "builtin").Where("name = ?", "admin").Scan(&row).Error)
	require.True(t, row.Builtin)
	require.Contains(t, row.Permissions, "user:manage")
	roles := rbac.BuiltinRoles()
	permissions := make(map[string]rbac.PermissionSet)
	for _, role := range roles {
		permissions[role.Name] = rbac.NewPermissionSet(role.Permissions...)
	}
	require.True(t, permissions["operator"].Has(rbac.ChangeCreate))
	require.False(t, permissions["operator"].Has(rbac.ChangeApprove))
	require.True(t, permissions["auditor"].Has(rbac.AuditRead))
	require.False(t, permissions["viewer"].Has(rbac.AuditRead))
	require.Len(t, permissions["admin"], 21)
	for name, role := range permissions {
		require.Equal(t, name == "admin" || name == "operator", role.Has(rbac.DataSearch), name)
	}
}

func TestBuiltinViewerUpgradeDoesNotGrantDataSearch(t *testing.T) {
	db := testutil.Setup(t).DB
	for _, old := range []string{`["device:read","package:read","change:read"]`, `["device:read","package:read","change:read","data:search"]`} {
		require.NoError(t, db.Where("name = ?", "viewer").Delete(&model.Role{}).Error)
		viewer := model.Role{Name: "viewer", Builtin: true, Permissions: old}
		require.NoError(t, db.Create(&viewer).Error)
		require.NoError(t, rbac.SyncBuiltinRoles(context.Background(), db))
		var synced model.Role
		require.NoError(t, db.Where("name = ?", "viewer").First(&synced).Error)
		require.Equal(t, viewer.ID, synced.ID)
		var permissions []string
		require.NoError(t, json.Unmarshal([]byte(synced.Permissions), &permissions))
		require.ElementsMatch(t, []string{rbac.DispatchRead, rbac.DeviceRead, rbac.PackageRead, rbac.ChangeRead}, permissions)
	}
}
