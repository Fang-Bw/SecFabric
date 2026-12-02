package executor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func composedPackage(t *testing.T) *pkgspec.Package {
	t.Helper()
	p := testPackage(pkgspec.Auth{Type: "basic", Basic: pkgspec.BasicAuth{Username: "${config.username}", Password: "${secret.password}"}})
	p.Operations[0].Response.Items = "resp.body.items"
	var joined pkgspec.Operation
	require.NoError(t, json.Unmarshal([]byte(`{"id":"joined.read","kind":"readonly","input":{"type":"object"},"compose":{"steps":[{"id":"source","operation":"test.read","input":{}}],"items":"steps.source.items"}}`), &joined))
	p.Operations = append(p.Operations, joined)
	return p
}

func TestR20ComposedReadUsesExecutorAndFinalLimit(t *testing.T) {
	p := composedPackage(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, ok := r.BasicAuth()
		require.True(t, ok)
		require.Equal(t, "fake-user", user)
		require.Equal(t, "fake-password", password)
		require.Equal(t, "/data", r.URL.Path)
		writeJSON(w, map[string]any{"items": []any{"first", "second", "fake-password"}})
	}))
	defer server.Close()
	e := engine()
	defer e.Close()
	result, err := e.Invoke(context.Background(), testDevice(p, server.URL), "joined.read", nil, WithLimit(1))
	require.NoError(t, err)
	require.Equal(t, []any{"first"}, result.Items)
	require.EqualValues(t, 3, result.Total)
	require.True(t, result.Truncated)
	require.True(t, result.Redacted)
	require.Equal(t, map[string]any{"items": []any{"first"}}, result.Data)
}

func TestR20ComposedReadRejectsNestedAndMutationAtRuntime(t *testing.T) {
	for _, child := range []string{"joined.read", "test.read"} {
		p := composedPackage(t)
		if child == "test.read" {
			p.Operations[0].Kind = "mutation"
		}
		raw := `{"id":"joined.read","kind":"readonly","input":{"type":"object"},"compose":{"steps":[{"id":"source","operation":"` + child + `"}],"items":"steps.source.items"}}`
		require.NoError(t, json.Unmarshal([]byte(raw), &p.Operations[1]))
		e := engine()
		_, err := e.Invoke(context.Background(), testDevice(p, "http://mock.invalid"), "joined.read", nil)
		e.Close()
		require.ErrorContains(t, err, "SF_INPUT_INVALID")
	}
}

func TestR20ComposedReadPropagatesErrorsAndRejectsPartialJoin(t *testing.T) {
	for _, code := range []int{401, 403, 404, 200} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			p := composedPackage(t)
			if code == 200 {
				p.Operations[0].Pagination = &pkgspec.Pagination{Type: "offset", PageSize: 1, MaxPages: 1}
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(code)
				writeJSON(w, map[string]any{"items": []any{"first"}, "total": 2})
			}))
			defer server.Close()
			p.Operations[0].Response.Total = "resp.body.total"
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "joined.read", nil)
			expected := "SF_UPSTREAM_FORBIDDEN"
			if code == 404 {
				expected = "SF_UPSTREAM_NOT_FOUND"
			}
			if code == 200 {
				expected = "SF_UPSTREAM_PROTOCOL"
			}
			require.ErrorContains(t, err, expected)
		})
	}
}

func TestR20CompositionRejectsRuntimeRiskAndBoundaries(t *testing.T) {
	for _, modify := range []func(*pkgspec.Package){
		func(p *pkgspec.Package) { p.Operations[0].Risk = "L2" },
		func(p *pkgspec.Package) {
			p.Interfaces = []pkgspec.InterfaceClassification{{Operation: "test.read", Class: "hidden"}}
		},
		func(p *pkgspec.Package) { p.Operations[1].Compose.Steps = nil },
		func(p *pkgspec.Package) { p.Operations[1].Compose.Steps = make([]pkgspec.Step, 17) },
	} {
		p := composedPackage(t)
		modify(p)
		e := engine()
		_, err := e.Invoke(context.Background(), testDevice(p, "http://127.0.0.1:0"), "joined.read", nil)
		e.Close()
		require.ErrorContains(t, err, "SF_INPUT_INVALID")
	}
}

func TestR20CompositionCancellationAndSecretIsolation(t *testing.T) {
	p := composedPackage(t)
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		writeJSON(w, map[string]any{"items": []any{"fake-password"}})
	}))
	defer server.Close()
	e := engine()
	defer e.Close()
	d := testDevice(p, server.URL)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := e.Invoke(ctx, d, "joined.read", nil)
	require.Error(t, err)
	require.Zero(t, calls)
	result, err := e.Invoke(context.Background(), d, "joined.read", nil)
	require.NoError(t, err)
	require.True(t, result.Redacted)
	require.NotContains(t, result.Data, "fake-password")
	require.Equal(t, []any{"***"}, result.Items)
	p.Operations[1].Compose.Items = "[secret.password]"
	_, err = e.Invoke(context.Background(), d, "joined.read", nil)
	require.ErrorContains(t, err, "SF_EXPR_EVAL")
	require.NotContains(t, err.Error(), "fake-password")
}

func TestR20CompositionRejectsScalarStepInputBeforeHTTP(t *testing.T) {
	p := composedPackage(t)
	p.Operations[1].Compose.Steps[0].Input = map[string]any{"$expr": "42"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid composition input reached the child HTTP operation")
		writeJSON(w, map[string]any{"items": []any{}})
	}))
	defer server.Close()
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "joined.read", nil)
	require.ErrorContains(t, err, "SF_INPUT_INVALID")
}
