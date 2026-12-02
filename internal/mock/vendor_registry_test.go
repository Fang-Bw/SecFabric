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

var vendorPackages = []string{
	"waf/chaitin-safeline-v1-0-0", "firewall/sangfor-af-v8-0-85", "firewall/sangfor-af-v8-0-48",
	"firewall/qianxin-secgate3600-v3-6-6-0", "edr/huorong-edr-v1-0", "identity/sangfor-atrust-v3",
	"firewall/threatbook-onesig-v2-5-3-20250710", "firewall/threatbook-onesig-v2-5-3-20260321",
}

func vendorCredentials() (map[string]any, map[string]any) {
	config := map[string]any{"username": "demo", "block_group_id": "17", "block_group_uuid": "story-deny"}
	secrets := map[string]any{"api_token": "fake-vendor-key", "password": "fake-vendor-key", "username": "demo", "secret_id": "demo", "secret_key": "fake-vendor-key", "app_id": "fake-mock-api-id", "app_secret": "fake-vendor-key", "api_key": "fake-mock-api-key", "api_secret": "fake-vendor-key"}
	return config, secrets
}
func TestR12aRegistryCoversEveryPackage(t *testing.T) {
	ids := map[string]bool{}
	for _, d := range mock.List() {
		ids[d.ID] = true
	}
	for _, path := range vendorPackages {
		p, report := pkgspec.Load(filepath.Join("../../packages", path))
		require.Empty(t, report.Errors)
		require.True(t, ids[p.Catalog.Mock], "%s mock %s is registered", path, p.Catalog.Mock)
		h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-vendor-key"})
		require.NoError(t, err)
		require.NotNil(t, h)
	}
}

func TestR12aRegisteredVendorsParticipateInFederatedSearch(t *testing.T) {
	f := testutil.Setup(t)
	e := executor.New(executor.Options{})
	defer e.Close()
	keys, err := secret.Load(t.TempDir(), nil)
	require.NoError(t, err)
	reg := registry.New(f.DB, f.Auth, true)
	devices := device.New(f.DB, f.Auth, reg, keys, e)
	svc := dataquery.New(f.DB, f.Auth, devices, e, dataquery.Options{})
	for _, path := range vendorPackages {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors)
			_, err := reg.ImportSystem(context.Background(), filepath.Join("../../packages", path))
			require.NoError(t, err)
			h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-vendor-key"})
			require.NoError(t, err)
			server := httptest.NewServer(h)
			defer server.Close()
			config, secrets := vendorCredentials()
			config["base_url"] = server.URL
			// Supply only declared fields, as the device API does.
			declared := p.Connector.Credentials["properties"].(map[string]any)
			provided := map[string]any{}
			for k, v := range config {
				provided[k] = v
			}
			for k, v := range secrets {
				provided[k] = v
			}
			config, secrets = map[string]any{}, map[string]any{}
			for k, v := range provided {
				field, ok := declared[k].(map[string]any)
				if !ok {
					continue
				}
				if field["x-sf-secret"] == true {
					secrets[k] = v
				} else {
					config[k] = v
				}
			}
			d, err := devices.Create(f.Context, device.WriteInput{Name: path, PackageName: p.Metadata.Name, PackageVersion: p.Metadata.Version, Config: config, Secrets: secrets})
			require.NoError(t, err)
			kinds := map[string]bool{}
			for _, dataset := range p.Datasets {
				kinds[dataset.Kind] = true
			}
			require.NotEmpty(t, kinds)
			for kind := range kinds {
				response, err := svc.Search(f.Context, dataquery.Request{Kind: kind, Selector: query.Selector{DeviceIDs: []int64{d.ID}}})
				require.NoError(t, err)
				require.NotEmpty(t, response.Sources)
				for _, source := range response.Sources {
					require.Equal(t, "ok", source.Status, "%s %+v", kind, source)
					require.Zero(t, source.MappingErrors, "%s %+v", kind, source)
				}
				require.Positive(t, response.Basis.Matched, "%s: %+v", kind, response.Sources)
			}
		})
	}
}
