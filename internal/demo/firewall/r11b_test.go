package firewall

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDemoStatusResponseAndConfigurationDatasets(t *testing.T) {
	p, r := pkgspec.Load("../../../packages/demo/demo-firewall")
	require.Empty(t, r.Errors)
	s := httptest.NewServer(New(Options{Username: "demo", Password: "fake-r11b-password"}))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "r11b", PackageRef: p, Config: map[string]any{"base_url": s.URL, "username": "demo"}, Secret: map[string]any{"password": "fake-r11b-password"}}
	for _, id := range []string{"device.status.read", "allowlist.read", "network.address_group.read", "network.policy.read"} {
		result, err := runner.New(e).Execute(context.Background(), d, id, nil, 100)
		require.NoError(t, err, id)
		require.NotEmpty(t, result.Data)
		if id == "device.status.read" {
			require.Equal(t, float64(23), result.Data.(map[string]any)["cpu"])
		} else {
			require.NotEmpty(t, result.Items)
		}
	}
	from := time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC)
	for _, id := range []string{"config-route", "config-object", "config-log-forward", "metric-top-source", "metric-traffic", "event-audit"} {
		ds, ok := p.Dataset(id)
		require.True(t, ok, id)
		plan, err := ds.Plan(context.Background(), filter.Node{}, filter.TimeRange{From: from, To: from.Add(time.Hour)}, false)
		require.NoError(t, err)
		result, err := e.Invoke(context.Background(), d, ds.Operation, plan.Input, executor.WithLimit(5000))
		require.NoError(t, err)
		require.NotEmpty(t, result.Items)
		for _, raw := range result.Items {
			row, err := ds.Normalize(context.Background(), raw)
			require.NoError(t, err)
			require.NotEmpty(t, row["event_time"])
			require.NotEmpty(t, row["data_type"])
		}
	}
	report := pkgtest.Run(context.Background(), p, "")
	require.True(t, report.Success, "%+v", report.Cases)
}
