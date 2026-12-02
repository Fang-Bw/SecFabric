package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func beforeAuth() pkgspec.Auth {
	a := sessionAuth()
	a.Session.Before = []pkgspec.LoginRequest{
		{Request: pkgspec.Request{Method: "GET", Path: "/challenge"}, Extract: map[string]string{"challenge": "resp.body.challenge"}},
		{Request: pkgspec.Request{Method: "POST", Path: "/exchange/${auth.challenge}", Query: map[string]any{"challenge": "${auth.challenge}"}, Headers: map[string]any{"X-Challenge": "${auth.challenge}"}, Body: map[string]any{"challenge": "${auth.challenge}"}}, Success: "resp.status == 200 && resp.body.previous == auth.challenge", Extract: map[string]string{"challenge": "resp.body.next", "previous": "auth.challenge"}},
	}
	a.Session.Login.Body = map[string]any{"password": "${secret.password}", "challenge": "${auth.challenge}"}
	a.Session.Login.Success += " && resp.body.challenge == auth.challenge"
	return a
}

func TestSessionBeforeOrderedMergeReloginAndCachedRedaction(t *testing.T) {
	var requests []string
	var mu sync.Mutex
	var sequence atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.URL.Path)
		mu.Unlock()
		n := sequence.Load()
		switch {
		case r.URL.Path == "/challenge":
			n = sequence.Add(1)
			writeJSON(w, map[string]any{"challenge": fmt.Sprintf("fake-before-%d", n)})
		case strings.HasPrefix(r.URL.Path, "/exchange/"):
			challenge := fmt.Sprintf("fake-before-%d", n)
			assert.Equal(t, "/exchange/"+challenge, r.URL.Path)
			assert.Equal(t, challenge, r.URL.Query().Get("challenge"))
			assert.Equal(t, challenge, r.Header.Get("X-Challenge"))
			var body map[string]any
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.Equal(t, challenge, body["challenge"])
			writeJSON(w, map[string]any{"previous": challenge, "next": fmt.Sprintf("fake-exchanged-%d", n)})
		case r.URL.Path == "/login":
			var body map[string]any
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.Equal(t, fmt.Sprintf("fake-exchanged-%d", n), body["challenge"])
			writeJSON(w, map[string]any{"code": 0, "token": fmt.Sprintf("fake-session-%d", n), "challenge": body["challenge"]})
		default:
			if r.Header.Get("X-Session") == "fake-session-1" {
				w.WriteHeader(http.StatusUnauthorized)
				writeJSON(w, map[string]any{"code": 401})
				return
			}
			writeJSON(w, map[string]any{"echo": "fake-before-2 fake-exchanged-2 fake-session-2"})
		}
	}))
	defer server.Close()
	a := beforeAuth()
	a.Session.Login.Extract["previous"] = "'fake-overwritten-previous'"
	p := testPackage(a)
	p.Connector.HTTP.RateLimit = pkgspec.RateLimit{RPS: 1000, Burst: 100}
	e := engine()
	defer e.Close()
	for i := 0; i < 2; i++ {
		result, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
		require.NoError(t, err)
		require.Equal(t, map[string]any{"echo": "*** *** ***"}, result.Data)
	}
	require.Equal(t, []string{"/challenge", "/exchange/fake-before-1", "/login", "/data", "/challenge", "/exchange/fake-before-2", "/login", "/data", "/data"}, requests)
}

func TestSessionBeforeFailureDiscardsPartialStateAndRedactsErrors(t *testing.T) {
	var before, login atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/challenge" {
			before.Add(1)
			writeJSON(w, map[string]any{"challenge": "fake-sensitive-challenge"})
			return
		}
		login.Add(1)
		writeJSON(w, map[string]any{"code": 0, "token": "fake-sensitive-token"})
	}))
	defer server.Close()
	a := sessionAuth()
	a.Session.Before = beforeAuth().Session.Before[:1]
	a.Session.Login.Success = "{}[auth.challenge] == true"
	p := testPackage(a)
	e := engine()
	defer e.Close()
	for i := 0; i < 2; i++ {
		_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
		require.ErrorContains(t, err, "SF_EXPR_EVAL")
		require.NotContains(t, err.Error(), "fake-sensitive-challenge")
	}
	require.EqualValues(t, 2, before.Load())
	require.EqualValues(t, 2, login.Load())
}

func TestSessionBeforeSingleflightSharesChainAndRedaction(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprint(fail), func(t *testing.T) {
			var calls atomic.Int32
			joined, release := make(chan struct{}, 12), make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/challenge" {
					calls.Add(1)
					<-release
					writeJSON(w, map[string]any{"challenge": "fake-shared-challenge"})
					return
				}
				writeJSON(w, map[string]any{"code": 0, "token": "fake-shared-token", "echo": "fake-shared-challenge"})
			}))
			defer server.Close()
			unblock := sync.OnceFunc(func() { close(release) })
			defer unblock()
			a := sessionAuth()
			a.Session.Before = beforeAuth().Session.Before[:1]
			if fail {
				a.Session.Login.Success = "{}[auth.challenge] == true"
			}
			p := testPackage(a)
			// A literal base URL needs no context-aware expression before
			// getSession. Each caller's first Done observation follows DoChan,
			// so even a failed login stays blocked until every waiter joined.
			p.Connector.HTTP.BaseURL = server.URL
			p.Connector.HTTP.RateLimit = pkgspec.RateLimit{RPS: 1000, Burst: 100}
			e := engine()
			defer e.Close()
			var wg sync.WaitGroup
			for i := 0; i < 12; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					ctx := &sessionWaitContext{Context: context.Background(), joined: joined}
					result, err := e.Invoke(ctx, testDevice(p, server.URL), "test.read", nil)
					if fail {
						assert.ErrorContains(t, err, "SF_EXPR_EVAL")
						assert.NotContains(t, fmt.Sprint(err), "fake-shared-challenge")
						return
					}
					assert.NoError(t, err)
					assert.NotContains(t, fmt.Sprint(result.Data), "fake-shared-challenge")
				}()
			}
			for range 12 {
				awaitTestSignal(t, joined)
			}
			unblock()
			wg.Wait()
			require.EqualValues(t, 1, calls.Load())
		})
	}
}

// Done observes entry into the singleflight wait without imposing a scheduler
// window. It preserves the parent's cancellation semantics.
type sessionWaitContext struct {
	context.Context
	joined chan<- struct{}
	once   sync.Once
}

func (c *sessionWaitContext) Done() <-chan struct{} {
	c.once.Do(func() { c.joined <- struct{}{} })
	return c.Context.Done()
}

func awaitTestSignal(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for test synchronization")
	}
}

func TestSessionBeforeRejectsEgressAndExcessiveSteps(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		writeJSON(w, map[string]any{"code": 0, "token": "fake-token"})
	}))
	defer server.Close()
	for _, path := range []string{"https://example.invalid/stolen", "//example.invalid/stolen", "/ok?leak=1", "/ok#fragment"} {
		t.Run(path, func(t *testing.T) {
			a := sessionAuth()
			a.Session.Before = []pkgspec.LoginRequest{{Request: pkgspec.Request{Method: "GET", Path: path}}}
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(testPackage(a), server.URL), "test.read", nil)
			require.ErrorContains(t, err, "SF_EGRESS_DENIED")
		})
	}
	a := sessionAuth()
	a.Session.Before = make([]pkgspec.LoginRequest, 9)
	for i := range a.Session.Before {
		a.Session.Before[i].Request = pkgspec.Request{Method: "GET", Path: "/before"}
	}
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(testPackage(a), server.URL), "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_AUTH")
	require.Zero(t, calls.Load())
}

func TestSessionBeforeCancelledWaiterDoesNotInterruptSharedLogin(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var challenges atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/challenge" {
			if challenges.Add(1) == 1 {
				close(started)
				<-release
			}
			writeJSON(w, map[string]any{"challenge": "fake-cancellation-challenge"})
			return
		}
		writeJSON(w, map[string]any{"code": 0, "token": "fake-cancellation-token", "echo": "fake-cancellation-challenge"})
	}))
	defer server.Close()
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	a := sessionAuth()
	a.Session.Before = beforeAuth().Session.Before[:1]
	p := testPackage(a)
	p.Connector.HTTP.BaseURL = server.URL
	e := engine()
	defer e.Close()
	d := testDevice(p, server.URL)
	leader := make(chan error, 1)
	go func() {
		_, err := e.Invoke(context.Background(), d, "test.read", nil)
		leader <- err
	}()
	awaitTestSignal(t, started)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	joined, waiter := make(chan struct{}, 1), make(chan error, 1)
	go func() {
		_, err := e.Invoke(&sessionWaitContext{Context: ctx, joined: joined}, d, "test.read", nil)
		waiter <- err
	}()
	awaitTestSignal(t, joined)
	cancel()
	err := <-waiter
	unblock()
	require.ErrorContains(t, err, "SF_UPSTREAM_TIMEOUT")
	require.NoError(t, <-leader)
	result, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.NotContains(t, fmt.Sprint(result.Data), "fake-cancellation-challenge")
	require.EqualValues(t, 1, challenges.Load())
}

func TestSessionBeforeRejectedOrTimedOutStepDoesNotReachLogin(t *testing.T) {
	for _, timeout := range []bool{false, true} {
		t.Run(fmt.Sprint(timeout), func(t *testing.T) {
			var before, logins atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/challenge" {
					logins.Add(1)
					return
				}
				before.Add(1)
				if timeout {
					<-r.Context().Done()
					return
				}
				w.WriteHeader(http.StatusForbidden)
				writeJSON(w, map[string]any{"challenge": "fake-rejected-challenge"})
			}))
			defer server.Close()
			a := sessionAuth()
			a.Session.Before = beforeAuth().Session.Before[:1]
			p := testPackage(a)
			if timeout {
				p.Connector.HTTP.Timeout = "200ms"
			}
			e := engine()
			defer e.Close()
			for i := 0; i < 2; i++ {
				_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
				code := "SF_UPSTREAM_FORBIDDEN"
				if timeout {
					code = "SF_UPSTREAM_TIMEOUT"
				}
				require.ErrorContains(t, err, code)
			}
			require.EqualValues(t, 2, before.Load())
			require.Zero(t, logins.Load())
		})
	}
}

func TestLoginResponseExpressionErrorsNeverExposeUnextractedValues(t *testing.T) {
	for _, before := range []bool{false, true} {
		for _, field := range []string{"success", "extract"} {
			t.Run(fmt.Sprintf("before=%v/%s", before, field), func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					writeJSON(w, map[string]any{"challenge": "fake-unextracted-sensitive-value"})
				}))
				defer server.Close()
				a := sessionAuth()
				step := pkgspec.Login{Request: pkgspec.Request{Method: "POST", Path: "/login"}, Success: "resp.status == 200", Extract: map[string]string{}}
				if field == "success" {
					step.Success = "{}[resp.body.challenge] == true"
				} else {
					step.Extract["token"] = "{}[resp.body.challenge]"
				}
				if before {
					a.Session.Before = []pkgspec.Login{step}
				} else {
					a.Session.Login = step
				}
				e := engine()
				defer e.Close()
				_, err := e.Invoke(context.Background(), testDevice(testPackage(a), server.URL), "test.read", nil)
				require.ErrorContains(t, err, "SF_EXPR_EVAL")
				require.NotContains(t, err.Error(), "fake-unextracted-sensitive-value")
			})
		}
	}
}

func TestLoginResponseExpressionLimitKeepsErrorCode(t *testing.T) {
	for _, field := range []string{"success", "extract"} {
		t.Run(field, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				values := make([]any, 100)
				for i := range values {
					values[i] = "fake-limit-sensitive-value"
				}
				writeJSON(w, map[string]any{"values": values})
			}))
			defer server.Close()
			a := sessionAuth()
			a.Session.Login.Success = "resp.status == 200"
			source := "resp.body.values.all(v, v != '')"
			if field == "success" {
				a.Session.Login.Success = source
			} else {
				a.Session.Login.Extract = map[string]string{"token": source}
			}
			e := New(Options{Expressions: expr.New(expr.Options{CostLimit: 20})})
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(testPackage(a), server.URL), "test.read", nil)
			require.ErrorContains(t, err, "SF_EXPR_LIMIT")
			require.NotContains(t, err.Error(), "fake-limit-sensitive-value")
		})
	}
}
