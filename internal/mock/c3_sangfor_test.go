package mock

import (
	"context"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestC3SangforPackages(t *testing.T) {
	cases := []struct {
		path     string
		datasets []string
	}{
		{"edr/sangfor-edr", []string{"advanced-warnings", "advanced-incidents"}},
		{"ndr/sangfor-xdr-v2-2", []string{"alerts"}},
		{"ndr/sangfor-xdr-v2-0-45", nil},
		{"ndr/sangfor-sip", nil},
		{"firewall/sangfor-af-v8-0-106", nil},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", tc.path))
			require.Empty(t, report.Errors)
			require.NotNil(t, p)
			for _, id := range tc.datasets {
				_, found := p.Dataset(id)
				require.True(t, found, "missing dataset %s", id)
			}
			result := pkgtest.Run(context.Background(), p, "")
			require.NotEmpty(t, result.Cases)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

// Generic JSON and hints without record fields remain insufficient under D33.
func TestC3UnprovenDatasetsStayUnmapped(t *testing.T) {
	for _, path := range []string{"ndr/sangfor-xdr-v2-0-45", "firewall/sangfor-af-v8-0-106"} {
		p, report := pkgspec.Load(filepath.Join("../../packages", path))
		require.Empty(t, report.Errors)
		historical, historicalReport := pkgspec.FromFiles(packagehistory.Files(t, path))
		require.Empty(t, historicalReport.Errors, historicalReport.String())
		require.Empty(t, historical.Datasets, path)
		require.NotNil(t, p)
	}
}

func TestC3MocksAuthenticateAndRunContracts(t *testing.T) {
	for _, path := range []string{"edr/sangfor-edr", "ndr/sangfor-xdr-apps-api", "ndr/sangfor-xdr-v2-2", "firewall/sangfor-af-v8-0-106"} {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors)
			h, err := New(path, Options{Seed: 42, Credential: "fake-c3-key"})
			require.NoError(t, err)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/unknown", nil))
			require.Equal(t, http.StatusUnauthorized, w.Code)
			server := httptest.NewServer(h)
			defer server.Close()
			var spec *DemoDeviceSpec
			for _, d := range List() {
				if d.ID == path {
					spec = d.Demo
				}
			}
			require.NotNil(t, spec)
			config, secret := spec.Credentials(p, server.URL, "fake-c3-key")
			ex := executor.New(executor.Options{})
			defer ex.Close()
			device := executor.Device{ID: path, PackageRef: p, Config: config, Secret: secret}
			_, err = ex.Invoke(context.Background(), device, p.Probe.Operation, p.Probe.Input)
			require.NoError(t, err)
			if path != "edr/sangfor-edr" {
				return
			}
			result, err := ex.Invoke(context.Background(), device, "warning.list", nil)
			require.NoError(t, err)
			require.Len(t, result.Items, 51)
			require.Equal(t, 2, result.Pages)
			ds, ok := p.Dataset("advanced-warnings")
			require.True(t, ok)
			for _, raw := range result.Items {
				row, err := ds.Normalize(context.Background(), raw)
				require.NoError(t, err)
				require.Equal(t, "192.0.2.43", row["host_ip"])
			}
		})
	}
}
