package executor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestInvocationDoesNotShareTightExpressionBudget(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, map[string]any{"ok": true}) }))
	defer s.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Operations[0].Request.Headers = map[string]any{"X-Trace": "${uuid()}"}
	p.Operations[0].Response.Data = "{'nonce': uuid(), 'ok': resp.body.ok}"
	e := New(Options{Expressions: expr.New(expr.Options{UUID: func() string { time.Sleep(60 * time.Millisecond); return "fake-nonce" }})})
	defer e.Close()
	result, err := e.Invoke(context.Background(), testDevice(p, s.URL), "test.read", nil)
	require.NoError(t, err)
	require.Equal(t, true, result.Data.(map[string]any)["ok"])
}

func TestExpressionContextDeadlineIsUpstreamTimeout(t *testing.T) {
	e := New(Options{})
	defer e.Close()
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, err := e.Invoke(ctx, testDevice(testPackage(pkgspec.Auth{Type: "none"}), "http://127.0.0.1:1"), "test.read", nil)
	var safe *Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_UPSTREAM_TIMEOUT", safe.Code)
}
