package query_test

import (
	"context"
	"github.com/JimWen/secfabric/internal/admin"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestQueryUserRoleUnionIntersectedWithTokenSelector(t *testing.T) {
	f := setup(t)
	_, err := f.devices.Update(f.Context, f.ids[0], device.WriteInput{Labels: map[string]string{"zone": "boundary", "site": "one"}})
	require.NoError(t, err)
	_, err = f.devices.Update(f.Context, f.ids[1], device.WriteInput{Labels: map[string]string{"zone": "boundary", "site": "two"}})
	require.NoError(t, err)
	manager := admin.New(f.Auth)
	user, err := manager.CreateUser(f.Context, admin.CreateUserInput{Username: "scoped-query", Password: "fake-scoped-user-password"})
	require.NoError(t, err)
	var role model.Role
	require.NoError(t, f.DB.Where("name = ?", "operator").First(&role).Error)
	_, err = manager.CreateBinding(f.Context, user.User.ID, role.ID, `{"labels":{"site":["one"]}}`)
	require.NoError(t, err)
	_, err = manager.CreateBinding(f.Context, user.User.ID, role.ID, `{"labels":{"zone":["internal"]}}`)
	require.NoError(t, err)
	login, err := f.Auth.Login(context.Background(), "scoped-query", "fake-scoped-user-password")
	require.NoError(t, err)
	principal, err := f.Auth.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), principal)
	require.NoError(t, f.Auth.ChangePassword(ctx, "fake-scoped-user-password", "fake-scoped-user-changed"))
	principal, err = f.Auth.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	ctx = rbac.WithPrincipal(context.Background(), principal)
	result, err := f.q.Execute(ctx, query.Request{Capability: "device.health"})
	require.NoError(t, err)
	require.Equal(t, 2, result.Summary.Matched)
	token, err := f.Auth.CreateToken(ctx, auth.CreateTokenInput{Name: "intersection", Scopes: []string{rbac.QueryExecute, rbac.DeviceRead}, Selector: `{"labels":{"zone":["boundary"]}}`})
	require.NoError(t, err)
	principal, err = f.Auth.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	ctx = rbac.WithPrincipal(context.Background(), principal)
	result, err = f.q.Execute(ctx, query.Request{Capability: "device.health"})
	require.NoError(t, err)
	require.Equal(t, 1, result.Summary.Matched)
	require.Equal(t, f.ids[0], result.Results[0].DeviceID)
	_, err = f.devices.Get(ctx, f.ids[1])
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, 404, safe.Status)
	_, err = f.q.Execute(ctx, query.Request{Capability: "device.health", Selector: query.Selector{DeviceIDs: []int64{f.ids[1], f.ids[2]}}})
	require.ErrorAs(t, err, &safe)
	require.Equal(t, map[string]any{"count": 2}, safe.Details)
}
