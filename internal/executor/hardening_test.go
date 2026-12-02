package executor_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestSingleflightLoginSurvivesFirstWaiterCancellation(t *testing.T) {
	loginStarted := make(chan struct{})
	releaseLogin := make(chan struct{})
	var logins atomic.Int32
	var seenHeader atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login":
			if logins.Add(1) == 1 {
				close(loginStarted)
				<-releaseLogin
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "fake-session-token"})
		case "/items":
			seenHeader.Store(r.Header.Get("X-Session"))
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{"ok"}})
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()

	pkg := &pkgspec.Package{
		Connector: pkgspec.Connector{
			HTTP: pkgspec.HTTP{BaseURL: "${config.base_url}", Timeout: "5s"},
			Auth: pkgspec.Auth{
				Type: "session",
				Session: pkgspec.SessionAuth{
					Login: pkgspec.LoginRequest{Request: pkgspec.Request{Method: "POST", Path: "/login"}, Extract: map[string]string{"token": "resp.body.token"}},
					Apply: pkgspec.Apply{Headers: map[string]any{"X-Session": "${auth.token}"}},
					TTL:   "5m",
				},
			},
		},
		Operations: []pkgspec.Operation{{
			ID:       "items.list",
			Kind:     "readonly",
			Request:  pkgspec.Request{Method: "GET", Path: "/items"},
			Response: pkgspec.Response{Items: "resp.body.items"},
		}},
	}
	exec := executor.New(executor.Options{})
	defer exec.Close()
	dev := executor.Device{ID: "dev-1", Config: map[string]any{"base_url": server.URL}, PackageRef: pkg}

	ctx1, cancel1 := context.WithCancel(context.Background())
	caller1Done := make(chan error, 1)
	go func() {
		_, err := exec.Invoke(ctx1, dev, "items.list", nil)
		caller1Done <- err
	}()
	<-loginStarted

	var wg sync.WaitGroup
	var err2 error
	var res2 executor.Result
	caller2Started := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		close(caller2Started)
		res2, err2 = exec.Invoke(context.Background(), dev, "items.list", nil)
	}()
	<-caller2Started
	cancel1()
	err1 := <-caller1Done
	close(releaseLogin)
	wg.Wait()

	require.Error(t, err1)
	require.NoError(t, err2)
	require.Equal(t, []any{"ok"}, res2.Items)
	require.Equal(t, "fake-session-token", seenHeader.Load())
	require.EqualValues(t, 1, logins.Load())
}

func TestMultiStepSessionLoginGetsPerAttemptBudget(t *testing.T) {
	var seenSession atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/csrf":
			time.Sleep(80 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]any{"csrf": "nonce-1"})
		case "/login":
			time.Sleep(80 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "tok-" + r.Header.Get("X-CSRF")})
		case "/items":
			seenSession.Store(r.Header.Get("X-Session"))
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{"ok"}})
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()

	// Each login step takes 80ms (< 150ms per-attempt timeout), while combined
	// 160ms exceeds a single attempt timeout and must still succeed.
	pkg := &pkgspec.Package{
		Connector: pkgspec.Connector{
			HTTP: pkgspec.HTTP{BaseURL: "${config.base_url}", Timeout: "150ms"},
			Auth: pkgspec.Auth{
				Type: "session",
				Session: pkgspec.SessionAuth{
					Before: []pkgspec.LoginRequest{{
						Request: pkgspec.Request{Method: "GET", Path: "/csrf"},
						Extract: map[string]string{"csrf": "resp.body.csrf"},
					}},
					Login: pkgspec.LoginRequest{
						Request: pkgspec.Request{Method: "POST", Path: "/login", Headers: map[string]any{"X-CSRF": "${auth.csrf}"}},
						Extract: map[string]string{"token": "resp.body.token"},
					},
					Apply: pkgspec.Apply{Headers: map[string]any{"X-Session": "${auth.token}"}},
					TTL:   "5m",
				},
			},
		},
		Operations: []pkgspec.Operation{{
			ID:       "items.list",
			Kind:     "readonly",
			Request:  pkgspec.Request{Method: "GET", Path: "/items"},
			Response: pkgspec.Response{Items: "resp.body.items"},
		}},
	}
	exec := executor.New(executor.Options{})
	defer exec.Close()
	dev := executor.Device{ID: "dev-multi-step", Config: map[string]any{"base_url": server.URL}, PackageRef: pkg}

	res, err := exec.Invoke(context.Background(), dev, "items.list", nil)
	require.NoError(t, err)
	require.Equal(t, []any{"ok"}, res.Items)
	require.Equal(t, "tok-nonce-1", seenSession.Load())
}

func TestCursorPaginationAdvancesWithHasMore(t *testing.T) {
	var mu sync.Mutex
	cursorsSeen := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cursor := r.URL.Query().Get("cursor")
		mu.Lock()
		cursorsSeen = append(cursorsSeen, cursor)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch cursor {
		case "":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{"a", "b"}, "has_more": true, "next": "c2"})
		case "c2":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{"c"}, "has_more": false, "next": ""})
		default:
			w.WriteHeader(500)
		}
	}))
	defer server.Close()

	pkg := &pkgspec.Package{
		Connector: pkgspec.Connector{
			HTTP: pkgspec.HTTP{BaseURL: "${config.base_url}", Timeout: "5s"},
			Auth: pkgspec.Auth{Type: "none"},
		},
		Operations: []pkgspec.Operation{{
			ID:      "cursor.list",
			Kind:    "readonly",
			Request: pkgspec.Request{Method: "GET", Path: "/list"},
			Pagination: &pkgspec.Pagination{
				Type:        "cursor",
				CursorParam: "cursor",
				LimitParam:  "limit",
				PageSize:    2,
				MaxPages:    5,
				HasMore:     "resp.body.has_more == true",
				NextCursor:  "resp.body.next",
			},
			Response: pkgspec.Response{Items: "resp.body.items"},
		}},
	}
	exec := executor.New(executor.Options{})
	defer exec.Close()
	dev := executor.Device{ID: "dev-cursor", Config: map[string]any{"base_url": server.URL}, PackageRef: pkg}

	res, err := exec.Invoke(context.Background(), dev, "cursor.list", nil)
	require.NoError(t, err)
	require.Equal(t, []any{"a", "b", "c"}, res.Items)
	require.Equal(t, 2, res.Pages)
	require.Equal(t, []string{"", "c2"}, cursorsSeen)
}
