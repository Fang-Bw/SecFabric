package flocks

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/executor/mock"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

// The adapter comes from the complete pinned input through Convert and its file
// reload/validation gate. Expected messages and signatures are independent
// literals, not values produced by the adapter's own authentication helper.
func TestConvertedATrustSignatureGoldenVectors(t *testing.T) {
	p := convertedAuthPackage(t, "sangfor_atrust_v3")
	operation := authOperation(t, p, "POST", "/api/v3/user/create")
	for _, tt := range []struct {
		name                      string
		query                     map[string]any
		body, preimage, signature string
		wire                      url.Values
	}{
		{"R2 fixed create vector", map[string]any{}, `{"name":"alice"}`, `/api/v3/user/create?{"name":"alice"}`, "371f755eb863a42732fbf1a7c6b3fae9c20ddcf2aa7be99c08508f84cbc09b0b", url.Values{}},
		{"raw Unicode spaces list boolean and null", map[string]any{"q": "蓝 团", "tag": []any{"a/b", nil, "x y"}, "enabled": true, "ignored": nil}, `{"name":"测试 x"}`, `/api/v3/user/create?enabled=true&q=蓝 团&tag=a/b&tag=x y&{"name":"测试 x"}`, "b6ccfde863a2e89894ee35c611a1d6d3de686eff2f491fb5ea6657c400e7abb0", url.Values{"enabled": {"true"}, "q": {"蓝 团"}, "tag": {"a/b", "x y"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// Independent standard-library cross-check protects the literal fixture.
			mac := hmac.New(sha256.New, []byte("appId=ak_test&appSecret=sk_test&timestamp=1700000000&nonce=00000000-0000-4000-8000-000000000001"))
			_, err := mac.Write([]byte(tt.preimage))
			require.NoError(t, err)
			require.Equal(t, tt.signature, hex.EncodeToString(mac.Sum(nil)))
			received := make(chan authWireRequest, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, readErr := io.ReadAll(r.Body)
				received <- authWireRequest{r.Method, r.URL.Path, r.URL.Query(), r.Header.Clone(), string(body), readErr}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"code":0,"accepted":true}`))
			}))
			t.Cleanup(server.Close)
			engine := authExecutor(t)
			body := map[string]any{"name": "alice"}
			if tt.name != "R2 fixed create vector" {
				body["name"] = "测试 x"
			}
			result, err := engine.Invoke(context.Background(), executor.Device{ID: tt.name, PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"app_id": "ak_test", "app_secret": "sk_test"}}, operation, map[string]any{"query": tt.query, "body": body})
			require.NoError(t, err)
			require.Equal(t, true, result.Data.(map[string]any)["accepted"])
			request := <-received
			require.NoError(t, request.err)
			require.Equal(t, "POST", request.method)
			require.Equal(t, "/api/v3/user/create", request.path)
			require.Equal(t, tt.wire, request.query)
			require.Equal(t, tt.body, request.body)
			require.Equal(t, "ak_test", request.headers.Get("X-Ca-Key"))
			require.Equal(t, "1700000000", request.headers.Get("X-Ca-TimeStamp"))
			require.Equal(t, "00000000-0000-4000-8000-000000000001", request.headers.Get("X-Ca-Nonce"))
			require.Equal(t, tt.signature, request.headers.Get("X-Ca-Sign"))
			require.Equal(t, "locale=zh-cn", request.headers.Get("Cookie"))
		})
	}
}

type authWireRequest struct {
	method, path string
	query        url.Values
	headers      http.Header
	body         string
	err          error
}

func TestConvertedSecGateSessionRPCEnvelopeAndBusinessErrors(t *testing.T) {
	p := convertedAuthPackage(t, "secgate3600_v3_6_6_0")
	operation := ""
	for _, o := range p.Operations {
		if o.Request.Template == "rest_envelope" && o.Request.Params["module"] == "aaa" && o.Request.Params["function"] == "get_authsrv_list" {
			operation = o.ID
			break
		}
	}
	require.NotEmpty(t, operation)
	for _, tt := range []struct {
		name     string
		response map[string]any
		success  bool
	}{
		{"success marker", map[string]any{"success": true, "result": map[string]any{"items": []any{"fixture-auth-server"}}}, true},
		{"head success code", map[string]any{"head": map[string]any{"error_code": "success"}, "result": map[string]any{"items": []any{"fixture-auth-server"}}}, true},
		{"head business error", map[string]any{"head": map[string]any{"error_code": 17, "error_string": "fixture-denied"}}, false},
		{"result business error", map[string]any{"result": map[string]any{"error_code": 9, "error_string": "fixture-denied"}}, false},
		{"missing success marker", map[string]any{"result": map[string]any{"items": []any{}}}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rules := []pkgspec.MockRule{
				{Match: pkgspec.MockMatch{Method: "POST", Path: "/v1.0/login", BodyJSON: map[string]any{"username": "fake-user", "password": "fake-password"}}, Respond: pkgspec.MockResponse{Status: 200, Headers: map[string]string{"Set-Cookie": "PHPSESSID=fake-php-session; Path=/; HttpOnly"}, Body: map[string]any{"success": true, "result": map[string]any{"token": "fake-rpc-token"}}}},
				{Match: pkgspec.MockMatch{Method: "POST", Path: "/v1.0/rest/", Cookies: map[string]any{"PHPSESSID": "fake-php-session", "token": "fake-rpc-token"}, BodyJSON: []any{map[string]any{"head": map[string]any{"module": "aaa", "function": "get_authsrv_list", "page_index": 2, "page_size": 7}, "body": map[string]any{"name": "fixture-auth-server"}}}}, Respond: pkgspec.MockResponse{Status: 200, Body: tt.response}},
			}
			server := mock.New(rules)
			t.Cleanup(server.Close)
			result, err := authExecutor(t).Invoke(context.Background(), sessionAuthDevice(p, server.URL), operation, map[string]any{"page": 2, "page_size": 7, "body": map[string]any{"name": "fixture-auth-server"}})
			require.NoError(t, server.Verify())
			if !tt.success {
				var failure *executor.Error
				require.ErrorAs(t, err, &failure)
				require.Equal(t, "SF_UPSTREAM_ERROR", failure.Code)
				return
			}
			require.NoError(t, err)
			require.Equal(t, []any{"fixture-auth-server"}, result.Data.(map[string]any)["result"].(map[string]any)["items"])
		})
	}
}

func TestConvertedAFSessionCookieAndObjPatch(t *testing.T) {
	for _, version := range []string{"sangfor_af_v8_0_48", "sangfor_af_v8_0_85"} {
		t.Run(version, func(t *testing.T) {
			p := convertedAuthPackage(t, version)
			operation := authOperation(t, p, "PATCH", "/api/v1/namespaces/public/ipgroups/${input.uuid}")
			for _, success := range []bool{true, false} {
				testConvertedAFPatch(t, p, operation, success)
			}
		})
	}
}
func testConvertedAFPatch(t *testing.T, p *pkgspec.Package, operation string, success bool) {
	t.Helper()
	response := map[string]any{"code": 0, "data": map[string]any{"uuid": "g/1", "updated": true}}
	if !success {
		response = map[string]any{"code": 1002, "message": "fixture-denied"}
	}
	entries := []any{map[string]any{"start": "192.0.2.8", "end": "192.0.2.8"}}
	rules := []pkgspec.MockRule{
		{Match: pkgspec.MockMatch{Method: "POST", Path: "/api/v1/namespaces/public/login", BodyJSON: map[string]any{"name": "fake-user", "password": "fake-password"}}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"code": 0, "data": map[string]any{"loginResult": map[string]any{"token": "fake-af-token"}}}}},
		{Match: pkgspec.MockMatch{Method: "PATCH", Path: "/api/v1/namespaces/public/ipgroups/g%2F1", Cookies: map[string]any{"token": "fake-af-token"}, BodyJSON: map[string]any{"obj": map[string]any{"ipRanges": entries}}}, Respond: pkgspec.MockResponse{Status: 200, Body: response}},
	}
	server := mock.New(rules)
	t.Cleanup(server.Close)
	result, err := authExecutor(t).Invoke(context.Background(), sessionAuthDevice(p, server.URL), operation, map[string]any{"uuid": "g/1", "body": map[string]any{"ipRanges": entries}})
	require.NoError(t, server.Verify())
	if !success {
		var failure *executor.Error
		require.ErrorAs(t, err, &failure)
		require.Equal(t, "SF_UPSTREAM_ERROR", failure.Code)
		return
	}
	require.NoError(t, err)
	require.Equal(t, true, result.Data.(map[string]any)["updated"])
}

func convertedAuthPackage(t *testing.T, name string) *pkgspec.Package {
	t.Helper()
	p, _, err := (Converter{}).Convert(context.Background(), conv.Source{Path: filepath.Join(referenceDir(t, false), name)}, conv.Options{})
	require.NoError(t, err)
	require.NotNil(t, p)
	return p
}
func authOperation(t *testing.T, p *pkgspec.Package, method, path string) string {
	t.Helper()
	for _, o := range p.Operations {
		if o.Request.Method == method && o.Request.Path == path {
			return o.ID
		}
	}
	t.Fatalf("converted operation missing: %s %s", method, path)
	return ""
}
func authExecutor(t *testing.T) *executor.Executor {
	t.Helper()
	e := executor.New(executor.Options{Expressions: expr.New(expr.Options{Now: func() time.Time { return time.Unix(1700000000, 0) }, UUID: func() string { return "00000000-0000-4000-8000-000000000001" }}), RetryDelay: time.Millisecond})
	t.Cleanup(e.Close)
	return e
}
func sessionAuthDevice(p *pkgspec.Package, url string) executor.Device {
	return executor.Device{ID: "converted-auth-fixture", PackageRef: p, Config: map[string]any{"base_url": url, "tls_verify": true}, Secret: map[string]any{"username": "fake-user", "password": "fake-password"}}
}

func TestConvertedSessionsRejectEmptyLoginToken(t *testing.T) {
	for _, name := range []string{"secgate3600_v3_6_6_0", "sangfor_af_v8_0_85"} {
		t.Run(name, func(t *testing.T) {
			p := convertedAuthPackage(t, name)
			path := "/api/v1/namespaces/public/login"
			body := map[string]any{"name": "fake-user", "password": "fake-password"}
			reply := map[string]any{"code": 0, "data": map[string]any{"loginResult": map[string]any{"token": ""}}}
			if name == "secgate3600_v3_6_6_0" {
				path = "/v1.0/login"
				body = map[string]any{"username": "fake-user", "password": "fake-password"}
				reply = map[string]any{"success": true, "result": map[string]any{"token": ""}}
			}
			server := mock.New([]pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "POST", Path: path, BodyJSON: body}, Respond: pkgspec.MockResponse{Status: 200, Body: reply}}})
			t.Cleanup(server.Close)
			_, err := authExecutor(t).Invoke(context.Background(), sessionAuthDevice(p, server.URL), p.Probe.Operation, p.Probe.Input)
			var failure *executor.Error
			require.ErrorAs(t, err, &failure)
			require.Equal(t, "SF_UPSTREAM_AUTH", failure.Code)
			require.NoError(t, server.Verify(), "an empty login token must not be used for any subsequent device request")
		})
	}
}

func TestConvertedATrustRejectsBusinessError(t *testing.T) {
	p := convertedAuthPackage(t, "sangfor_atrust_v3")
	operation := authOperation(t, p, "POST", "/api/v3/user/create")
	server := mock.New([]pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "POST", Path: "/api/v3/user/create", Headers: map[string]any{"X-Ca-Sign": "371f755eb863a42732fbf1a7c6b3fae9c20ddcf2aa7be99c08508f84cbc09b0b"}, BodyJSON: map[string]any{"name": "alice"}}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"code": "FORBIDDEN", "message": "fixture-denied"}}}})
	t.Cleanup(server.Close)
	_, err := authExecutor(t).Invoke(context.Background(), executor.Device{ID: "atrust-error", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"app_id": "ak_test", "app_secret": "sk_test"}}, operation, map[string]any{"body": map[string]any{"name": "alice"}})
	require.NoError(t, server.Verify())
	var failure *executor.Error
	require.ErrorAs(t, err, &failure)
	require.Equal(t, "SF_UPSTREAM_ERROR", failure.Code)
}
