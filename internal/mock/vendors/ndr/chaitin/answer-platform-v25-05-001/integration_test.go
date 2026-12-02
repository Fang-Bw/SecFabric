package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func fixture(t *testing.T) (context.Context, *executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load("../../../../../../packages/ndr/chaitin-answer-platform-v25-05-001")
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(New(37, "fake-chaitin-password"))
	t.Cleanup(server.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	d := executor.Device{ID: "fixture", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo", "tls_verify": true, "agent_id": "probe-17"}, Secret: map[string]any{"password": "fake-chaitin-password", "api_token": "fake-chaitin-password"}}
	return expr.WithNow(context.Background(), time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)), e, d
}
func TestIndependentMockAuthenticationPaginationAndDatasetRows(t *testing.T) {
	ctx, e, d := fixture(t)
	result, err := e.Invoke(ctx, d, "search_assets", nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 205)
	for _, ds := range d.PackageRef.Datasets {
		result, err := e.Invoke(ctx, d, ds.Operation, nil)
		require.NoError(t, err)
		require.NotEmpty(t, result.Items)
		for _, raw := range result.Items {
			row, err := ds.Normalize(ctx, raw)
			require.NoError(t, err)
			require.NotEmpty(t, row["raw"])
		}
	}
	_, err = runner.New(e).Execute(ctx, d, "device.health", nil, 0)
	require.NoError(t, err)
	bad := d
	bad.ID = "bad"
	bad.Secret = map[string]any{"password": "wrong-fake-password", "api_token": "wrong-fake-token"}
	_, err = e.Invoke(ctx, bad, "search_assets", nil)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "wrong-fake")
}
func TestIndependentMockRejectsUnrecognizedRoutes(t *testing.T) {
	h := New(37, "fake-chaitin-password")
	for _, path := range []string{"/unknown", "/rpc"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		require.NotEqual(t, http.StatusOK, w.Code)
	}
}

func TestManagedBlockLifecycleAndPreexistingPreservation(t *testing.T) {
	ctx, e, d := fixture(t)
	r := runner.New(e)
	capInput := map[string]any{"ip": "203.0.113.66", "reason": "fixture incident", "ttl": "1h"}
	before, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": capInput["ip"]}, 0)
	require.NoError(t, err)
	require.Empty(t, before.Items, "no story target preseeded")
	state, err := r.Apply(ctx, d, "network.block_ip", capInput, nil)
	require.NoError(t, err)
	require.True(t, state.Verified)
	after, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": capInput["ip"]}, 0)
	require.NoError(t, err)
	require.Len(t, after.Items, 1)
	again, err := r.Apply(ctx, d, "network.block_ip", capInput, nil)
	require.NoError(t, err)
	require.True(t, again.Verified)
	_, err = r.Rollback(ctx, d, "network.block_ip", again, nil)
	require.NoError(t, err)
	after, err = r.Execute(ctx, d, "blocklist.read", map[string]any{"target": capInput["ip"]}, 0)
	require.NoError(t, err)
	require.Len(t, after.Items, 1, "repeat invocation must preserve existing rule")
	_, err = r.Rollback(ctx, d, "network.block_ip", state, nil)
	require.NoError(t, err)
	after, err = r.Execute(ctx, d, "blocklist.read", map[string]any{"target": capInput["ip"]}, 0)
	require.NoError(t, err)
	require.Empty(t, after.Items)
}
