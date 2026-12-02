package mockvendor

import (
	"context"
	"encoding/json"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"testing"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestNativePackageProtocolAndRows(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/nist-nvd-v2")
	require.Empty(t, report.Errors, report.String())
	require.GreaterOrEqual(t, len(p.Operations), 2)
	require.NotEmpty(t, p.Datasets)
	require.NotEmpty(t, p.Bindings)
	for _, in := range p.Interfaces {
		require.Equal(t, "confirmed", in.Status)
		require.NotEmpty(t, in.Note)
	}
	result := pkgtest.Run(context.Background(), p, "")
	require.NotEmpty(t, result.Cases)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, c.Name+": "+c.Message)
	}
}

func TestPackageAgainstIndependentMock(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/nist-nvd-v2")
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(New(42, "fake-public-key"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "public-test", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"api_key": "fake-public-key"}}
	cases := []struct{ operation, input, field string }{{operation: "cve.lookup", input: "{\"cve_id\": \"CVE-2026-47001\"}", field: "totalResults"}, {operation: "cve.search", input: "{\"skip\": 1, \"limit\": 1}", field: "totalResults"}}
	for _, c := range cases {
		t.Run(c.operation, func(t *testing.T) {
			input := map[string]any{}
			require.NoError(t, json.Unmarshal([]byte(c.input), &input))
			result, err := e.Invoke(context.Background(), d, c.operation, input)
			require.NoError(t, err)
			require.Contains(t, result.Data, c.field)
		})
	}
	for _, path := range []string{"/unknown", "/"} {
		w := httptest.NewRecorder()
		New(42, "fake-public-key").ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		require.Equal(t, 404, w.Code)
	}
}
func TestIOCPushdown(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/nist-nvd-v2")
	require.Empty(t, report.Errors)
	for _, dataset := range p.Datasets {
		for field, push := range dataset.Pushdown {
			plan, err := dataset.Plan(context.Background(), filter.Node{Field: field, Op: "eq", Value: "CVE-2026-47001"}, filter.TimeRange{}, false)
			require.NoError(t, err)
			for input := range push.Input {
				require.Contains(t, plan.Input, input)
			}
		}
	}
}

func TestNVDMockHonorsPublicationBounds(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/nist-nvd-v2")
	require.Empty(t, report.Errors)
	s := httptest.NewServer(New(42, "fake-public-key"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "publication-bounds", PackageRef: p, Config: map[string]any{"base_url": s.URL}}
	for _, input := range []map[string]any{{"pub_start_date": "2027-01-01T00:00:00Z"}, {"pub_end_date": "2025-01-01T00:00:00Z"}} {
		result, err := e.Invoke(context.Background(), d, "cve.search", input)
		require.NoError(t, err)
		require.Empty(t, result.Items)
	}
}
