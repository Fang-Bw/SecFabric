package runner_test

import (
	"context"
	"encoding/json"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func mutationPackage(url string) *pkgspec.Package {
	return &pkgspec.Package{Connector: pkgspec.Connector{HTTP: pkgspec.HTTP{BaseURL: url, Timeout: "5s"}, Auth: pkgspec.Auth{Type: "none"}}, Operations: []pkgspec.Operation{
		{ID: "write", Kind: "mutation", Request: pkgspec.Request{Method: "POST", Path: "/write"}},
		{ID: "read", Kind: "readonly", Request: pkgspec.Request{Method: "GET", Path: "/read"}},
		{ID: "undo", Kind: "mutation", Request: pkgspec.Request{Method: "DELETE", Path: "/write"}},
	}, Bindings: []pkgspec.Binding{{Capability: "network.block_ip", Risk: "L1", Steps: []pkgspec.Step{{ID: "apply", Operation: "write"}}, Verify: &pkgspec.Verify{Operation: "read", Assert: "result.data.exists"}, Rollback: []pkgspec.Step{{ID: "undo", Operation: "undo"}}, Output: map[string]any{"applied": true}}}}
}
func TestMutationTimeoutVerificationUnknownAndAlert(t *testing.T) {
	for _, confirm := range []bool{true, false} {
		t.Run(map[bool]string{true: "confirmed", false: "unknown"}[confirm], func(t *testing.T) {
			var writes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				w.Header().Set("Content-Type", "application/json")
				if r.Method == "POST" {
					writes.Add(1)
					<-r.Context().Done()
					return
				}
				if !confirm {
					<-r.Context().Done()
					return
				}
				_, _ = w.Write([]byte(`{"exists":true}`))
			}))
			defer server.Close()
			exec := executor.New(executor.Options{})
			defer exec.Close()
			p := mutationPackage(server.URL)
			p.Connector.HTTP.Timeout = "200ms"
			st, e := runner.New(exec).Apply(context.Background(), executor.Device{ID: "timeout", PackageRef: p}, "network.block_ip", map[string]any{"ip": "192.0.2.8", "reason": "test"}, nil)
			require.EqualValues(t, 1, writes.Load())
			if confirm {
				require.NoError(t, e)
				require.Equal(t, "succeeded", st.Status)
				require.False(t, st.Drift)
			} else {
				require.Error(t, e)
				require.Equal(t, "unknown", st.Status)
				require.True(t, st.Drift)
			}
		})
	}
}
func TestMutationPersistsOnlyRedactedStepResultsAndInverseOrder(t *testing.T) {
	calls := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"exists":true,"credential":"fake-sensitive-value"}`))
	}))
	defer server.Close()
	exec := executor.New(executor.Options{})
	defer exec.Close()
	p := mutationPackage(server.URL)
	p.Connector.HTTP.Timeout = "2s"
	p.Bindings[0].Rollback = []pkgspec.Step{{ID: "undo", Operation: "undo", Input: map[string]any{}}, {ID: "fresh", Operation: "read"}}
	run := runner.New(exec)
	d := executor.Device{ID: "redacted", PackageRef: p, Secret: map[string]any{"password": "fake-sensitive-value"}}
	persisted := []byte{}
	save := func(st runner.MutationState) error {
		var e error
		persisted, e = json.Marshal(st)
		require.NotContains(t, string(persisted), "fake-sensitive-value")
		return e
	}
	st, e := run.Apply(context.Background(), d, "network.block_ip", map[string]any{"ip": "192.0.2.8", "reason": "test"}, save)
	require.NoError(t, e)
	require.Contains(t, string(persisted), "***")
	var restored runner.MutationState
	require.NoError(t, json.Unmarshal(persisted, &restored))
	_, e = run.Rollback(context.Background(), d, "network.block_ip", restored, save)
	require.NoError(t, e)
	require.Equal(t, []string{"POST", "GET", "GET", "DELETE"}, calls)
	require.True(t, st.Applied)
}

func TestReadonlyFailureBeforeWriteDoesNotRollbackOrDrift(t *testing.T) {
	var writes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			writes.Add(1)
		}
		w.WriteHeader(503)
	}))
	defer server.Close()
	p := mutationPackage(server.URL)
	p.Bindings[0].Steps = append([]pkgspec.Step{{ID: "current", Operation: "read"}}, p.Bindings[0].Steps...)
	ex := executor.New(executor.Options{})
	defer ex.Close()
	st, err := runner.New(ex).Apply(context.Background(), executor.Device{ID: "read-failure", PackageRef: p}, "network.block_ip", map[string]any{"ip": "192.0.2.8", "reason": "test"}, nil)
	require.Error(t, err)
	require.Zero(t, writes.Load())
	require.False(t, st.Drift)
	require.Equal(t, "failed", st.Status)
}

func TestVerifyDoesNotOverwriteApplyStepNamespace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			_, _ = w.Write([]byte(`{"marker":"applied"}`))
			return
		}
		_, _ = w.Write([]byte(`{"exists":true}`))
	}))
	defer server.Close()
	p := mutationPackage(server.URL)
	p.Bindings[0].Steps[0].ID = "verify"
	ex := executor.New(executor.Options{})
	defer ex.Close()
	st, err := runner.New(ex).Apply(context.Background(), executor.Device{ID: "namespace", PackageRef: p}, "network.block_ip", map[string]any{"ip": "192.0.2.8", "reason": "test"}, nil)
	require.NoError(t, err)
	raw, err := json.Marshal(st.ApplySteps["verify"])
	require.NoError(t, err)
	require.Contains(t, string(raw), "applied")
}

func TestPrecheckAndAlertPolicy(t *testing.T) {
	var writes, undos atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			writes.Add(1)
		}
		if r.Method == "DELETE" {
			undos.Add(1)
		}
		_, _ = w.Write([]byte(`{"exists":false}`))
	}))
	defer server.Close()
	p := mutationPackage(server.URL)
	p.Bindings[0].Precheck = []pkgspec.Precheck{{Expr: "false", Message: "fake-sensitive-value unavailable"}}
	ex := executor.New(executor.Options{})
	defer ex.Close()
	run := runner.New(ex)
	d := executor.Device{ID: "precheck", PackageRef: p, Secret: map[string]any{"password": "fake-sensitive-value"}}
	st, err := run.Apply(context.Background(), d, "network.block_ip", map[string]any{"ip": "192.0.2.8", "reason": "test"}, nil)
	require.Error(t, err)
	require.Zero(t, writes.Load())
	require.Equal(t, "precheck_failed", st.Status)
	require.NotContains(t, err.Error(), "fake-sensitive-value")
	p.Bindings[0].Precheck = nil
	p.Bindings[0].OnVerifyFail = "alert"
	st, err = run.Apply(context.Background(), d, "network.block_ip", map[string]any{"ip": "192.0.2.8", "reason": "test"}, nil)
	require.Error(t, err)
	require.EqualValues(t, 1, writes.Load())
	require.Zero(t, undos.Load())
	require.True(t, st.Drift)
	require.Equal(t, "SF_VERIFY_FAILED", st.ErrorCode)
	require.Equal(t, "verify", st.Steps[len(st.Steps)-1].Phase)
	require.Equal(t, "failed", st.Steps[len(st.Steps)-1].Status)
	require.Equal(t, "SF_VERIFY_FAILED", st.Steps[len(st.Steps)-1].ErrorCode)
}

func TestRollbackRestoresCompletedCompensationContext(t *testing.T) {
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "GET" {
			reads.Add(1)
		}
		_, _ = w.Write([]byte(`{"exists":true}`))
	}))
	defer server.Close()
	p := mutationPackage(server.URL)
	p.Bindings[0].Rollback = []pkgspec.Step{{ID: "undo", Operation: "undo"}, {ID: "saved", Operation: "read", SkipIf: "has(steps.saved)"}}
	ex := executor.New(executor.Options{})
	defer ex.Close()
	restored := runner.MutationState{Cap: map[string]any{"ip": "192.0.2.8", "reason": "test"}, ApplySteps: map[string]any{}, RollbackResults: map[string]any{"saved": map[string]any{"data": map[string]any{"exists": true}}}}
	state, err := runner.New(ex).Rollback(context.Background(), executor.Device{ID: "restored", PackageRef: p}, "network.block_ip", restored, nil)
	require.NoError(t, err)
	require.Zero(t, reads.Load())
	require.Equal(t, "rolled_back", state.Status)
}
