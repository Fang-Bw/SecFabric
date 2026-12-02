package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"testing"
	"time"
)

const packagePath = "../../../../../../packages/siem/prometheus-prometheus-v3-0-1"

func TestPackageContract(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 16)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, c.Name+": "+c.Message)
	}
}
func TestExecutorAgainstVendorMock(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(New(71, "fake-observe-token"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	device := executor.Device{ID: "fixture", PackageRef: p, Config: map[string]any{"base_url": "http://mock", "tls_verify": true, "promql": "up"}, Secret: map[string]any{"token": "fake-observe-token"}}
	device.Config["base_url"] = server.URL
	ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC))
	r := runner.New(e)
	for _, binding := range p.Bindings {
		_, err := r.Execute(ctx, device, binding.Capability, nil, 0)
		require.NoError(t, err, binding.Capability)
	}
	for _, dataset := range p.Datasets {
		out, err := e.Invoke(ctx, device, dataset.Operation, nil)
		require.NoError(t, err, dataset.ID)
		require.NotEmpty(t, out.Items, dataset.ID)
		for _, item := range out.Items {
			row, err := dataset.Normalize(ctx, item)
			require.NoError(t, err, dataset.ID)
			require.NotEmpty(t, row["event_time"])
			if dataset.Kind == "alert" {
				require.EqualValues(t, 2, row["severity"], "mock warning label must normalize to medium severity")
			}
		}
	}
	device.ID = "bad"
	device.Secret = map[string]any{"token": "wrong-fake", "password": "wrong-fake"}
	_, err := e.Invoke(ctx, device, "buildinfo.get", nil)
	require.Error(t, err)
}

func TestMockAuthenticationGate(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v1/query", nil)
	New(71, "fake-observe-token").ServeHTTP(w, req)
	require.Equal(t, 401, w.Code, "unauthenticated protocol requests must be rejected")
}

func TestR19bTargetPoolAndHistogramBoundary(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewServer(New(71, "fake-r19b-token"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "r19b", PackageRef: p, Config: map[string]any{"base_url": s.URL, "tls_verify": true, "promql": "up"}, Secret: map[string]any{"token": "fake-r19b-token"}}
	t.Run("OS-007 pool filters targets", func(t *testing.T) {
		for _, pool := range []string{"batch", "fake-other"} {
			result, err := e.Invoke(context.Background(), d, "targets.list", map[string]any{"scrape_pool": pool})
			require.NoError(t, err)
			require.Len(t, result.Items, 1)
			require.Equal(t, pool, result.Items[0].(map[string]any)["scrapePool"])
		}
	})
	t.Run("OS-006 mixed vector keeps raw histogram", func(t *testing.T) {
		result, err := e.Invoke(context.Background(), d, "query.instant", nil)
		require.NoError(t, err)
		require.Len(t, result.Items, 1)
		raw := result.Data.(map[string]any)["data"].(map[string]any)["result"].([]any)
		require.Len(t, raw, 2)
		require.Contains(t, raw[1], "histogram")
	})
}
