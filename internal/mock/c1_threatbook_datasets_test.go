package mock_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestC1NGTIPVulnerabilityDatasetAgainstMock(t *testing.T) {
	p, report := pkgspec.Load("../../packages/intel/threatbook-ngtip-v5")
	require.Empty(t, report.Errors, report.String())
	h, err := mock.New("intel/threatbook-ngtip-v5", mock.Options{Seed: 42, Credential: "fake-c1-key"})
	require.NoError(t, err)
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	d := executor.Device{ID: "c1-ngtip", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"api_key": "fake-c1-key"}}
	result, err := e.Invoke(context.Background(), d, "vulnerability.search", map[string]any{"vuln_id": "CVE-2026-12345", "limit": 20})
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	var dataset *pkgspec.Dataset
	for i := range p.Datasets {
		if p.Datasets[i].ID == "vulnerability-catalog" {
			dataset = &p.Datasets[i]
		}
	}
	require.NotNil(t, dataset)
	require.Equal(t, "octobus-impl", dataset.FieldSource)
	row, err := dataset.Normalize(context.Background(), result.Items[0])
	require.NoError(t, err)
	require.Equal(t, "CVE-2026-12345", row["cve_id"])
	require.NotEmpty(t, row["event_time"])
	require.NotContains(t, row, "severity")
	require.NotContains(t, row, "host_ip")
	missing, err := e.Invoke(context.Background(), d, "vulnerability.search", map[string]any{"vuln_id": "CVE-2026-99999", "limit": 20})
	require.NoError(t, err)
	require.Empty(t, missing.Items, "the mock must honor exact vulnerability filtering")
}
