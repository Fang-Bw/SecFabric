package admin

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
)

func assertCode(t *testing.T, err error, code string) {
	t.Helper()
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, code, safe.Code)
}
func TestDisableReenableCannotRestorePreviousCredentials(t *testing.T) {
	f := setup(t)
	user := f.create(t, "alice")
	ctx := f.login(t, "alice", fakePassword)
	require.NoError(t, f.a.ChangePassword(ctx, fakePassword, "fake-updated-passphrase"))
	token, err := f.a.CreateToken(ctx, auth.CreateTokenInput{Name: "alice"})
	require.NoError(t, err)
	_, err = f.s.UpdateUser(f.ctx, user.ID, UpdateUserInput{Status: ptr("disabled")})
	require.NoError(t, err)
	_, err = f.a.Current(ctx)
	assertCode(t, err, "SF_UNAUTHENTICATED")
	_, err = f.a.AuthenticateToken(context.Background(), token.Secret)
	assertCode(t, err, "SF_UNAUTHENTICATED")
	_, err = f.a.Login(context.Background(), "alice", "fake-updated-passphrase")
	assertCode(t, err, "SF_UNAUTHENTICATED")
	_, err = f.s.UpdateUser(f.ctx, user.ID, UpdateUserInput{Status: ptr("active")})
	require.NoError(t, err)
	_, err = f.a.Current(ctx)
	assertCode(t, err, "SF_UNAUTHENTICATED")
	_, err = f.a.AuthenticateToken(context.Background(), token.Secret)
	assertCode(t, err, "SF_UNAUTHENTICATED")
	_ = f.login(t, "alice", "fake-updated-passphrase")
}
func TestDisabledAdminDoesNotSatisfyLastAdminGuard(t *testing.T) {
	f := setup(t)
	other := f.create(t, "disabled-admin")
	_, err := f.s.CreateBinding(f.ctx, other.ID, roleID(t, f, "admin"), "")
	require.NoError(t, err)
	_, err = f.s.UpdateUser(f.ctx, other.ID, UpdateUserInput{Status: ptr("disabled")})
	require.NoError(t, err)
	bindings, err := f.s.Bindings(f.ctx, f.adminID)
	require.NoError(t, err)
	assertCode(t, f.s.DeleteBinding(f.ctx, bindings[0].ID), "SF_CONFLICT")
	require.NoError(t, f.s.DeleteUser(f.ctx, other.ID))
}
func TestBindingUnionAndRoleDeletionTakeEffectForCurrentSession(t *testing.T) {
	f := setup(t)
	user := f.create(t, "alice")
	role, err := f.s.CreateRole(f.ctx, CreateRoleInput{Name: "scoped", Permissions: []string{rbac.DeviceRead}})
	require.NoError(t, err)
	_, err = f.s.CreateBinding(f.ctx, user.ID, role.ID, `{"labels":{"zone":["one"]}}`)
	require.NoError(t, err)
	_, err = f.s.CreateBinding(f.ctx, user.ID, role.ID, `{"labels":{"zone":["two"]}}`)
	require.NoError(t, err)
	ctx := f.login(t, "alice", fakePassword)
	me, err := f.a.Current(ctx)
	require.NoError(t, err)
	require.True(t, me.Scope.Matches(map[string]string{"zone": "one"}))
	require.True(t, me.Scope.Matches(map[string]string{"zone": "two"}))
	require.False(t, me.Scope.Matches(map[string]string{"zone": "three"}))
	require.NoError(t, f.s.DeleteRole(f.ctx, role.ID))
	me, err = f.a.Current(ctx)
	require.NoError(t, err)
	require.Empty(t, me.Permissions)
	require.Empty(t, me.Scope.Selectors)
	bindings, err := f.s.Bindings(f.ctx, user.ID)
	require.NoError(t, err)
	require.Empty(t, bindings)
}
func TestAdminAuditRollbackCoversUpdatesBindingsResetsAndDeletes(t *testing.T) {
	f := setup(t)
	user := f.create(t, "alice")
	role, err := f.s.CreateRole(f.ctx, CreateRoleInput{Name: "custom", Permissions: []string{rbac.DeviceRead}})
	require.NoError(t, err)
	binding, err := f.s.CreateBinding(f.ctx, user.ID, role.ID, "")
	require.NoError(t, err)
	ctx := f.login(t, "alice", fakePassword)
	require.NoError(t, f.a.ChangePassword(ctx, fakePassword, "fake-updated-passphrase"))
	require.NoError(t, f.db.Exec("CREATE TRIGGER fail_audit BEFORE INSERT ON sf_audit_log BEGIN SELECT RAISE(ABORT, 'fake-private-audit'); END").Error)
	_, err = f.s.UpdateUser(f.ctx, user.ID, UpdateUserInput{Status: ptr("disabled")})
	assertCode(t, err, "SF_INTERNAL")
	_, err = f.a.Current(ctx)
	require.NoError(t, err)
	reset, err := f.s.ResetPassword(f.ctx, user.ID)
	assertCode(t, err, "SF_INTERNAL")
	require.Empty(t, reset.TemporaryPassword)
	_, err = f.a.Current(ctx)
	require.NoError(t, err)
	_, err = f.s.UpdateRole(f.ctx, role.ID, UpdateRoleInput{Permissions: ptr([]string{rbac.UserManage})})
	assertCode(t, err, "SF_INTERNAL")
	me, err := f.a.Current(ctx)
	require.NoError(t, err)
	require.Equal(t, []string{rbac.DeviceRead}, me.Permissions)
	assertCode(t, f.s.DeleteBinding(f.ctx, binding.ID), "SF_INTERNAL")
	assertCode(t, f.s.DeleteRole(f.ctx, role.ID), "SF_INTERNAL")
	assertCode(t, f.s.DeleteUser(f.ctx, user.ID), "SF_INTERNAL")
	_, err = f.s.CreateBinding(f.ctx, user.ID, role.ID, `{"labels":{"zone":["new"]}}`)
	assertCode(t, err, "SF_INTERNAL")
	bindings, err := f.s.Bindings(f.ctx, user.ID)
	require.NoError(t, err)
	require.Len(t, bindings, 1)
}
func TestCurrentPermissionsOverrideForgedAndStalePrincipal(t *testing.T) {
	f := setup(t)
	f.create(t, "alice")
	ctx := f.login(t, "alice", fakePassword)
	require.NoError(t, f.a.ChangePassword(ctx, fakePassword, "fake-updated-passphrase"))
	p, _ := rbac.PrincipalFromContext(ctx)
	p.Permissions = rbac.NewPermissionSet(rbac.AllPermissions()...)
	_, err := f.s.Users(ctx, ListInput{})
	assertCode(t, err, "SF_FORBIDDEN")
	_, err = f.s.ResetPassword(ctx, f.adminID)
	assertCode(t, err, "SF_FORBIDDEN")
	p.UserID = f.adminID
	_, err = f.s.Users(ctx, ListInput{})
	assertCode(t, err, "SF_UNAUTHENTICATED")
}
func TestPublicUserDTOExcludesHashAndUserSearchEscapesWildcards(t *testing.T) {
	f := setup(t)
	f.create(t, "under_score")
	f.create(t, "underscore")
	page, err := f.s.Users(f.ctx, ListInput{Keyword: "_"})
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	require.Equal(t, "under_score", page.Items[0].Username)
	page, err = f.s.Users(f.ctx, ListInput{Keyword: "%"})
	require.NoError(t, err)
	require.Empty(t, page.Items)
	var row model.User
	require.NoError(t, f.db.First(&row).Error)
	user, err := f.s.User(f.ctx, row.ID)
	require.NoError(t, err)
	data, err := json.Marshal(user)
	require.NoError(t, err)
	require.NotContains(t, string(data), row.PasswordHash)
	require.NotContains(t, string(data), "password_hash")
	require.NotContains(t, string(data), "failedAttempts")
}

func TestScopedRoleManagerCannotBindOutsideOwnScope(t *testing.T) {
	f := setup(t)
	target := f.create(t, "alice")
	manager := f.create(t, "scoped-manager")
	role, err := f.s.CreateRole(f.ctx, CreateRoleInput{Name: "scoped-role-mgr", Permissions: []string{rbac.RoleManage}})
	require.NoError(t, err)
	_, err = f.s.CreateBinding(f.ctx, manager.ID, role.ID, `{"labels":{"zone":["staging"]}}`)
	require.NoError(t, err)
	// Even with an unrelated global viewer binding, RoleManage stays restricted to staging.
	_, err = f.s.CreateBinding(f.ctx, manager.ID, roleID(t, f, "viewer"), "")
	require.NoError(t, err)
	prodBinding, err := f.s.CreateBinding(f.ctx, target.ID, roleID(t, f, "viewer"), `{"labels":{"zone":["prod"]}}`)
	require.NoError(t, err)

	ctx := f.login(t, "scoped-manager", fakePassword)
	require.NoError(t, f.a.ChangePassword(ctx, fakePassword, "fake-updated-passphrase"))
	// Unrestricted or out-of-scope bindings must be denied.
	_, err = f.s.CreateBinding(ctx, target.ID, roleID(t, f, "viewer"), "")
	assertCode(t, err, "SF_FORBIDDEN")
	_, err = f.s.CreateBinding(ctx, target.ID, roleID(t, f, "viewer"), `{"labels":{"zone":["prod"]}}`)
	assertCode(t, err, "SF_FORBIDDEN")
	// Escalation via global roles, self-binding, role definition edits, or deleting out-of-scope bindings must be denied.
	_, err = f.s.CreateBinding(ctx, target.ID, roleID(t, f, "admin"), `{"labels":{"zone":["staging"]}}`)
	assertCode(t, err, "SF_FORBIDDEN")
	_, err = f.s.CreateBinding(ctx, manager.ID, roleID(t, f, "operator"), `{"labels":{"zone":["staging"]}}`)
	assertCode(t, err, "SF_FORBIDDEN")
	_, err = f.s.CreateRole(ctx, CreateRoleInput{Name: "escalate", Permissions: []string{rbac.UserManage}})
	assertCode(t, err, "SF_FORBIDDEN")
	assertCode(t, f.s.DeleteBinding(ctx, prodBinding.ID), "SF_FORBIDDEN")
	// Equal-or-narrower scope non-global binding for another user succeeds, and deleting own-scope binding succeeds.
	created, err := f.s.CreateBinding(ctx, target.ID, roleID(t, f, "viewer"), `{"labels":{"zone":["staging"],"team":["sec"]}}`)
	require.NoError(t, err)
	require.NoError(t, f.s.DeleteBinding(ctx, created.ID))
}
