package onesig

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestOneSIGPackagesUseSignedOperationWithoutSessionLogin(t *testing.T) {
	server := httptest.NewServer(New(42, "fake-integration-credential"))
	defer server.Close()
	for _, version := range []string{"20250710", "20260321"} {
		t.Run(version, func(t *testing.T) {
			p, report := pkgspec.Load("../../../../../packages/firewall/threatbook-onesig-v2-5-3-" + version)
			require.Empty(t, report.Errors, report.String())
			for i := range p.Operations {
				if p.Operations[i].ID == "inbound_blacklist.list" {
					p.Operations[i].Pagination.PageSize = 17
				}
			}
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: version, PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true, "api_prefix": ""}, Secret: map[string]any{"api_key": APIKey, "api_secret": "fake-integration-credential"}}
			result, err := e.Invoke(context.Background(), d, "inbound_blacklist.list", nil)
			require.NoError(t, err)
			require.Len(t, result.Items, 60)
			require.Equal(t, 4, result.Pages)
			normalized, err := runner.New(e).Execute(context.Background(), d, "blocklist.read", map[string]any{"target": "10.20.0.10"}, 0)
			require.NoError(t, err)
			output := normalized.Data.(map[string]any)
			items := output["items"].([]any)
			require.Len(t, items, 1)
			require.Equal(t, "10.20.0.10", items[0].(map[string]any)["target"])
			dataset, ok := p.Dataset("config-inbound-blocklist")
			require.True(t, ok)
			row, err := dataset.Normalize(context.Background(), result.Items[0])
			require.NoError(t, err)
			require.Equal(t, "10.20.0.10", row["object_name"])
		})
	}
}
