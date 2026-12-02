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

func TestNIPSAuthenticationAndState(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ids-ips/nsfocus-nips-v5-6-r11")
	require.Empty(t, report.Errors)
	handler := New(11, "fake-control-password")
	denied := httptest.NewRecorder()
	handler.ServeHTTP(denied, httptest.NewRequest(http.MethodGet, "/api/policy/globalList/black/manual", nil))
	require.Equal(t, 401, denied.Code)
	server := httptest.NewServer(handler)
	defer server.Close()
	ex := executor.New(executor.Options{})
	defer ex.Close()
	d := executor.Device{ID: "nips", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "fixture-user"}, Secret: map[string]any{"password": "fake-control-password"}}
	invoke := func(id string, input map[string]any) executor.Result {
		r, e := ex.Invoke(context.Background(), d, id, input)
		require.NoError(t, e)
		return r
	}
	require.Empty(t, invoke("blacklist.list", nil).Items)
	invoke("blacklist.add", map[string]any{"ip": "192.0.2.123"})
	rows := invoke("blacklist.list", nil).Items
	require.Len(t, rows, 1)
	require.Equal(t, "192.0.2.123", rows[0].(map[string]any)["name"])
	invoke("config.apply", nil)
	invoke("blacklist.delete", map[string]any{"ids": []any{rows[0].(map[string]any)["id"]}})
	require.Empty(t, invoke("blacklist.list", nil).Items)
	bad := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/policy/globalList/black/manual?apikey=fixture-api-11&time=123&sign=wrong", nil)
	request.Header.Set("Cookie", "sid=fixture-session-11")
	handler.ServeHTTP(bad, request)
	require.Equal(t, 401, bad.Code)
}
