package sangfor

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
	r := httptest.NewRequest(method, "/api/v1/namespaces/public/"+path, strings.NewReader(body))
	if token != "" {
		r.AddCookie(&http.Cookie{Name: "token", Value: token})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var out map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	require.Contains(t, w.Header().Get("Content-Type"), "application/json")
	return w.Code, out
}
func login(t *testing.T, h http.Handler) string {
	_, b := request(t, h, "POST", "login", "", `{"name":"demo","password":"fake-test-password"}`)
	require.EqualValues(t, 0, b["code"])
	return b["data"].(map[string]any)["loginResult"].(map[string]any)["token"].(string)
}
func TestAuthenticationPaginationAndStory(t *testing.T) {
	h := New(42, "fake-test-password")
	_, b := request(t, h, "GET", "ipgroups", "", "")
	require.EqualValues(t, 1003, b["code"])
	_, b = request(t, h, "POST", "login", "", `{"name":"demo","password":"wrong"}`)
	require.NotEqualValues(t, 0, b["code"])
	token := login(t, h)
	_, b = request(t, h, "GET", "ipgroups?_start=0&_length=2", token, "")
	d := b["data"].(map[string]any)
	require.EqualValues(t, 61, d["totalItems"])
	require.Len(t, d["items"], 2)
	_, next := request(t, h, "GET", "ipgroups?_start=2&_length=2", token, "")
	require.NotEqual(t, b, next)
	_, b = request(t, h, "POST", "sessions?_method=get&_start=0&_length=2", token, `{}`)
	rows := b["data"].(map[string]any)["items"].([]any)
	require.Len(t, rows, 2)
	flow := rows[0].(map[string]any)["flow0"].(map[string]any)
	require.Equal(t, "203.0.113.66", flow["srcIp"])
	require.Equal(t, datasources.World(42)[0].IP, flow["dstIp"])
	_, b = request(t, h, "GET", "whiteblacklist?type=BLACK", token, "")
	require.Empty(t, b["data"].(map[string]any)["items"])
	_, b = request(t, h, "GET", "whiteblacklist?type=WHITE", token, "")
	require.NotEqual(t, "203.0.113.66", b["data"].(map[string]any)["items"].([]any)[0].(map[string]any)["url"])
}
func TestManagedMutationAndProtocolErrors(t *testing.T) {
	h := New(42, "fake-test-password")
	token := login(t, h)
	_, b := request(t, h, "PATCH", "ipgroups/story-deny", token, `{"obj":{"ipRanges":[{"start":"192.0.2.88","end":"192.0.2.88"}]}}`)
	require.EqualValues(t, 0, b["code"])
	_, b = request(t, h, "GET", "ipgroups/story-deny", token, "")
	require.Equal(t, "192.0.2.88", b["data"].(map[string]any)["ipRanges"].([]any)[0].(map[string]any)["start"])
	_, b = request(t, h, "GET", "ipgroups?_start=-1", token, "")
	require.EqualValues(t, 22, b["code"])
	_, b = request(t, h, "GET", "ipgroups/missing", token, "")
	require.EqualValues(t, 1004, b["code"])
	_, b = request(t, h, "PATCH", "ipgroups/story-deny", token, `not json`)
	require.EqualValues(t, 22, b["code"])
}

func TestProtocolRejectsMalformedSessionFilterAndWrongMethods(t *testing.T) {
	h := New(42, "fake-test-password")
	token := login(t, h)
	_, b := request(t, h, "POST", "sessions?_method=get", token, `not json`)
	require.EqualValues(t, 22, b["code"])
	status, _ := request(t, h, "POST", "keepalive", token, "")
	require.Equal(t, 405, status)
	_, b = request(t, h, "GET", "ipgroups?_start=9223372036854775807&_length=1", token, "")
	data := b["data"].(map[string]any)
	require.GreaterOrEqual(t, data["pageNumber"].(float64), float64(1))
	require.Empty(t, data["items"])
}
