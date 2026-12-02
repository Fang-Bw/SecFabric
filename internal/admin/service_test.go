package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const fakePassword = "fake-test-password-123"

type fixture struct {
	s       *Service
	a       *auth.Service
	db      *gorm.DB
	ctx     context.Context
	now     time.Time
	adminID int64
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db, err := dal.Open(dal.Config{DSN: filepath.Join(t.TempDir(), "test.db")})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	return setupWithDB(t, db)
}
func setupWithDB(t *testing.T, db *gorm.DB) *fixture {
	t.Helper()
	f := &fixture{db: db, now: time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)}
	f.a = auth.New(db, auth.Config{}, func() time.Time { return f.now })
	f.s = New(f.a)
	_, err := f.a.Bootstrap(context.Background(), fakePassword, nil)
	require.NoError(t, err)
	f.ctx = f.login(t, "admin", fakePassword)
	p, _ := rbac.PrincipalFromContext(f.ctx)
	f.adminID = p.UserID
	require.NoError(t, f.a.ChangePassword(f.ctx, fakePassword, "fake-updated-passphrase"))
	return f
}
func (f *fixture) login(t *testing.T, name, password string) context.Context {
	t.Helper()
	login, err := f.a.Login(context.Background(), name, password)
	require.NoError(t, err)
	p, err := f.a.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), p)
	return auth.WithRequestInfo(ctx, auth.RequestInfo{IP: "127.0.0.1", RequestID: "fake-request-id"})
}
func ptr[T any](value T) *T { return &value }
func (f *fixture) create(t *testing.T, name string) auth.User {
	t.Helper()
	result, err := f.s.CreateUser(f.ctx, CreateUserInput{Username: name, Password: fakePassword})
	require.NoError(t, err)
	return result.User
}
func roleID(t *testing.T, f *fixture, name string) int64 {
	t.Helper()
	var role model.Role
	require.NoError(t, f.db.Where("name = ?", name).First(&role).Error)
	return role.ID
}
func TestUserCRUDPagingSearchAndResetRevocation(t *testing.T) {
	f := setup(t)
	created, err := f.s.CreateUser(f.ctx, CreateUserInput{Username: "alice", DisplayName: "Alice", Email: "alice@example.test"})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(created.TemporaryPassword), 32)
	require.True(t, created.User.MustChangePassword)
	userCtx := f.login(t, "alice", created.TemporaryPassword)
	require.NoError(t, f.a.ChangePassword(userCtx, created.TemporaryPassword, "fake-updated-passphrase"))
	token, err := f.a.CreateToken(userCtx, auth.CreateTokenInput{Name: "mine"})
	require.NoError(t, err)
	updated, err := f.s.UpdateUser(f.ctx, created.User.ID, UpdateUserInput{DisplayName: ptr("Alice Updated"), Email: ptr("alice2@example.test")})
	require.NoError(t, err)
	require.Equal(t, "Alice Updated", updated.DisplayName)
	detail, err := f.s.User(f.ctx, created.User.ID)
	require.NoError(t, err)
	require.Equal(t, "alice2@example.test", detail.Email)
	page, err := f.s.Users(f.ctx, ListInput{Page: 1, PageSize: 1, Keyword: "Alice"})
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	require.Len(t, page.Items, 1)
	require.Equal(t, "alice", page.Items[0].Username)
	page, err = f.s.Users(f.ctx, ListInput{Page: 2, PageSize: 1})
	require.NoError(t, err)
	require.EqualValues(t, 2, page.Total)
	require.Len(t, page.Items, 1)
	reset, err := f.s.ResetPassword(f.ctx, created.User.ID)
	require.NoError(t, err)
	require.NotEqual(t, created.TemporaryPassword, reset.TemporaryPassword)
	require.True(t, reset.User.MustChangePassword)
	_, err = f.a.Current(userCtx)
	require.Error(t, err)
	_, err = f.a.AuthenticateToken(context.Background(), token.Secret)
	require.Error(t, err)
	newCtx := f.login(t, "alice", reset.TemporaryPassword)
	me, err := f.a.Current(newCtx)
	require.NoError(t, err)
	require.True(t, me.User.MustChangePassword)
	require.NoError(t, f.s.DeleteUser(f.ctx, created.User.ID))
	_, err = f.s.User(f.ctx, created.User.ID)
	require.Error(t, err)
	events, err := f.s.Audit(f.ctx, AuditFilter{})
	require.NoError(t, err)
	encoded, _ := json.Marshal(events)
	require.NotContains(t, string(encoded), reset.TemporaryPassword)
	require.NotContains(t, string(encoded), token.Secret)
	require.Contains(t, string(encoded), "fake-request-id")
	verified, err := f.s.VerifyAudit(f.ctx)
	require.NoError(t, err)
	require.True(t, verified.OK)
}
func TestUserValidationAndSelfProtection(t *testing.T) {
	f := setup(t)
	for _, input := range []CreateUserInput{{Username: "bad name"}, {Username: "alice", Email: "invalid"}, {Username: "admin", Password: fakePassword}} {
		_, err := f.s.CreateUser(f.ctx, input)
		require.Error(t, err)
	}
	for _, input := range []ListInput{{Page: -1}, {PageSize: 201}, {Page: 1000000000}, {Keyword: string(make([]byte, 257))}} {
		_, err := f.s.Users(f.ctx, input)
		require.Error(t, err)
	}
	_, err := f.s.UpdateUser(f.ctx, f.adminID, UpdateUserInput{Status: ptr("unknown")})
	require.Error(t, err)
	_, err = f.s.UpdateUser(f.ctx, f.adminID, UpdateUserInput{Status: ptr("disabled")})
	require.Error(t, err)
	require.Error(t, f.s.DeleteUser(f.ctx, f.adminID))
	_, err = f.s.User(f.ctx, 999)
	require.Error(t, err)
	_, err = f.s.CreateUser(context.Background(), CreateUserInput{Username: "unauth"})
	require.Error(t, err)
}
func TestRolesBindingsScopesBuiltinProtectionAndFreshPermissions(t *testing.T) {
	f := setup(t)
	user := f.create(t, "operator-one")
	role, err := f.s.CreateRole(f.ctx, CreateRoleInput{Name: "custom", DisplayName: "Custom", Permissions: []string{rbac.DeviceRead, rbac.DeviceRead}})
	require.NoError(t, err)
	require.Equal(t, []string{rbac.DeviceRead}, role.Permissions)
	binding, err := f.s.CreateBinding(f.ctx, user.ID, role.ID, `{"labels":{"zone":["boundary"]}}`)
	require.NoError(t, err)
	userCtx := f.login(t, "operator-one", fakePassword)
	require.NoError(t, f.a.ChangePassword(userCtx, fakePassword, "fake-user-changed"))
	me, err := f.a.Current(userCtx)
	require.NoError(t, err)
	require.Equal(t, []string{rbac.DeviceRead}, me.Permissions)
	require.True(t, me.Scope.Matches(map[string]string{"zone": "boundary"}))
	require.False(t, me.Scope.Matches(map[string]string{"zone": "inside"}))
	_, err = f.s.Users(userCtx, ListInput{})
	require.Error(t, err)
	_, err = f.s.UpdateRole(f.ctx, role.ID, UpdateRoleInput{Permissions: ptr([]string{rbac.UserManage})})
	require.NoError(t, err)
	_, err = f.s.Users(userCtx, ListInput{})
	require.NoError(t, err)
	bindings, err := f.s.Bindings(f.ctx, user.ID)
	require.NoError(t, err)
	require.Len(t, bindings, 1)
	require.Equal(t, binding.ID, bindings[0].ID)
	require.NoError(t, f.s.DeleteBinding(f.ctx, binding.ID))
	me, err = f.a.Current(userCtx)
	require.NoError(t, err)
	require.Empty(t, me.Permissions)
	require.Empty(t, me.Scope.Selectors)
	_, err = f.s.CreateBinding(f.ctx, user.ID, role.ID, `{"labels":{"zone":"boundary"}}`)
	require.Error(t, err)
	_, err = f.s.CreateBinding(f.ctx, 999, role.ID, "")
	require.Error(t, err)
	require.NoError(t, f.s.DeleteRole(f.ctx, role.ID))
	roles, err := f.s.Roles(f.ctx)
	require.NoError(t, err)
	require.Len(t, roles, 5)
	for _, builtin := range roles {
		require.True(t, builtin.Builtin)
		_, err := f.s.UpdateRole(f.ctx, builtin.ID, UpdateRoleInput{Permissions: ptr([]string{})})
		require.Error(t, err)
		_, err = f.s.UpdateRole(f.ctx, builtin.ID, UpdateRoleInput{DisplayName: ptr("changed")})
		require.Error(t, err)
		require.Error(t, f.s.DeleteRole(f.ctx, builtin.ID))
	}
	_, err = f.s.CreateRole(f.ctx, CreateRoleInput{Name: "bad", Permissions: []string{"fake:permission"}})
	require.Error(t, err)
	_, err = f.s.CreateRole(f.ctx, CreateRoleInput{Name: "admin"})
	require.Error(t, err)
}
func TestLastEnabledAdminProtectedAcrossDisableDeleteAndBinding(t *testing.T) {
	f := setup(t)
	manager := f.create(t, "manager")
	role, err := f.s.CreateRole(f.ctx, CreateRoleInput{Name: "manager", Permissions: []string{rbac.UserManage, rbac.RoleManage}})
	require.NoError(t, err)
	_, err = f.s.CreateBinding(f.ctx, manager.ID, role.ID, "")
	require.NoError(t, err)
	ctx := f.login(t, "manager", fakePassword)
	require.NoError(t, f.a.ChangePassword(ctx, fakePassword, "fake-updated-passphrase"))
	_, err = f.s.UpdateUser(ctx, f.adminID, UpdateUserInput{Status: ptr("disabled")})
	require.Error(t, err)
	require.Error(t, f.s.DeleteUser(ctx, f.adminID))
	bindings, err := f.s.Bindings(ctx, f.adminID)
	require.NoError(t, err)
	require.Len(t, bindings, 1)
	require.Error(t, f.s.DeleteBinding(ctx, bindings[0].ID))
	other := f.create(t, "other-admin")
	_, err = f.s.CreateBinding(f.ctx, other.ID, roleID(t, f, "admin"), "")
	require.NoError(t, err)
	require.NoError(t, f.s.DeleteBinding(ctx, bindings[0].ID))
	_, err = f.s.Users(f.ctx, ListInput{})
	require.Error(t, err)
}
func TestConcurrentAdminRemovalLeavesOne(t *testing.T) { checkConcurrentAdminRemoval(t, setup(t)) }
func checkConcurrentAdminRemoval(t *testing.T, f *fixture) {
	t.Helper()
	manager := f.create(t, "independent-manager")
	role, err := f.s.CreateRole(f.ctx, CreateRoleInput{Name: "manager", Permissions: []string{rbac.RoleManage}})
	require.NoError(t, err)
	_, err = f.s.CreateBinding(f.ctx, manager.ID, role.ID, "")
	require.NoError(t, err)
	managerCtx := f.login(t, "independent-manager", fakePassword)
	require.NoError(t, f.a.ChangePassword(managerCtx, fakePassword, "fake-updated-passphrase"))
	other := f.create(t, "other-admin")
	binding, err := f.s.CreateBinding(f.ctx, other.ID, roleID(t, f, "admin"), "")
	require.NoError(t, err)
	first, err := f.s.Bindings(f.ctx, f.adminID)
	require.NoError(t, err)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, id := range []int64{binding.ID, first[0].ID} {
		wg.Add(1)
		go func(id int64) { defer wg.Done(); results <- f.s.DeleteBinding(managerCtx, id) }(id)
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
			continue
		}
		assertCode(t, err, "SF_CONFLICT")
	}
	require.Equal(t, 1, success)
	var remaining int64
	require.NoError(t, f.db.Model(&model.RoleBinding{}).Where("role_id = ?", roleID(t, f, "admin")).Count(&remaining).Error)
	require.EqualValues(t, 1, remaining)
}
func TestAdminWritesRollbackWithAuditAndSafeErrors(t *testing.T) {
	f := setup(t)
	require.NoError(t, f.db.Exec("CREATE TRIGGER fail_audit BEFORE INSERT ON sf_audit_log BEGIN SELECT RAISE(ABORT, 'fake-private-db-error'); END").Error)
	_, err := f.s.CreateUser(f.ctx, CreateUserInput{Username: "rolled-back", Password: fakePassword})
	require.Error(t, err)
	require.NotContains(t, err.Error(), "fake-private-db-error")
	var count int64
	require.NoError(t, f.db.Model(&model.User{}).Where("username = ?", "rolled-back").Count(&count).Error)
	require.Zero(t, count)
	_, err = f.s.CreateRole(f.ctx, CreateRoleInput{Name: "rolled-back"})
	require.Error(t, err)
	require.NoError(t, f.db.Model(&model.Role{}).Where("name = ?", "rolled-back").Count(&count).Error)
	require.Zero(t, count)
}
func TestOwnAndAdminTokenViews(t *testing.T) {
	f := setup(t)
	user := f.create(t, "alice")
	ctx := f.login(t, "alice", fakePassword)
	require.NoError(t, f.a.ChangePassword(ctx, fakePassword, "fake-updated-passphrase"))
	created, err := f.a.CreateToken(ctx, auth.CreateTokenInput{Name: "alice"})
	require.NoError(t, err)
	own, err := f.a.Tokens(f.ctx, false)
	require.NoError(t, err)
	require.Empty(t, own)
	all, err := f.a.Tokens(f.ctx, true)
	require.NoError(t, err)
	require.Len(t, all, 1)
	require.Equal(t, user.ID, all[0].UserID)
	_, err = f.a.Tokens(ctx, true)
	require.Error(t, err)
	require.Error(t, f.a.RevokeToken(f.ctx, created.Token.ID, false))
	require.NoError(t, f.a.RevokeToken(f.ctx, created.Token.ID, true))
	_, err = f.a.AuthenticateToken(context.Background(), created.Secret)
	require.Error(t, err)
}

func TestAuditFiltersActorTimeActionResourceAndPaging(t *testing.T) {
	f := setup(t)
	user := f.create(t, "filter-user")
	later := f.now.Add(time.Hour)
	f.now = later
	_, err := f.s.UpdateUser(f.ctx, user.ID, UpdateUserInput{DisplayName: ptr("Updated")})
	require.NoError(t, err)
	end := later.Add(time.Second)
	page, err := f.s.Audit(f.ctx, AuditFilter{ListInput: ListInput{Page: 1, PageSize: 1}, From: &later, To: &end, ActorID: &f.adminID, ActorName: "admin", Action: "user.update", ResourceKind: "user", ResourceID: fmt.Sprint(user.ID)})
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	require.Len(t, page.Items, 1)
	require.Equal(t, "user.update", page.Items[0].Action)
	page, err = f.s.Audit(f.ctx, AuditFilter{ActorName: "does-not-exist"})
	require.NoError(t, err)
	require.Zero(t, page.Total)
	require.Empty(t, page.Items)
	_, err = f.s.Audit(f.ctx, AuditFilter{From: &end, To: &later})
	require.Error(t, err)
	require.NoError(t, f.db.Model(&model.AuditLog{}).Where("action = ?", "user.update").Update("result", "tampered").Error)
	verified, err := f.s.VerifyAudit(f.ctx)
	require.NoError(t, err)
	require.False(t, verified.OK)
	require.Positive(t, verified.BrokenAt)
}
