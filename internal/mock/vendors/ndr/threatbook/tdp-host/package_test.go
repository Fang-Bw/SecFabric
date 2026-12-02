package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	merged "github.com/JimWen/secfabric/internal/mock/vendors/ndr/threatbook/tdp"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestB1ProtocolInventoryAndGoldenCases(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/threatbook-tdp")
	require.Empty(t, report.Errors, report.String())
	require.GreaterOrEqual(t, len(p.Operations), 3)
	require.GreaterOrEqual(t, len(p.Datasets), 1)
	require.GreaterOrEqual(t, len(p.Interfaces), 3)
	for _, item := range p.Interfaces {
		require.Equal(t, "confirmed", item.Status)
		require.NotEmpty(t, item.Note)
	}
	for _, d := range p.Datasets {
		if d.Kind == "intel" {
			require.Equal(t, "now", d.Map["event_time"])
			require.Empty(t, d.Time.Pushdown)
		}
	}
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 1+1)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, c.Name+": "+c.Message)
	}
}

func TestB1MockRejectsUnauthenticatedRequests(t *testing.T) {
	h := New(19, "fake-b1-key")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/web/host/getFallHostSumList", nil))
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestB1ExecutorAndReadBindingsAgainstMock(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/threatbook-tdp")
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(merged.New(73, "fake-b1-key"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "fixture", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true, "sandbox_type": "linux_fixture"}, Secret: map[string]any{"api_key": "fake-b1-key", "signing_secret": "fake-b1-key"}}
	for _, c := range p.Cases {
		if c.Operation == "" || !c.Expect.Success {
			continue
		}
		result, err := e.Invoke(context.Background(), d, c.Operation, c.Input)
		require.NoError(t, err, c.Name)
		require.NotNil(t, result.Data, c.Name)
		for _, dataset := range p.Datasets {
			if dataset.Operation == c.Operation {
				for _, item := range result.Items {
					_, err := dataset.Normalize(context.Background(), item)
					require.NoError(t, err, dataset.ID)
				}
			}
		}
	}
	for _, binding := range p.Bindings {
		def, _ := p.Capability(binding.Capability)
		if def.Kind != "readonly" {
			continue
		}
		input := map[string]any{}
		if binding.Capability != "device.health" {
			for _, c := range p.Cases {
				if c.Operation == binding.Steps[0].Operation && c.Expect.Success {
					input = c.Input
					break
				}
			}
		}
		_, err := runner.New(e).Execute(context.Background(), d, binding.Capability, input, 0)
		require.NoError(t, err, binding.Capability)
	}
}
