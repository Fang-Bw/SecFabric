package atrust

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestR19bDirectoryPaginationAndEndpointLookup(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/identity/sangfor-atrust-v3")
	require.Empty(t, report.Errors, report.String())
	for i := range p.Operations {
		if p.Operations[i].ID == "user_directory.list" {
			p.Operations[i].Pagination.PageSize = 1
		}
	}
	s := httptest.NewServer(New(42, "fake-r19b-secret"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "r19b", PackageRef: p, Config: map[string]any{"base_url": s.URL, "lang": "zh-CN", "tls_verify": true}, Secret: map[string]any{"app_id": APIID, "app_secret": "fake-r19b-secret"}}
	t.Run("CN-002 two full pages stop at count", func(t *testing.T) {
		result, err := e.Invoke(context.Background(), d, "user_directory.list", nil)
		require.NoError(t, err)
		require.Len(t, result.Items, 2)
		require.Equal(t, 2, result.Pages)
		require.Equal(t, "sf-directory-10", result.Items[0].(map[string]any)["id"])
		require.Equal(t, "sf-directory-11", result.Items[1].(map[string]any)["id"])
	})
	t.Run("CN-004 list externalId feeds detail", func(t *testing.T) {
		result, err := e.Invoke(context.Background(), d, "endpoint.list", nil)
		require.NoError(t, err)
		id := result.Items[0].(map[string]any)["externalId"]
		out, err := e.Invoke(context.Background(), d, "endpoint.get", map[string]any{"externalId": id})
		require.NoError(t, err)
		require.Equal(t, id, out.Data.(map[string]any)["data"].(map[string]any)["externalId"])
	})
	t.Run("CN-001 same name in separate directories", func(t *testing.T) {
		local, err := e.Invoke(context.Background(), d, "user.list", nil)
		require.NoError(t, err)
		d.Config["directory_domain"] = "fake-corporate"
		other, err := e.Invoke(context.Background(), d, "user.list", nil)
		require.NoError(t, err)
		a, b := local.Items[0].(map[string]any), other.Items[0].(map[string]any)
		require.Equal(t, a["name"], b["name"])
		require.NotEqual(t, a["id"], b["id"])
	})
}

func TestR19bKickoutUsesSessionIDForStableAccount(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/identity/sangfor-atrust-v3")
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewServer(New(42, "fake-r19b-secret"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "r19b-kickout", PackageRef: p, Config: map[string]any{"base_url": s.URL, "lang": "zh-CN", "tls_verify": true, "interface_verified": true}, Secret: map[string]any{"app_id": APIID, "app_secret": "fake-r19b-secret"}}
	state, err := runner.New(e).Apply(context.Background(), d, "identity.session.kickout", map[string]any{"account": "sf-user-10", "reason": "fake-r19b-test"}, nil)
	require.NoError(t, err)
	require.True(t, state.Verified)
	result, err := e.Invoke(context.Background(), d, "online_user.list", nil)
	require.NoError(t, err)
	for _, item := range result.Items {
		require.NotEqual(t, "sf-session-10", item.(map[string]any)["id"], "user ID must resolve to the actual session ID")
	}
}
