package atrust

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestATrustPackageAuthenticatesAndRetrievesEveryInventory(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/identity/sangfor-atrust-v3")
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(New(42, "fake-integration-credential"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "atrust-integration", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true, "lang": "zh-CN"}, Secret: map[string]any{"app_id": APIID, "app_secret": "fake-integration-credential"}}
	for _, dataset := range p.Datasets {
		t.Run(dataset.ID, func(t *testing.T) {
			// Force a partial page to prove body and query paging use the real signature.
			for i := range p.Operations {
				if p.Operations[i].ID == dataset.Operation {
					p.Operations[i].Pagination.PageSize = 17
				}
			}
			before := time.Now().Add(-time.Second)
			result, err := e.Invoke(context.Background(), d, dataset.Operation, nil)
			require.NoError(t, err)
			want := 1
			if dataset.ID == "config-user-directory" {
				want = 2
			}
			if dataset.Kind == "asset" {
				want = 60
				require.Equal(t, 4, result.Pages)
			}
			require.Len(t, result.Items, want)
			row, err := dataset.Normalize(context.Background(), result.Items[0])
			require.NoError(t, err)
			at, err := time.Parse(time.RFC3339Nano, row["event_time"].(string))
			require.NoError(t, err)
			require.True(t, at.After(before))
			require.True(t, at.Before(time.Now().Add(time.Second)))
			if dataset.ID == "asset-host" {
				require.Equal(t, datasources.World(42)[0].Name, row["host_name"])
				require.NotContains(t, row, "host_ip")
			}
		})
	}
	d.Secret = map[string]any{"app_id": APIID, "app_secret": "fake-wrong"}
	_, err := e.Invoke(context.Background(), d, "endpoint.list", nil)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "fake-wrong")
}

func TestNativeATrustSignatureUsesUnescapedQueryValues(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/identity/sangfor-atrust-v3")
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(New(42, "fake-query-credential"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "query-signature", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true, "lang": "en-US+test"}, Secret: map[string]any{"app_id": APIID, "app_secret": "fake-query-credential"}}
	_, err := e.Invoke(context.Background(), d, "user.list", nil)
	require.NoError(t, err, "signing must use the logical query value, not its percent-encoded wire representation")
}
