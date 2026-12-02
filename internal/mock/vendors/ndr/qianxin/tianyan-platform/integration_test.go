package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"testing"
	"time"
)

func setup(t *testing.T) (context.Context, *executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load("../../../../../../packages/ndr/qianxin-tianyan-platform")
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewServer(New(42, "fake-qianxin-csrf"))
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	d := executor.Device{ID: "fixture", PackageRef: p, Config: map[string]any{"base_url": s.URL, "tls_verify": true, "staff_name": "fixture-operator"}, Secret: map[string]any{"csrf_token": "fake-qianxin-csrf", "cookie": "session=fake-qianxin-csrf"}}
	return expr.WithNow(context.Background(), time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)), e, d
}
func TestMockAuthenticationAndPagination(t *testing.T) {
	ctx, e, d := setup(t)
	input := map[string]any{}

	result, err := e.Invoke(ctx, d, "asset.list", input)
	require.NoError(t, err)
	require.Len(t, result.Items, 205)
	for _, raw := range result.Items {
		row, err := d.PackageRef.Datasets[0].Normalize(ctx, raw)
		require.NoError(t, err)
		require.NotEmpty(t, row["raw"])
	}
	_, err = runner.New(e).Execute(ctx, d, "device.health", nil, 0)
	require.NoError(t, err)
	d.ID = "wrong"
	d.Secret = map[string]any{"csrf_token": "wrong-fake-token", "cookie": "session=wrong-fake-token"}
	_, err = e.Invoke(ctx, d, "asset.list", input)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "wrong-fake-token")
}
func TestHandledCapabilityIsIrreversibleL2(t *testing.T) {
	ctx, e, d := setup(t)
	def, ok := d.PackageRef.Capability("x-qianxin.alarm.mark_handled")
	require.True(t, ok)
	require.Equal(t, "L2", def.Risk)
	r := runner.New(e)
	state, err := r.Apply(ctx, d, def.ID, map[string]any{"alarm_id": "alarm-17"}, nil)
	require.NoError(t, err)
	require.True(t, state.Applied)
	result, err := e.Invoke(ctx, d, "alarm.list", map[string]any{"status": "1"})
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	_, err = r.Rollback(ctx, d, def.ID, state, nil)
	require.Error(t, err)
	_, err = r.Apply(ctx, d, def.ID, map[string]any{"alarm_id": ""}, nil)
	require.Error(t, err)
}
