package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUMCAuthenticationAndState(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ids-ips/dptech-umc-ads-v5-3-29")
	require.Empty(t, report.Errors)
	handler := New(11, "fake-control-password")
	denied := httptest.NewRecorder()
	handler.ServeHTTP(denied, httptest.NewRequest(http.MethodPost, "/UMC/restful/api/getBlackAndWhiteListStrategy", nil))
	require.Equal(t, 401, denied.Code)
	server := httptest.NewServer(handler)
	defer server.Close()
	ex := executor.New(executor.Options{})
	defer ex.Close()
	d := executor.Device{ID: "umc", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "fixture-user"}, Secret: map[string]any{"password": "fake-control-password"}}
	invoke := func(id string, input map[string]any) executor.Result {
		r, e := ex.Invoke(context.Background(), d, id, input)
		require.NoError(t, e)
		return r
	}
	require.Len(t, invoke("blacklist.list", nil).Items, 2)
	invoke("blacklist.add", map[string]any{"ips": []any{"192.0.2.123", "192.0.2.124"}})
	require.Len(t, invoke("blacklist.list", nil).Items, 4)
	limited, err := ex.Invoke(context.Background(), d, "blacklist.list", nil, executor.WithLimit(1))
	require.NoError(t, err)
	require.Len(t, limited.Items, 1)
	require.True(t, limited.Truncated)
	rows := invoke("blacklist.list", map[string]any{"ip": "192.0.2.123"}).Items
	require.Len(t, rows, 1)
	require.Equal(t, "ip_name_192_0_2_123", rows[0].(map[string]any)["strategyName"])
	invoke("blacklist.delete", map[string]any{"ips": []any{"192.0.2.123", "192.0.2.124"}})
	require.Len(t, invoke("blacklist.list", nil).Items, 2)
}
