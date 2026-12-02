package runner_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestR26RejectedOrUnsentMutationDoesNotCompensate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		input  map[string]any
		code   string
	}{
		{"upstream rejection", 400, nil, "SF_UPSTREAM_HTTP"},
		{"permission rejection", 403, nil, "SF_UPSTREAM_FORBIDDEN"},
		{"missing endpoint", 404, nil, "SF_UPSTREAM_NOT_FOUND"},
		{"request not rendered", 200, map[string]any{"target": "${steps.missing.data.id}"}, "SF_EXPR_EVAL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var writes, undos atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost {
					writes.Add(1)
				}
				if r.Method == http.MethodDelete {
					undos.Add(1)
				}
				w.WriteHeader(tc.status)
			}))
			defer server.Close()
			p := mutationPackage(server.URL)
			p.Bindings[0].Steps[0].Input = tc.input
			p.Bindings[0].Rollback[0].Input = map[string]any{"id": "${steps.apply.data.id}"}
			e := executor.New(executor.Options{})
			defer e.Close()
			state, err := runner.New(e).Apply(context.Background(), executor.Device{ID: t.Name(), PackageRef: p}, "network.block_ip", map[string]any{"ip": "192.0.2.8", "reason": "regression test"}, nil)
			require.Error(t, err)
			require.Equal(t, tc.code, state.ErrorCode)
			require.Equal(t, "failed", state.Status)
			require.False(t, state.Applied)
			require.False(t, state.Drift)
			require.Empty(t, state.RollbackSteps)
			require.Zero(t, undos.Load())
			if tc.input != nil {
				require.Zero(t, writes.Load())
			} else {
				require.EqualValues(t, 1, writes.Load())
			}
		})
	}
}

func TestR26RejectedSecondWriteStillCompensatesFirst(t *testing.T) {
	var writes, undos atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && writes.Add(1) == 2 {
			w.WriteHeader(400)
			return
		}
		if r.Method == http.MethodDelete {
			undos.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"exists":true}`))
	}))
	defer server.Close()
	p := mutationPackage(server.URL)
	p.Bindings[0].Steps = append(p.Bindings[0].Steps, pkgspec.Step{ID: "second", Operation: "write"})
	e := executor.New(executor.Options{})
	defer e.Close()
	state, err := runner.New(e).Apply(context.Background(), executor.Device{ID: t.Name(), PackageRef: p}, "network.block_ip", map[string]any{"ip": "192.0.2.8", "reason": "regression test"}, nil)
	require.Error(t, err)
	require.Equal(t, "failed", state.Status)
	require.False(t, state.Drift)
	require.EqualValues(t, 1, undos.Load())
	require.Len(t, state.RollbackSteps, 1)
}

func TestR26AcknowledgedWriteWithInvalidResponseRemainsConservative(t *testing.T) {
	for _, status := range []int{200, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{invalid`))
			}))
			defer server.Close()
			p := mutationPackage(server.URL)
			p.Bindings[0].Rollback = nil
			e := executor.New(executor.Options{})
			defer e.Close()
			state, err := runner.New(e).Apply(context.Background(), executor.Device{ID: t.Name(), PackageRef: p}, "network.block_ip", map[string]any{"ip": "192.0.2.8", "reason": "regression test"}, nil)
			require.Error(t, err)
			require.True(t, state.Drift)
		})
	}
}

func TestR26RedirectAfterWriteRemainsUncertain(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			http.Redirect(w, r, "/missing-after-write", http.StatusSeeOther)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	p := mutationPackage(server.URL)
	p.Bindings[0].Rollback = nil
	e := executor.New(executor.Options{})
	defer e.Close()
	state, err := runner.New(e).Apply(context.Background(), executor.Device{ID: t.Name(), PackageRef: p}, "network.block_ip", map[string]any{"ip": "192.0.2.8", "reason": "regression test"}, nil)
	require.Error(t, err)
	require.True(t, state.Drift, "a redirect target 404 does not prove the original write was rejected")
}
