package mock

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestR21BlueKingPackageOffline(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/cmdb/blueking-cmdb-v3")
	require.Empty(t, validation.Errors, validation.String())
	report := pkgtest.Run(context.Background(), p, "")
	require.NotEmpty(t, report.Cases)
	for _, c := range report.Cases {
		require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
	}
}

func TestR21BlueKingLookupPreservesCloudCandidatesAndOwnership(t *testing.T) {
	p, d, e := bluekingDevice(t)
	ctx := context.Background()
	r := runner.New(e)
	result, err := r.Execute(ctx, d, "asset.lookup", map[string]any{"ip": "192.0.2.10"}, 0)
	require.NoError(t, err)
	require.Len(t, result.Items, 2, "duplicate private IPs in distinct control areas must not collapse")
	for i, raw := range result.Items {
		item := raw.(map[string]any)
		require.Equal(t, "Commerce", item["business_name"])
		require.Equal(t, []any{"192.0.2.10"}, item["ips"])
		require.NotEmpty(t, item["owner"])
		require.Contains(t, item["contacts"], "biz-maintainer")
		evidence := item["raw"].(map[string]any)
		require.EqualValues(t, i, evidence["host"].(map[string]any)["bk_cloud_id"])
		require.NotEmpty(t, evidence["topology"])
	}
	require.Equal(t, "host-owner", result.Items[0].(map[string]any)["owner"])
	for _, input := range []map[string]any{{"hostname": "commerce-01"}, {"ci_id": "101"}, {"ip": "192.0.2.10", "ci_id": "101"}} {
		result, err = r.Execute(ctx, d, "asset.lookup", input, 0)
		require.NoError(t, err)
		require.Len(t, result.Items, 1)
		require.Equal(t, "101", result.Items[0].(map[string]any)["ci_id"])
	}
	result, err = r.Execute(ctx, d, "asset.lookup", map[string]any{"ip": "198.51.100.250"}, 0)
	require.NoError(t, err)
	require.Empty(t, result.Items)
	d.Config["bk_cloud_id"] = 1
	result, err = r.Execute(ctx, d, "asset.lookup", map[string]any{"ip": "192.0.2.10"}, 0)
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	require.Equal(t, "102", result.Items[0].(map[string]any)["ci_id"])
	_, err = r.Execute(ctx, d, "asset.lookup", nil, 0)
	require.Error(t, err)
	for _, datasetID := range []string{"hosts", "businesses"} {
		ds, ok := p.Dataset(datasetID)
		require.True(t, ok)
		result, err = e.Invoke(ctx, d, ds.Operation, nil, executor.WithLimit(10))
		require.NoError(t, err)
		require.NotEmpty(t, result.Items)
		row, normErr := ds.Normalize(ctx, result.Items[0])
		require.NoError(t, normErr)
		require.NotEmpty(t, row["ci_id"])
		require.NotEmpty(t, row["owner"])
	}
	result, err = r.Execute(ctx, d, "device.health", nil, 0)
	require.NoError(t, err)
	require.Equal(t, "ok", result.Data.(map[string]any)["status"])
	d.Secret["bk_app_secret"] = "fake-wrong-secret"
	_, err = e.Invoke(ctx, d, "hosts.list", nil)
	require.Error(t, err)
}

func TestR21BlueKingPaginatesBeyondHostPageLimit(t *testing.T) {
	_, d, e := bluekingDevice(t)
	result, err := e.Invoke(context.Background(), d, "hosts.list", nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 503)
	require.Equal(t, float64(603), result.Items[502].(map[string]any)["bk_host_id"])
	require.False(t, result.Truncated)
	result, err = e.Invoke(context.Background(), d, "hosts.list", nil, executor.WithLimit(501))
	require.NoError(t, err)
	require.Len(t, result.Items, 501)
	require.True(t, result.Truncated)
}

func bluekingDevice(t *testing.T) (*pkgspec.Package, executor.Device, *executor.Executor) {
	t.Helper()
	p, report := pkgspec.Load("../../packages/cmdb/blueking-cmdb-v3")
	require.Empty(t, report.Errors, report.String())
	h, err := New("cmdb/blueking-cmdb-v3", Options{Seed: 21, Credential: "fake-blueking-secret"})
	require.NoError(t, err)
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	var spec *DemoDeviceSpec
	for _, def := range List() {
		if def.ID == "cmdb/blueking-cmdb-v3" {
			spec = def.Demo
		}
	}
	require.NotNil(t, spec)
	config, secrets := spec.Credentials(p, server.URL, "fake-blueking-secret")
	e := executor.New(executor.Options{ReadOnly: true})
	t.Cleanup(e.Close)
	return p, executor.Device{ID: t.Name(), PackageRef: p, Config: config, Secret: secrets}, e
}
