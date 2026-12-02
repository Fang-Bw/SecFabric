package admin

import (
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestR7CreateUserRejectsWeakPassword(t *testing.T) {
	f := setup(t)
	_, err := f.s.CreateUser(f.ctx, CreateUserInput{Username: "alice", Password: "x"})
	var policy *auth.Error
	require.ErrorAs(t, err, &policy)
	require.Equal(t, "SF_PASSWORD_POLICY", policy.Code)
}
func TestR7InitialRolesAndExactUsername(t *testing.T) {
	f := setup(t)
	created, err := f.s.CreateUser(f.ctx, CreateUserInput{Username: "alice", RoleIDs: []int64{roleID(t, f, "viewer"), roleID(t, f, "auditor")}})
	require.NoError(t, err)
	bindings, err := f.s.Bindings(f.ctx, created.User.ID)
	require.NoError(t, err)
	require.Len(t, bindings, 2)
	user, err := f.s.BindingUser(f.ctx, "alice")
	require.NoError(t, err)
	require.Equal(t, created.User.ID, user.ID)
	_, err = f.s.BindingUser(f.ctx, "ali")
	require.Error(t, err)
	_, err = f.s.CreateUser(f.ctx, CreateUserInput{Username: "bob", RoleIDs: []int64{9999}})
	require.Error(t, err)
	page, err := f.s.Users(f.ctx, ListInput{Keyword: "bob"})
	require.NoError(t, err)
	require.Zero(t, page.Total)
}

func TestR7RoleOnlyExactResolutionAndInitialRolesAuthorization(t *testing.T) {
	f := setup(t)
	target := f.create(t, "alice")
	manager := f.create(t, "manager")
	role, err := f.s.CreateRole(f.ctx, CreateRoleInput{Name: "role-manager", Permissions: []string{"role:manage"}})
	require.NoError(t, err)
	_, err = f.s.CreateBinding(f.ctx, manager.ID, role.ID, "")
	require.NoError(t, err)
	ctx := f.login(t, "manager", fakePassword)
	require.NoError(t, f.a.ChangePassword(ctx, fakePassword, "fake-updated-passphrase"))
	resolved, err := f.s.BindingUser(ctx, "alice")
	require.NoError(t, err)
	require.Equal(t, target.ID, resolved.ID)
	_, err = f.s.Users(ctx, ListInput{})
	require.Error(t, err)
	_, err = f.s.BindingUser(ctx, "ali")
	require.Error(t, err)
	_, err = f.s.CreateBinding(ctx, target.ID, roleID(t, f, "viewer"), "")
	require.NoError(t, err)
	userManager := f.create(t, "people")
	role, err = f.s.CreateRole(f.ctx, CreateRoleInput{Name: "user-manager", Permissions: []string{"user:manage"}})
	require.NoError(t, err)
	_, err = f.s.CreateBinding(f.ctx, userManager.ID, role.ID, "")
	require.NoError(t, err)
	ctx = f.login(t, "people", fakePassword)
	require.NoError(t, f.a.ChangePassword(ctx, fakePassword, "fake-updated-passphrase"))
	_, err = f.s.CreateUser(ctx, CreateUserInput{Username: "bob", RoleIDs: []int64{roleID(t, f, "admin")}})
	require.Error(t, err)
	page, err := f.s.Users(f.ctx, ListInput{Keyword: "bob"})
	require.NoError(t, err)
	require.Zero(t, page.Total)
	overview, err := f.s.UserOverview(f.ctx, manager.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, overview.Sessions)
}
