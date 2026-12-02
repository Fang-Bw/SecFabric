package onesig

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
	"github.com/stretchr/testify/require"
)

func signedOneSIG(body string) *http.Request {
	q := url.Values{"apikey": {"fake-mock-api-key"}, "timestamp": {"1791331200"}}
	mac := hmac.New(sha1.New, []byte("fake-http-credential"))
	_, _ = mac.Write([]byte("fake-mock-api-key1791331200"))
	q.Set("sign", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	return httptest.NewRequest("POST", "/v3/blacklist/inbound/list?"+q.Encode(), strings.NewReader(body))
}
func TestOneSIGMockSignedPagingAndSharedStory(t *testing.T) {
	h := New(42, "fake-http-credential")
	first := httptest.NewRecorder()
	h.ServeHTTP(first, signedOneSIG(`{"pageNo":1,"pageSize":2,"objectType":"ip"}`))
	require.Equal(t, 200, first.Code)
	var payload struct {
		Data struct {
			List  []map[string]any `json:"list"`
			Total int              `json:"total"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(first.Body.Bytes(), &payload))
	require.Len(t, payload.Data.List, 2)
	require.Equal(t, 60, payload.Data.Total)
	require.Equal(t, datasources.World(42)[0].IP, payload.Data.List[0]["object"])
	require.Equal(t, datasources.World(42)[1].IP, payload.Data.List[1]["object"])
	last := httptest.NewRecorder()
	h.ServeHTTP(last, signedOneSIG(`{"pageNo":32,"pageSize":2,"objectType":"ip"}`))
	require.Contains(t, last.Body.String(), `"list":[]`)
	req := signedOneSIG(`{}`)
	q := req.URL.Query()
	q.Set("sign", "fake-invalid")
	req.URL.RawQuery = q.Encode()
	bad := httptest.NewRecorder()
	h.ServeHTTP(bad, req)
	require.Equal(t, 401, bad.Code)
	require.Contains(t, bad.Body.String(), `"responseCode":401`)
	require.NotContains(t, bad.Body.String(), "fake-http-credential")
	failure := httptest.NewRecorder()
	h.ServeHTTP(failure, signedOneSIG(`{"search":"bizfail"}`))
	require.Equal(t, 200, failure.Code)
	require.Contains(t, failure.Body.String(), `"responseCode":1001`)
	malformed := httptest.NewRecorder()
	h.ServeHTTP(malformed, signedOneSIG(`{`))
	require.Equal(t, 400, malformed.Code)
}
