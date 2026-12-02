package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func testPackage(auth pkgspec.Auth) *pkgspec.Package {
	return &pkgspec.Package{Connector: pkgspec.Connector{HTTP: pkgspec.HTTP{BaseURL: "${config.base_url}"}, Auth: auth}, Operations: []pkgspec.Operation{{ID: "test.read", Kind: "readonly", Input: pkgspec.Schema{"type": "object"}, Request: pkgspec.Request{Method: "GET", Path: "/data"}, Response: pkgspec.Response{Data: "resp.body"}}}}
}
func testDevice(p *pkgspec.Package, url string) Device {
	return Device{ID: "test-device", PackageRef: p, Config: map[string]any{"base_url": url, "username": "fake-user", "app_id": "ak_test"}, Secret: map[string]any{"password": "fake-password", "token": "fake-token", "app_secret": "sk_test"}}
}
func engine() *Executor {
	return New(Options{Expressions: expr.New(expr.Options{Now: func() time.Time { return time.Unix(1700000000, 0) }, UUID: func() string { return "00000000-0000-4000-8000-000000000001" }}), RetryDelay: time.Millisecond})
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func TestAuthenticationStrategies(t *testing.T) {
	for _, kind := range []string{"none", "basic", "bearer", "apikey-header", "apikey-query"} {
		t.Run(kind, func(t *testing.T) { checkAuthentication(t, kind) })
	}
}
func signAuth() pkgspec.Auth {
	return pkgspec.Auth{Type: "sign", Sign: pkgspec.SignAuth{Vars: pkgspec.OrderedExpressions{{Name: "ts", Expr: "string(unixSeconds(now))"}, {Name: "nonce", Expr: "uuid()"}, {Name: "msgParts", Expr: "[request.query, request.bodyText].filter(s, s != '')"}}, Headers: map[string]any{"X-Ca-Key": "${config.app_id}", "X-Ca-Nonce": "${vars.nonce}", "X-Ca-TimeStamp": "${vars.ts}", "X-Ca-Sign": "${hmacSHA256Hex('appId=' + config.app_id + '&appSecret=' + secret.app_secret + '&timestamp=' + vars.ts + '&nonce=' + vars.nonce, request.path + (vars.msgParts.size() > 0 ? '?' + vars.msgParts.join('&') : ''))}"}}}
}
func TestATrustSignatureFixedVectors(t *testing.T) {
	for _, v := range []signatureVector{
		{"/api/v3/user/list", map[string]any{"page": 1, "size": 10}, map[string]any{"name": "alice"}, "14f2809dd812680e8ed1265474f435988800339a9e63247ecfba90d454714ea2"},
		{"/api/v3/user/list", map[string]any{"page": 1, "size": 10}, nil, "84e572288745f55a6192e0affd48321177ff5cc2198477861e9da8ee1dd51fa4"},
		{"/api/v3/user/create", nil, map[string]any{"name": "alice"}, "371f755eb863a42732fbf1a7c6b3fae9c20ddcf2aa7be99c08508f84cbc09b0b"},
		{"/api/v3/ping", nil, nil, "36f8fe488c810407af2baaa08a95bca64be5dde67d4c4bcd662dd9e0c6981ab2"},
	} {
		t.Run(v.sign, func(t *testing.T) { checkSignatureVector(t, v) })
	}
}
func sessionAuth() pkgspec.Auth {
	return pkgspec.Auth{Type: "session", Session: pkgspec.SessionAuth{Login: pkgspec.Login{Request: pkgspec.Request{Method: "POST", Path: "/login", Body: map[string]any{"password": "${secret.password}"}}, Success: "resp.status == 200 && resp.body.code == 0", Extract: map[string]string{"token": "resp.body.token"}}, Apply: pkgspec.Apply{Cookies: map[string]any{"SESSIONID": "${auth.token}"}, Headers: map[string]any{"X-Session": "${auth.token}"}}, TTL: "20m", ReloginWhen: "resp.status == 401 || (has(resp.body.code) && resp.body.code == 401)"}}
}
func TestSessionSingleflightExpiryAndOneRelogin(t *testing.T) {
	var logins, calls atomic.Int32
	var expired, alwaysInvalid atomic.Bool
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			n := logins.Add(1)
			time.Sleep(10 * time.Millisecond)
			writeJSON(w, map[string]any{"code": 0, "token": fmt.Sprint(n)})
			return
		}
		calls.Add(1)
		c, _ := r.Cookie("SESSIONID")
		if alwaysInvalid.Load() || (expired.Load() && c.Value == "1") {
			writeJSON(w, map[string]any{"code": 401})
			return
		}
		if c == nil || c.Value != r.Header.Get("X-Session") {
			w.WriteHeader(403)
			return
		}
		writeJSON(w, map[string]any{"code": 0})
	}))
	defer s.Close()
	p := testPackage(sessionAuth())
	p.Operations[0].Response.Success = "resp.body.code == 0"
	e := engine()
	defer e.Close()
	d := testDevice(p, s.URL)
	run := func() {
		var wg sync.WaitGroup
		errs := make(chan error, 20)
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); _, err := e.Invoke(context.Background(), d, "test.read", nil); errs <- err }()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			require.NoError(t, err)
		}
	}
	run()
	require.EqualValues(t, 1, logins.Load())
	expired.Store(true)
	run()
	require.EqualValues(t, 2, logins.Load())
	alwaysInvalid.Store(true)
	before := calls.Load()
	_, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_AUTH")
	require.EqualValues(t, 2, calls.Load()-before)
	require.EqualValues(t, 3, logins.Load())
}
func TestEgressInputMappingRedactionAndTemplates(t *testing.T) {
	var body, query, path string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		query = r.URL.RawQuery
		path = r.URL.EscapedPath()
		writeJSON(w, map[string]any{"code": 9, "message": "echo fake-password", "items": []any{1, 2}, "total": 2})
	}))
	defer s.Close()
	e := engine()
	defer e.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	d := testDevice(p, s.URL)
	for _, bad := range []string{"http://evil/x", "//evil/x", "https:evil", "/x?bypass=true"} {
		p.Operations[0].Request.Path = bad
		_, err := e.Invoke(context.Background(), d, "test.read", nil)
		require.ErrorContains(t, err, "SF_EGRESS_DENIED")
	}
	p.Connector.Templates = map[string]pkgspec.Template{"base": {Request: pkgspec.Request{Method: "POST", Path: "/objects/${input.id}", Body: map[string]any{"z": "<>&", "a": "${input.n}", "module": "${op.params.module}"}}}}
	p.Operations[0].Request = pkgspec.Request{Template: "base", Params: map[string]any{"module": "fw"}, Query: map[string]any{"z": "a b&", "a": 1}}
	p.Operations[0].Input = pkgspec.Schema{"type": "object", "required": []any{"id"}, "properties": map[string]any{"id": map[string]any{"type": "string"}, "n": map[string]any{"type": "integer", "default": 3}}}
	_, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.ErrorContains(t, err, "SF_INPUT_INVALID")
	require.Contains(t, err.Error(), "id")
	result, err := e.Invoke(context.Background(), d, "test.read", map[string]any{"id": "a/b"})
	require.NoError(t, err)
	require.Equal(t, `{"a":3,"module":"fw","z":"<>&"}`, body)
	require.Equal(t, "a=1&z=a+b%26", query)
	require.Equal(t, "/objects/a%2Fb", path)
	require.NotNil(t, result.Data)
	p.Operations[0].Response = pkgspec.Response{Success: "resp.body.code == 0", Error: map[string]string{"code": "string(resp.body.code)", "message": "resp.body.message"}}
	_, err = e.Invoke(context.Background(), d, "test.read", map[string]any{"id": "x"})
	require.ErrorContains(t, err, "SF_UPSTREAM_ERROR")
	require.ErrorContains(t, err, "***")
	require.NotContains(t, err.Error(), "fake-password")
	_, err = e.Invoke(context.Background(), d, "absent", nil)
	require.ErrorContains(t, err, "SF_OPERATION_NOT_FOUND")
}
func TestPaginationTypesAndLimits(t *testing.T) {
	for _, kind := range []string{"offset", "page", "cursor"} {
		t.Run(kind, func(t *testing.T) { checkPaginationKind(t, kind) })
	}
}
func TestRetriesLimitsTLSAndProtocol(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(503)
		_, _ = w.Write([]byte("unavailable"))
	}))
	defer s.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	e := engine()
	defer e.Close()
	d := testDevice(p, s.URL)
	_, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_UNAVAILABLE")
	require.EqualValues(t, 1, calls.Load())
	p.Operations[0].Idempotent = true
	calls.Store(0)
	_, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.Error(t, err)
	require.EqualValues(t, 3, calls.Load())
	d.ID = "limited"
	d.RateLimit = &pkgspec.RateLimit{RPS: 0.01, Burst: 1}
	p.Operations[0].Idempotent = false
	_, _ = e.Invoke(context.Background(), d, "test.read", nil)
	// The exhausted bucket needs 100 seconds to refill; a generous deadline
	// still rejects immediately without risking expiry during request setup.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err = e.Invoke(ctx, d, "test.read", nil)
	require.ErrorContains(t, err, "SF_RATE_LIMITED")
	tls := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, map[string]any{"ok": true}) }))
	defer tls.Close()
	p.Connector.HTTP.TLSVerify = false
	d = testDevice(p, tls.URL)
	d.ID = "tls"
	r, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.True(t, r.InsecureTLS)
	large := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(strings.Repeat("x", 100))) }))
	defer large.Close()
	p.Connector.HTTP.MaxResponseBytes = 10
	d = testDevice(p, large.URL)
	d.ID = "large"
	r, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.True(t, r.Truncated)
	require.Equal(t, strings.Repeat("x", 10), r.Data)
}

func checkAuthentication(t *testing.T, kind string) {
	t.Helper()
	a := pkgspec.Auth{Type: kind}
	switch kind {
	case "basic":
		a.Basic = pkgspec.BasicAuth{Username: "${config.username}", Password: "${secret.password}"}
	case "bearer":
		a.Bearer.Token = "${secret.token}"
	case "apikey-header", "apikey-query":
		a.Type = "apikey"
		a.APIKey = pkgspec.APIKeyAuth{In: strings.TrimPrefix(kind, "apikey-"), Name: "X-Key", Value: "${secret.token}"}
	}
	var checkErr string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkErr = checkAuthRequest(kind, r)
		writeJSON(w, map[string]any{"ok": true})
	}))
	defer s.Close()
	e := engine()
	defer e.Close()
	result, err := e.Invoke(context.Background(), testDevice(testPackage(a), s.URL), "test.read", map[string]any{})
	require.NoError(t, err)
	require.Empty(t, checkErr)
	require.Equal(t, map[string]any{"ok": true}, result.Data)
}

func checkAuthRequest(kind string, r *http.Request) string {
	switch kind {
	case "none":
		if r.Header.Get("Authorization") != "" {
			return "unexpected auth"
		}
	case "basic":
		u, p, ok := r.BasicAuth()
		if !ok || u != "fake-user" || p != "fake-password" {
			return "basic mismatch"
		}
	case "bearer":
		if r.Header.Get("Authorization") != "Bearer fake-token" {
			return "bearer mismatch"
		}
	case "apikey-header":
		if r.Header.Get("X-Key") != "fake-token" {
			return "key mismatch"
		}
	case "apikey-query":
		if r.URL.Query().Get("X-Key") != "fake-token" {
			return "query key mismatch"
		}
	}
	return ""
}

type signatureVector struct {
	path        string
	query, body map[string]any
	sign        string
}

func checkSignatureVector(t *testing.T, v signatureVector) {
	t.Helper()
	var sign, body, query string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sign = r.Header.Get("X-Ca-Sign")
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		query = r.URL.RawQuery
		writeJSON(w, map[string]any{"ok": true})
	}))
	defer s.Close()
	p := testPackage(signAuth())
	p.Operations[0].Request = pkgspec.Request{Method: "POST", Path: v.path, Query: v.query, Body: v.body}
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, s.URL), "test.read", nil)
	require.NoError(t, err)
	require.Equal(t, v.sign, sign)
	if v.body != nil {
		require.Equal(t, `{"name":"alice"}`, body)
	} else {
		require.Empty(t, body)
	}
	if v.query != nil {
		require.Equal(t, "page=1&size=10", query)
	} else {
		require.Empty(t, query)
	}
}

func checkPaginationKind(t *testing.T, kind string) {
	t.Helper()
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(calls.Add(1))
		q := r.URL.Query()
		key, expected := expectedPagination(kind, n)
		if q.Get(key) != expected {
			w.WriteHeader(400)
			return
		}
		next := ""
		if n < 3 {
			next = fmt.Sprint(n + 1)
		}
		writeJSON(w, map[string]any{"items": []any{n*2 - 1, n * 2}, "total": 6, "next": next})
	}))
	defer s.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Operations[0].Pagination = &pkgspec.Pagination{Type: kind, PageSize: 2, MaxPages: 10, NextCursor: "resp.body.next"}
	p.Operations[0].Response = pkgspec.Response{Items: "resp.body.items", Total: "resp.body.total"}
	e := engine()
	defer e.Close()
	d := testDevice(p, s.URL)
	r, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.Len(t, r.Items, 6)
	require.Equal(t, 3, r.Pages)
	calls.Store(0)
	r, err = e.Invoke(context.Background(), d, "test.read", nil, WithLimit(3))
	require.NoError(t, err)
	require.Len(t, r.Items, 3)
	require.Equal(t, 2, r.Pages)
	calls.Store(0)
	p.Operations[0].Pagination.MaxPages = 1
	r, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.Len(t, r.Items, 2)
	require.True(t, r.Truncated)
}

func expectedPagination(kind string, page int) (string, string) {
	switch kind {
	case "page":
		return "page", fmt.Sprint(page)
	case "cursor":
		if page == 1 {
			return "cursor", ""
		}
		return "cursor", fmt.Sprint(page)
	default:
		return "offset", fmt.Sprint((page - 1) * 2)
	}
}
