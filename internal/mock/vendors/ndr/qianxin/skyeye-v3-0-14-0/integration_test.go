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
	p, report := pkgspec.Load("../../../../../../packages/ndr/qianxin-skyeye-v3-0-14-0")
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
	input = map[string]any{"start_time": "1791244800000", "end_time": "1791331200000"}
	result, err := e.Invoke(ctx, d, "alarm.list", input)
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
	_, err = e.Invoke(ctx, d, "alarm.list", input)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "wrong-fake-token")
}
func TestAlarmTimeRangeIsHalfOpen(t *testing.T) {
	ctx, e, d := setup(t)
	result, err := e.Invoke(ctx, d, "alarm.list", map[string]any{"start_time": "1791244800000", "end_time": "1791244920000"})
	require.NoError(t, err)
	require.Empty(t, result.Items)
	result, err = e.Invoke(ctx, d, "alarm.list", map[string]any{"start_time": "1791244920000", "end_time": "1791244980000"})
	require.NoError(t, err)
	require.Len(t, result.Items, 205)
}
