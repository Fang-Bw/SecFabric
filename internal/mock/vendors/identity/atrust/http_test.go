package atrust

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
	"github.com/stretchr/testify/require"
)

func signedATrust(method, path, body string) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("X-Ca-Key", "fake-mock-api-id")
	r.Header.Set("X-Ca-TimeStamp", "1791331200")
	r.Header.Set("X-Ca-Nonce", "fake-test-nonce")
	keys := []string{}
	for k := range r.URL.Query() {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := []string{}
	for _, k := range keys {
		for _, v := range r.URL.Query()[k] {
			pairs = append(pairs, k+"="+v)
		}
	}
	chunks := []string{}
	if len(pairs) > 0 {
		chunks = append(chunks, strings.Join(pairs, "&"))
	}
	if body != "" {
		chunks = append(chunks, body)
	}
	message := r.URL.Path
	if len(chunks) > 0 {
		message += "?" + strings.Join(chunks, "&")
	}
	mac := hmac.New(sha256.New, []byte("appId=fake-mock-api-id&appSecret=fake-http-credential&timestamp=1791331200&nonce=fake-test-nonce"))
	_, _ = mac.Write([]byte(message))
	r.Header.Set("X-Ca-Sign", hex.EncodeToString(mac.Sum(nil)))
	return r
}
func TestATrustMockRejectsInvalidSignaturesAndPaginatesSharedHosts(t *testing.T) {
	handler := New(42, "fake-http-credential")
	invalid := signedATrust("POST", "/api/v1/device/queryAll", `{"pageIndex":1,"pageSize":2}`)
	invalid.Header.Set("X-Ca-Sign", "fake-invalid")
	denied := httptest.NewRecorder()
	handler.ServeHTTP(denied, invalid)
	require.Equal(t, 403, denied.Code)
	require.Contains(t, denied.Body.String(), `"DENIED"`)
	require.NotContains(t, denied.Body.String(), "fake-http-credential")
	second := httptest.NewRecorder()
	handler.ServeHTTP(second, signedATrust("POST", "/api/v1/device/queryAll", `{"pageIndex":2,"pageSize":2}`))
	require.Equal(t, 200, second.Code)
	var payload struct {
		Data struct {
			Data []map[string]any `json:"data"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(second.Body.Bytes(), &payload))
	require.Len(t, payload.Data.Data, 2)
	require.Equal(t, datasources.World(42)[2].Name, payload.Data.Data[0]["deviceName"])
	require.NotContains(t, payload.Data.Data[0], "ip", "manual defines no device IP field")
	malformed := httptest.NewRecorder()
	handler.ServeHTTP(malformed, signedATrust("POST", "/api/v1/device/queryAll", `{`))
	require.Equal(t, 400, malformed.Code)
	unavailable := httptest.NewRecorder()
	handler.ServeHTTP(unavailable, signedATrust("GET", "/api/v1/monitor/getUserStatus?testMode=unavailable", ""))
	require.Equal(t, 503, unavailable.Code)
}
func TestATrustMockDeterministicPayloadAndBoundary(t *testing.T) {
	h := New(42, "fake-http-credential")
	a, b := httptest.NewRecorder(), httptest.NewRecorder()
	h.ServeHTTP(a, signedATrust("GET", "/api/v3/resource/queryAll?pageSize=2&pageIndex=1", ""))
	h.ServeHTTP(b, signedATrust("GET", "/api/v3/resource/queryAll?pageSize=2&pageIndex=1", ""))
	require.True(t, bytes.Equal(a.Body.Bytes(), b.Body.Bytes()))
	empty := httptest.NewRecorder()
	h.ServeHTTP(empty, signedATrust("POST", "/api/v1/device/queryAll", `{"pageIndex":31,"pageSize":2}`))
	body, _ := io.ReadAll(empty.Result().Body)
	require.Contains(t, string(body), `"data":[]`)
}

func TestATrustHealthProbeRequiresSignature(t *testing.T) {
	h := New(42, "fake-http-credential")
	good := httptest.NewRecorder()
	h.ServeHTTP(good, signedATrust("GET", "/api/v1/authServer/queryAll", ""))
	require.Equal(t, 200, good.Code)
	bad := httptest.NewRecorder()
	h.ServeHTTP(bad, httptest.NewRequest("GET", "/api/v1/authServer/queryAll", nil))
	require.Equal(t, 403, bad.Code)
}
