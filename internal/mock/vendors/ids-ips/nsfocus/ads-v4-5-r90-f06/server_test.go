package mockvendor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestADSAuthenticationAndState(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ids-ips/nsfocus-ads-v4-5-r90-f06")
	require.Empty(t, report.Errors)
	handler := New(11, "fake-control-key")
	denied := httptest.NewRecorder()
	handler.ServeHTTP(denied, httptest.NewRequest(http.MethodGet, "/facade/unifiedInterface.php?target=blackList&action_type=add&ip=192.0.2.123", nil))
	require.Equal(t, 401, denied.Code)
	server := httptest.NewServer(handler)
	defer server.Close()
	ex := executor.New(executor.Options{})
	defer ex.Close()
	d := executor.Device{ID: "ads", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"api_key": "fake-control-key"}}
	state := handler.(*adsServer)
	require.Empty(t, state.blocked)
	_, err := ex.Invoke(context.Background(), d, "blacklist.add", map[string]any{"ip": "192.0.2.123"})
	require.NoError(t, err)
	require.True(t, state.blocked["192.0.2.123"])
	_, err = ex.Invoke(context.Background(), d, "blacklist.delete", map[string]any{"ip": "192.0.2.123"})
	require.NoError(t, err)
	require.Empty(t, state.blocked)
}

func TestADSDeleteActionContract(t *testing.T) {
	for _, tc := range []struct {
		action  string
		status  int
		blocked bool
	}{
		{action: "delete", status: http.StatusOK, blocked: false},
		{action: "del", status: http.StatusBadRequest, blocked: true},
	} {
		t.Run(tc.action, func(t *testing.T) {
			handler := New(11, "fake-control-key")
			request := func(action string) *httptest.ResponseRecorder {
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/facade/unifiedInterface.php?auth_key=fake-control-key&target=blackList&ip=192.0.2.123&action_type="+action, nil))
				return w
			}
			require.Equal(t, http.StatusOK, request("add").Code)
			require.Equal(t, tc.status, request(tc.action).Code)
			require.Equal(t, tc.blocked, handler.(*adsServer).blocked["192.0.2.123"])
		})
	}
}

func TestADSBusinessResponseShapes(t *testing.T) {
	request := func(t *testing.T, handler http.Handler, target string) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/facade/unifiedInterface.php?auth_key=fake-control-key&target="+target+"&action_type=add&ip=192.0.2.123", nil))
		require.Equal(t, http.StatusOK, w.Code)
		var body map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body
	}
	t.Run("HTTP 200 business rejection", func(t *testing.T) {
		handler := New(11, "fake-control-key")
		body := request(t, handler, "invalid-fixture-target")
		require.Equal(t, float64(1001), body["error_code"])
		require.Empty(t, handler.(*adsServer).blocked)
	})
	t.Run("normal acknowledgment has no error field", func(t *testing.T) {
		body := request(t, New(11, "fake-control-key"), "blackList")
		require.Equal(t, true, body["success"])
		require.NotContains(t, body, "content")
	})
	t.Run("duplicate acknowledgment uses confirmed marker", func(t *testing.T) {
		handler := New(11, "fake-control-key")
		request(t, handler, "blackList")
		body := request(t, handler, "blackList")
		require.Contains(t, body, "content")
		content := body["content"].(map[string]any)
		require.Equal(t, []any{"记录已在黑名单中"}, content["actionErrors"])
		require.Len(t, handler.(*adsServer).blocked, 1)
	})
}
