package executor

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestSessionTTLRejectionAndDeviceIsolation(t *testing.T) {
	var logins atomic.Int32
	var reject atomic.Bool
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			logins.Add(1)
			writeSessionLogin(w, reject.Load())
			return
		}
		writeJSON(w, map[string]any{"code": 0})
	}))
	defer s.Close()
	now := time.Unix(1700000000, 0)
	e := New(Options{Expressions: expr.New(expr.Options{Now: func() time.Time { return now }})})
	defer e.Close()
	p := testPackage(sessionAuth())
	p.Connector.HTTP.RateLimit = pkgspec.RateLimit{RPS: 1000, Burst: 100}
	d := testDevice(p, s.URL)
	_, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	now = now.Add(19 * time.Minute)
	_, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.EqualValues(t, 1, logins.Load())
	now = now.Add(time.Minute)
	_, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.EqualValues(t, 2, logins.Load())
	d.ID = "another-device"
	_, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.EqualValues(t, 3, logins.Load())
	e.Forget(d.ID)
	reject.Store(true)
	_, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_AUTH")
	require.EqualValues(t, 4, logins.Load())
}
func TestOutboundRedirectNeverContactsOtherOrigin(t *testing.T) {
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL+"/stolen", 302) }))
	defer source.Close()
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(testPackage(pkgspec.Auth{Type: "bearer", Bearer: pkgspec.BearerAuth{Token: "${secret.token}"}}), source.URL), "test.read", nil)
	require.ErrorContains(t, err, "SF_EGRESS_DENIED")
	require.Zero(t, hits.Load())
}
func TestTimeoutConnectionAndConcurrencyLimit(t *testing.T) {
	t.Run("timeout retries", testTimeoutRetries)
	t.Run("concurrency", testConcurrencyLimit)
	t.Run("connection refused", testConnectionRefused)
}

func testTimeoutRetries(t *testing.T) {
	var calls atomic.Int32
	finished := make(chan struct{}, 4)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		<-r.Context().Done()
		finished <- struct{}{}
	}))
	defer s.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	// Leave room for connection setup under contention. The handler cannot
	// finish successfully, even if the timeout goroutine is scheduled late.
	p.Connector.HTTP.Timeout = "200ms"
	p.Connector.HTTP.RateLimit = pkgspec.RateLimit{RPS: 1000, Burst: 100}
	e := engine()
	defer e.Close()
	d := testDevice(p, s.URL)
	_, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_TIMEOUT")
	require.EqualValues(t, 1, calls.Load())
	awaitTestSignal(t, finished)
	p.Operations[0].Idempotent = true
	_, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_TIMEOUT")
	require.EqualValues(t, 4, calls.Load())
	for range 3 {
		awaitTestSignal(t, finished)
	}
}

func testConcurrencyLimit(t *testing.T) {
	var active, peak atomic.Int32
	started, release := make(chan struct{}, 2), make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := active.Add(1)
		defer active.Add(-1)
		for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
		}
		started <- struct{}{}
		select {
		case <-r.Context().Done():
			return
		case <-release:
			writeJSON(w, map[string]any{"ok": true})
		}
	}))
	defer s.Close()
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Connector.HTTP.RateLimit = pkgspec.RateLimit{RPS: 1000, Burst: 100}
	e := engine()
	defer e.Close()
	d := testDevice(p, s.URL)
	d.MaxConcurrency = 1
	done := make(chan error, 1)
	go func() { _, err := e.Invoke(context.Background(), d, "test.read", nil); done <- err }()
	awaitTestSignal(t, started) // The first request owns the slot until explicitly released.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := e.Invoke(ctx, d, "test.read", nil)
	require.ErrorContains(t, err, "SF_RATE_LIMITED")
	unblock()
	require.NoError(t, <-done)
	require.EqualValues(t, 1, peak.Load())
}

func testConnectionRefused(t *testing.T) {
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closed.Close()
	e := engine()
	defer e.Close()
	d := testDevice(testPackage(pkgspec.Auth{Type: "none"}), closed.URL)
	_, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_HTTP")
}
func TestProtocolMappingJSONDetectionAndSecretResult(t *testing.T) {
	for _, tc := range []protocolCase{
		{name: "sniff-json", body: `{"ok":true}`, data: map[string]any{"ok": true}},
		{name: "text", content: "text/plain", body: "hello", data: "hello"},
		{name: "invalid-json", content: "application/problem+json", body: "{bad", code: "SF_UPSTREAM_PROTOCOL"},
		{name: "truncated-json", content: "application/json", body: `{"ok":true}`, max: 4, data: `{"ok`, truncated: true},
		{name: "secret-result", content: "application/json", body: `{"password":"fake-password"}`, data: map[string]any{"password": "***"}},
	} {
		t.Run(tc.name, func(t *testing.T) { checkProtocolCase(t, tc) })
	}
}
func TestSessionRetryExactlyOnceIncludingHTTPFailures(t *testing.T) {
	var logins, requests atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			logins.Add(1)
			writeJSON(w, map[string]any{"code": 0, "token": "fake"})
			return
		}
		if requests.Add(1) == 1 {
			writeJSON(w, map[string]any{"code": 401})
			return
		}
		w.WriteHeader(503)
	}))
	defer s.Close()
	p := testPackage(sessionAuth())
	p.Operations[0].Idempotent = true
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, s.URL), "test.read", nil)
	require.Error(t, err)
	require.EqualValues(t, 2, logins.Load())
	require.EqualValues(t, 2, requests.Load(), "the single auth retry must not start another transport retry cycle")
}

func TestTemplateParamsAndPaginationDriveRequestValues(t *testing.T) {
	var calls atomic.Int32
	var bodies []map[string]any
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		bodies = append(bodies, body)
		n := calls.Add(1)
		writeJSON(w, map[string]any{"items": []any{n}, "total": 3})
	}))
	defer s.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Connector.Templates = map[string]pkgspec.Template{"rpc": {Request: pkgspec.Request{Method: "POST", Path: "/rpc", Body: map[string]any{"page": "${default(input.page, 1)}", "module": "${op.params.module}"}}}}
	p.Operations[0].Request = pkgspec.Request{Template: "rpc", Params: map[string]any{"module": "${input.module}"}}
	p.Operations[0].Response = pkgspec.Response{Items: "resp.body.items", Total: "resp.body.total"}
	p.Operations[0].Pagination = &pkgspec.Pagination{Type: "page", PageSize: 1, MaxPages: 5}
	e := engine()
	defer e.Close()
	r, err := e.Invoke(context.Background(), testDevice(p, s.URL), "test.read", map[string]any{"module": "fw"})
	require.NoError(t, err)
	require.Len(t, r.Items, 3)
	for i, b := range bodies {
		require.EqualValues(t, i+1, b["page"])
		require.Equal(t, "fw", b["module"])
	}
}

func TestBaseURLIsEvaluatedForEveryInvocation(t *testing.T) {
	var first, second atomic.Int32
	a := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { first.Add(1); writeJSON(w, map[string]any{}) }))
	defer a.Close()
	b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { second.Add(1); writeJSON(w, map[string]any{}) }))
	defer b.Close()
	now := time.Unix(1700000000, 0)
	e := New(Options{Expressions: expr.New(expr.Options{Now: func() time.Time { return now }})})
	defer e.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Connector.HTTP.BaseURL = "${unixSeconds(now) == 1700000000 ? config.first : config.second}"
	d := testDevice(p, a.URL)
	d.Config["first"] = a.URL
	d.Config["second"] = b.URL
	_, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	now = now.Add(time.Second)
	_, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.EqualValues(t, 1, first.Load())
	require.EqualValues(t, 1, second.Load())
}

func TestIdempotentRetriesServerErrorWithMalformedJSON(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if calls.Add(1) < 3 {
			w.WriteHeader(503)
			_, _ = io.WriteString(w, "{broken")
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	}))
	defer s.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Operations[0].Idempotent = true
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, s.URL), "test.read", nil)
	require.NoError(t, err)
	require.EqualValues(t, 3, calls.Load())
}

type protocolCase struct {
	name, content, body, code string
	max                       int
	data                      any
	truncated                 bool
}

func checkProtocolCase(t *testing.T, tc protocolCase) {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", tc.content)
		_, _ = io.WriteString(w, tc.body)
	}))
	defer s.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	if tc.max > 0 {
		p.Connector.HTTP.MaxResponseBytes = tc.max
	}
	e := engine()
	defer e.Close()
	r, err := e.Invoke(context.Background(), testDevice(p, s.URL), "test.read", nil)
	if tc.code != "" {
		require.ErrorContains(t, err, tc.code)
		return
	}
	require.NoError(t, err)
	require.Equal(t, tc.data, r.Data)
	require.Equal(t, tc.truncated, r.Truncated)
}

func writeSessionLogin(w http.ResponseWriter, reject bool) {
	if reject {
		writeJSON(w, map[string]any{"code": 401})
		return
	}
	writeJSON(w, map[string]any{"code": 0, "token": "fake"})
}
