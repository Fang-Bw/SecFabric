package runner_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestReadonlyStepsSkipMappingSchemaAndMutationBoundary(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":"1.2.3","value":"fake-long-credential"}`))
	}))
	defer server.Close()
	p := &pkgspec.Package{Connector: pkgspec.Connector{HTTP: pkgspec.HTTP{BaseURL: server.URL}, Auth: pkgspec.Auth{Type: "none"}}, Operations: []pkgspec.Operation{{ID: "read", Kind: "readonly", Request: pkgspec.Request{Method: "GET", Path: "/"}}, {ID: "write", Kind: "mutation"}}, Bindings: []pkgspec.Binding{{Capability: "device.health", Steps: []pkgspec.Step{{ID: "first", Operation: "read"}, {ID: "skip", Operation: "read", SkipIf: "steps.first.data.version == '1.2.3'"}}, Output: map[string]any{"status": "ok", "version": "${steps.first.data.version}", "raw": "${steps.first.data}"}}}}
	exec := executor.New(executor.Options{})
	defer exec.Close()
	run := runner.New(exec)
	d := executor.Device{ID: "test", PackageRef: p, Secret: map[string]any{"password": "fake-long-credential"}}
	result, err := run.Execute(context.Background(), d, "device.health", nil, 5)
	require.NoError(t, err)
	require.EqualValues(t, 1, calls.Load())
	require.True(t, result.Redacted)
	require.Equal(t, "1.2.3", result.Data.(map[string]any)["version"])
	require.Equal(t, "***", result.Data.(map[string]any)["raw"].(map[string]any)["value"])
	p.Bindings[0].Output = map[string]any{"status": 123}
	_, err = run.Execute(context.Background(), d, "device.health", nil, 5)
	require.Error(t, err)
	require.Contains(t, err.Error(), "SF_OUTPUT_SCHEMA")
	p.Bindings[0].Steps[0].Operation = "write"
	before := calls.Load()
	_, err = run.Execute(context.Background(), d, "device.health", nil, 5)
	require.Error(t, err)
	require.Contains(t, err.Error(), "SF_MUTATION_REQUIRES_CHANGE")
	require.Equal(t, before, calls.Load())
	_, err = run.Execute(context.Background(), d, "network.block_ip", map[string]any{"ip": "192.0.2.1"}, 5)
	require.Error(t, err)
	require.Contains(t, err.Error(), "SF_MUTATION_REQUIRES_CHANGE")
}

func TestCustomCapabilityMutationGuardsRunBeforeHTTP(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(http.StatusOK) }))
	defer server.Close()
	p := &pkgspec.Package{
		Connector:   pkgspec.Connector{HTTP: pkgspec.HTTP{BaseURL: server.URL}, Auth: pkgspec.Auth{Type: "none"}},
		Definitions: []capability.Definition{{ID: "x-test.write", Kind: "mutation", Risk: "L2", Input: map[string]any{"type": "object"}, Output: map[string]any{"type": "object"}}, {ID: "x-test.read", Kind: "readonly", Risk: "L0", Input: map[string]any{"type": "object"}, Output: map[string]any{"type": "object"}}},
		Operations:  []pkgspec.Operation{{ID: "write", Kind: "mutation", Input: map[string]any{"type": "object"}, Request: pkgspec.Request{Method: "POST", Path: "/write"}}},
		Bindings:    []pkgspec.Binding{{Capability: "x-test.write", Steps: []pkgspec.Step{{ID: "write", Operation: "write"}}}, {Capability: "x-test.read", Steps: []pkgspec.Step{{ID: "write", Operation: "write"}}}},
	}
	exec := executor.New(executor.Options{})
	defer exec.Close()
	for _, id := range []string{"x-test.write", "x-test.read"} {
		_, err := runner.New(exec).Execute(context.Background(), executor.Device{ID: "custom", PackageRef: p}, id, nil, 1)
		require.Error(t, err)
		require.Contains(t, err.Error(), "SF_MUTATION_REQUIRES_CHANGE")
	}
	require.Zero(t, calls.Load())
}
