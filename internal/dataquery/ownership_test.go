package dataquery_test

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/admin"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestSavedOwnershipAndSessionScopeIsolation(t *testing.T) {
	exerciseOwnership(t, testutil.Setup(t))
}
func TestPostgresSavedOwnershipAndSessionScopeIsolation(t *testing.T) {
	exerciseOwnership(t, testutil.Postgres(t))
}
func exerciseOwnership(t *testing.T, f testutil.Metadata) {
	t.Helper()
	svc := dataquery.New(f.DB, f.Auth, nil, nil, dataquery.Options{})
	r := dataquery.Request{Kind: "event"}
	shared, err := svc.Save(f.Context, 0, "shared", true, r)
	require.NoError(t, err)
	_, err = svc.Save(f.Context, 0, "private", false, r)
	require.NoError(t, err)
	res, err := svc.Search(f.Context, r)
	require.NoError(t, err)
	manager := admin.New(f.Auth)
	user, err := manager.CreateUser(f.Context, admin.CreateUserInput{Username: "data-reader", Password: "fake-ownership-initial-key"})
	require.NoError(t, err)
	role, err := manager.CreateRole(f.Context, admin.CreateRoleInput{Name: "data-reader", Permissions: []string{rbac.DataSearch}})
	require.NoError(t, err)
	_, err = manager.CreateBinding(f.Context, user.User.ID, role.ID, "")
	require.NoError(t, err)
	login, err := f.Auth.Login(context.Background(), "data-reader", "fake-ownership-initial-key")
	require.NoError(t, err)
	p, err := f.Auth.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), p)
	require.NoError(t, f.Auth.ChangePassword(ctx, "fake-ownership-initial-key", "fake-ownership-updated-key"))
	p, err = f.Auth.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	ctx = rbac.WithPrincipal(context.Background(), p)
	items, err := svc.Saved(ctx)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, shared.ID, items[0].ID)
	_, err = svc.Save(ctx, shared.ID, "stolen", false, r)
	requireStatus(t, err, 404)
	requireStatus(t, svc.DeleteSaved(ctx, shared.ID), 404)
	_, err = svc.Events(ctx, res.ID, 1, 20, nil)
	requireStatus(t, err, 404)
	history, err := svc.History(ctx)
	require.NoError(t, err)
	require.Empty(t, history)
	token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: "narrow-cache", Scopes: []string{rbac.DataSearch}, Selector: `{"labels":{"site":["one"]}}`})
	require.NoError(t, err)
	p, err = f.Auth.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	_, err = svc.Events(rbac.WithPrincipal(context.Background(), p), res.ID, 1, 20, nil)
	requireStatus(t, err, 404)
}
func requireStatus(t *testing.T, err error, status int) {
	t.Helper()
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, status, safe.Status)
}
