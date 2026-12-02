package executor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestSessionSkipIfAvoidsPreflightAndLogin(t *testing.T) {
	var logins atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/data" {
			logins.Add(1)
			writeJSON(w, map[string]any{"code": 0, "token": "fake-oauth-token"})
			return
		}
		if r.Header.Get("Authorization") != "Basic ZmFrZS11c2VyOmZha2UtcGFzc3dvcmQ=" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	}))
	defer s.Close()
	a := sessionAuth()
	raw, err := json.Marshal(a.Session)
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(raw, &fields))
	fields["skipIf"] = "config.auth_mode == 'basic'"
	raw, err = json.Marshal(fields)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &a.Session))
	a.Session.Before = []pkgspec.LoginRequest{a.Session.Login}
	a.Session.Apply.Cookies = nil
	a.Session.Apply.Headers = map[string]any{"Authorization": "${config.auth_mode == 'basic' ? 'Basic ' + base64Encode(config.username + ':' + secret.password) : 'Bearer ' + auth.token}"}
	d := testDevice(testPackage(a), s.URL)
	d.Config["auth_mode"] = "basic"
	e := engine()
	defer e.Close()
	_, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.Zero(t, logins.Load())
}

func TestRateLimitRetryBoundedAndIdempotent(t *testing.T) {
	for _, idempotent := range []bool{false, true} {
		t.Run(map[bool]string{false: "non-idempotent", true: "idempotent"}[idempotent], func(t *testing.T) {
			var calls atomic.Int32
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
			}))
			defer s.Close()
			p := testPackage(pkgspec.Auth{Type: "none"})
			p.Operations[0].Idempotent = idempotent
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(p, s.URL), "test.read", nil)
			require.ErrorContains(t, err, "SF_UPSTREAM_HTTP")
			require.EqualValues(t, map[bool]int{false: 1, true: 3}[idempotent], calls.Load())
		})
	}
}

func TestRateLimitRetryAfterCancellation(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer s.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Operations[0].Idempotent = true
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// send consults the clock when parsing Retry-After, after receiving the
	// response. Cancel there so setup time cannot consume the test's budget.
	e := New(Options{Expressions: expr.New(expr.Options{Now: func() time.Time {
		if calls.Load() > 0 {
			cancel()
		}
		return time.Unix(1700000000, 0)
	}})})
	defer e.Close()
	_, err := e.Invoke(ctx, testDevice(p, s.URL), "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_TIMEOUT")
	require.ErrorContains(t, err, "upstream retry deadline exceeded")
	require.EqualValues(t, 1, calls.Load())
}

func TestRetryAfterDelayFormatsAndOverflow(t *testing.T) {
	now := time.Date(2026, 10, 18, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		value string
		want  time.Duration
	}{
		{"2", 2 * time.Second},
		{now.Add(3 * time.Second).Format(http.TimeFormat), 3 * time.Second},
		{now.Add(-time.Hour).Format(http.TimeFormat), time.Millisecond},
		{"-1", time.Millisecond}, {"invalid", time.Millisecond}, {"", time.Millisecond},
		{"9223372036854775807", time.Duration(1<<63 - 1)},
		{"9999999999999999999999999999", time.Duration(1<<63 - 1)},
	} {
		require.Equal(t, tc.want, retryAfterDelay(tc.value, now, time.Millisecond), tc.value)
	}
}

func TestRetryAfterIsBoundedByConnectorTimeout(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer s.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Connector.HTTP.Timeout = "200ms"
	p.Operations[0].Idempotent = true
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, s.URL), "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_TIMEOUT")
	require.ErrorContains(t, err, "upstream retry deadline exceeded")
	require.EqualValues(t, 1, calls.Load())
}
