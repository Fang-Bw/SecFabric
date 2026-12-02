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

const packagePath = "../../../../../../packages/siem/prometheus-alertmanager-v0-27-0"

func TestPackageContract(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 7)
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
	device := executor.Device{ID: "fixture", PackageRef: p, Config: map[string]any{"base_url": "http://mock", "tls_verify": true}, Secret: map[string]any{"token": "fake-observe-token"}}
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
	_, err := e.Invoke(ctx, device, "alerts.list", nil)
	require.Error(t, err)
}

func TestMockAuthenticationGate(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v2/alerts", nil)
	New(71, "fake-observe-token").ServeHTTP(w, req)
	require.Equal(t, 401, w.Code, "unauthenticated protocol requests must be rejected")
}
