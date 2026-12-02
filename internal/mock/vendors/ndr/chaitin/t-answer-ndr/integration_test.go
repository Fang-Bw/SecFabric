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
	p, report := pkgspec.Load("../../../../../../packages/ndr/chaitin-t-answer-ndr")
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
	result, err := e.Invoke(ctx, d, "list_assets", nil)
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
	_, err = e.Invoke(ctx, bad, "list_assets", nil)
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
