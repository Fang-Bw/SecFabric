package mock_test

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR12bHuaweiAndDemoShareTargetAcrossConfigSearch(t *testing.T) {
	f := testutil.Setup(t)
	e := executor.New(executor.Options{})
	defer e.Close()
	keys, err := secret.Load(t.TempDir(), nil)
	require.NoError(t, err)
	reg := registry.New(f.DB, f.Auth, true)
	devices := device.New(f.DB, f.Auth, reg, keys, e)
	ids := []int64{}
	for _, path := range []string{"demo/demo-firewall", "waf/huaweicloud-waf"} {
		p, report := pkgspec.Load(filepath.Join("../../packages", path))
		require.Empty(t, report.Errors)
		_, err = reg.ImportSystem(context.Background(), filepath.Join("../../packages", path))
		require.NoError(t, err)
		h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-story-key"})
		require.NoError(t, err)
		upstream := httptest.NewServer(h)
		defer upstream.Close()
		config := map[string]any{"base_url": upstream.URL, "username": "demo"}
		secrets := map[string]any{"password": "fake-story-key"}
		if path == "waf/huaweicloud-waf" {
			config = map[string]any{"base_url": upstream.URL, "tls_verify": true, "project_id": "fake-project", "policy_id": "fake-policy"}
			secrets = map[string]any{"ak": "fake-mock-ak", "sk": "fake-story-key"}
		}
		d, err := devices.Create(f.Context, device.WriteInput{Name: p.Metadata.Name, PackageName: p.Metadata.Name, PackageVersion: p.Metadata.Version, Config: config, Secrets: secrets})
		require.NoError(t, err)
		ids = append(ids, d.ID)
	}
	svc := dataquery.New(f.DB, f.Auth, devices, e, dataquery.Options{})
	result, err := svc.Search(f.Context, dataquery.Request{Kind: "config", Limit: 5000, DataTypes: []string{"object"}, Selector: query.Selector{DeviceIDs: ids}})
	require.NoError(t, err)
	require.False(t, result.Partial)
	require.Len(t, result.Sources, 4)
	for _, source := range result.Sources {
		require.Equal(t, "ok", source.Status)
		require.Positive(t, source.Matched)
		require.Zero(t, source.MappingErrors)
	}
	require.NotEmpty(t, result.Rows)
	var demoHost, huaweiRule bool
	for _, row := range result.Rows {
		demoHost = demoHost || row["host_ip"] == "10.20.0.10"
		huaweiRule = huaweiRule || row["object_name"] == "10.20.0.10"
	}
	require.True(t, demoHost)
	require.True(t, huaweiRule)
}
