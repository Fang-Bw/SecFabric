package safeline

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
	"github.com/stretchr/testify/require"
)

func request(t *testing.T, h http.Handler, method, path, token, body string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("API-TOKEN", token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var out map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	require.Contains(t, w.Header().Get("Content-Type"), "application/json")
	return w.Code, out
}
func TestAuthenticationPaginationAndStory(t *testing.T) {
	h := New(42, "fake-test-token")
	status, b := request(t, h, "GET", "/api/IPGroupAPI", "wrong", "")
	require.Equal(t, 401, status)
	require.NotNil(t, b["err"])
	_, b = request(t, h, "GET", "/api/IPGroupAPI?offset=0&count=2", "fake-test-token", "")
	d := b["data"].(map[string]any)
	require.EqualValues(t, 61, d["total"])
	rows := d["list"].([]any)
	require.Len(t, rows, 2)
	require.Empty(t, rows[0].(map[string]any)["original"])
	require.Empty(t, rows[0].(map[string]any)["cidrs"])
	_, second := request(t, h, "GET", "/api/IPGroupAPI?offset=2&count=2", "fake-test-token", "")
	require.NotEqual(t, b, second)
	_, same := request(t, New(42, "fake-test-token"), "GET", "/api/IPGroupAPI?offset=0&count=2", "fake-test-token", "")
	require.Equal(t, b, same)
	_, b = request(t, h, "GET", "/api/DetectLogAggregateView?time_interval=86400&log_size=2&condition=src_ip_keyword", "fake-test-token", "")
	records := b["list"].([]any)
	require.Len(t, records, 2)
	require.Equal(t, "203.0.113.66", records[0].(map[string]any)["src_ip"])
	require.Equal(t, datasources.World(42)[0].IP, records[0].(map[string]any)["dst_ip"])
}
func TestManagedGroupMutationAndInvalidInput(t *testing.T) {
	h := New(42, "fake-test-token")
	status, _ := request(t, h, "POST", "/api/EditIPGroupItem", "fake-test-token", `{"id":17,"targets":["192.0.2.88"]}`)
	require.Equal(t, 200, status)
	_, b := request(t, h, "GET", "/api/IPGroupAPI?id=17", "fake-test-token", "")
	require.Contains(t, b["data"].(map[string]any)["ips"], "192.0.2.88")
	status, _ = request(t, h, "DELETE", "/api/EditIPGroupItem", "fake-test-token", `{"id":17,"targets":["192.0.2.88"]}`)
	require.Equal(t, 200, status)
	_, b = request(t, h, "GET", "/api/IPGroupAPI?id=17", "fake-test-token", "")
	require.NotContains(t, b["data"].(map[string]any)["ips"], "192.0.2.88")
	status, b = request(t, h, "GET", "/api/IPGroupAPI?offset=-1", "fake-test-token", "")
	require.Equal(t, 400, status)
	require.NotNil(t, b["err"])
	status, _ = request(t, h, "POST", "/api/EditIPGroupItem", "fake-test-token", `{"id":"17","targets":[]}`)
	require.Equal(t, 400, status)
}

func TestLegacyMockRoutesRejectWrongMethods(t *testing.T) {
	h := New(42, "fake-test-token")
	for _, path := range []string{"/api/ProfileAPI", "/api/FilterV2API"} {
		status, _ := request(t, h, "POST", path, "fake-test-token", "")
		require.Equal(t, 405, status, path)
	}
}
