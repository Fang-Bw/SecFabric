package rbac_test

import (
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDispatchBuiltinRoleResponsibilities(t *testing.T) {
	require.NoError(t, rbac.ValidatePermissions([]string{"dispatch:read", "dispatch:write", "dispatch:execute"}))
	for _, role := range rbac.BuiltinRoles() {
		permissions := rbac.NewPermissionSet(role.Permissions...)
		require.True(t, permissions.Has("dispatch:read"), role.Name)
		require.Equal(t, role.Name == "admin", permissions.Has("dispatch:write"), role.Name)
		require.Equal(t, role.Name == "admin" || role.Name == "operator", permissions.Has("dispatch:execute"), role.Name)
	}
}
