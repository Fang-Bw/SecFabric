package datasources

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestPackagesAndPushdownEquivalence(t *testing.T) {
	tr := filter.TimeRange{From: time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC), To: time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC)}
	for _, name := range Names {
		t.Run(name, func(t *testing.T) {
			p, r := pkgspec.Load("../../../packages/demo/demo-" + name)
			require.Empty(t, r.Errors)
			report := pkgtest.Run(context.Background(), p, "")
			require.True(t, report.Success, "%+v", report.Cases)
			server := httptest.NewServer(New(Options{Name: name, Seed: 42, Credential: "fake-datasource-test-key"}))
			defer server.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			device := executor.Device{ID: name, PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secret: map[string]any{"credential": "fake-datasource-test-key"}}
			for _, d := range p.Datasets {
				t.Run(d.ID, func(t *testing.T) { assertDatasetEquivalent(t, e, device, d, tr) })
			}
		})
	}
}
func assertDatasetEquivalent(t *testing.T, e *executor.Executor, device executor.Device, d pkgspec.Dataset, tr filter.TimeRange) {
	t.Helper()
	for _, condition := range datasetConditions(d) {
		pushed := matchingRows(t, e, device, d, tr, condition, false)
		local := matchingRows(t, e, device, d, tr, condition, true)
		require.Equal(t, pushed, local, "%s/%s", condition.Field, condition.Op)
	}
}
func datasetConditions(d pkgspec.Dataset) []filter.Node {
	out := []filter.Node{{}, {Field: "host_ip", Op: "eq", Value: "10.20.0.10"}}
	values := map[string]any{"host_ip": "10.20.0.10", "pname": "curl", "severity": float64(3), "ioc_value": "203.0.113.66"}
	for key, push := range d.Pushdown {
		for _, op := range push.Ops {
			v := values[key]
			if op == "in" {
				v = []any{v}
			}
			out = append(out, filter.Node{Field: key, Op: op, Value: v})
		}
	}
	if _, ok := d.Pushdown["severity"]; ok {
		out = append(out, filter.Node{Field: "severity", Op: "gte", Value: 3.5})
	}
	if _, ok := d.Pushdown["host_ip"]; ok {
		out = append(out, filter.Node{Field: "host_ip", Op: "eq", Value: "::ffff:10.20.0.10"})
	}
	return out
}
func matchingRows(t *testing.T, e *executor.Executor, device executor.Device, d pkgspec.Dataset, tr filter.TimeRange, condition filter.Node, disabled bool) []string {
	t.Helper()
	plan, err := d.Plan(context.Background(), condition, tr, disabled)
	require.NoError(t, err)
	result, err := e.Invoke(context.Background(), device, d.Operation, plan.Input, executor.WithLimit(5000))
	require.NoError(t, err)
	require.False(t, result.Truncated)
	kind, _ := device.PackageRef.DataKind(d.Kind)
	rows := []string{}
	for _, raw := range result.Items {
		row, err := d.Normalize(expr.WithNow(context.Background(), tr.To), raw)
		require.NoError(t, err)
		if filter.Match(condition, row, kind.FieldMap()) {
			rows = append(rows, Canonical(row))
		}
	}
	return rows
}

func TestWorldAndAttackStory(t *testing.T) {
	w := World(42)
	require.Len(t, w, 60)
	require.Equal(t, w, World(42))
	require.NotEqual(t, w, World(43))
	from := time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ source, dataset, field, value string }{{"hids", "event-login", "login_result", "failure"}, {"hids", "event-login", "login_result", "success"}, {"hids", "event-process_start", "pname", "curl"}, {"edr", "event-process_start", "pname", "curl"}, {"ndr", "event-network_connection", "dst_ip", "203.0.113.66"}, {"ndr", "alert", "data_type", "c2"}, {"scanner", "vulnerability", "cve_id", "CVE-2021-44228"}, {"hids", "risk-weak_password", "account_name", "admin"}, {"intel", "intel-ip", "ioc_value", "203.0.113.66"}} {
		rows := Generate(Options{Name: tc.source, Seed: 42}, tc.dataset, from, from.Add(time.Hour))
		require.NotEmpty(t, rows)
		found := false
		for _, row := range rows {
			if row[tc.field] == tc.value {
				found = true
			}
		}
		require.True(t, found, "%+v", tc)
	}
}
func TestExecutorMarksRowLimitTruncation(t *testing.T) {
	p, r := pkgspec.Load("../../../packages/demo/demo-hids")
	require.Empty(t, r.Errors)
	server := httptest.NewServer(New(Options{Name: "hids", Seed: 42, Credential: "fake-limit-key"}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	result, err := e.Invoke(context.Background(), executor.Device{ID: "limit", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secret: map[string]any{"credential": "fake-limit-key"}}, "data.event.process_start", map[string]any{"from": "2026-10-06T09:00:00Z", "to": "2026-10-06T10:00:00Z"}, executor.WithLimit(5))
	require.NoError(t, err)
	require.Len(t, result.Items, 5)
	require.True(t, result.Truncated)
}

func TestHIDSPreservesMillisecondTimestamps(t *testing.T) {
	p, report := pkgspec.Load("../../../packages/demo/demo-hids")
	require.Empty(t, report.Errors)
	dataset, ok := p.Dataset("event-process_start")
	require.True(t, ok)
	row, err := dataset.Normalize(context.Background(), map[string]any{"ts": int64(1791277200123)})
	require.NoError(t, err)
	require.Equal(t, "2026-10-06T09:00:00.123Z", row["event_time"])
}
