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
	"slices"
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
	require.GreaterOrEqual(t, len(result.Cases), 2+0)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, c.Name+": "+c.Message)
	}
}

func TestB1MockRejectsUnauthenticatedRequests(t *testing.T) {
	h := New(19, "fake-b1-key")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/linkage_block/deny_list/operate", nil))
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

func TestB1IrreversibleControlAndProbe(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/threatbook-tdp")
	require.Empty(t, report.Errors, report.String())
	require.GreaterOrEqual(t, len(p.Bindings), 2)
	index := slices.IndexFunc(p.Bindings, func(binding pkgspec.Binding) bool {
		return binding.Capability == "x-threatbook.domain.block"
	})
	require.NotEqual(t, -1, index, "historical domain block capability remains available")
	binding := p.Bindings[index]
	require.Equal(t, "L2", binding.Risk)
	require.NotEmpty(t, binding.Irreversible["en"])
	require.Empty(t, binding.Rollback)
	def, _ := p.Capability(binding.Capability)
	_, err := runner.Input(def, map[string]any{"domain": "blocked.example.invalid", "reason": "Fixture", "ttl": "1h"})
	require.ErrorContains(t, err, "SF_INPUT_INVALID")
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(500) }))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "probe", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"api_key": "fake-b1-key", "signing_secret": "fake-b1-key"}}
	_, err = e.Invoke(context.Background(), d, p.Probe.Operation, p.Probe.Input)
	require.Error(t, err)
	require.Positive(t, calls, "merged package probes its read-only host API")
	before := calls
	_, err = runner.New(e).Execute(context.Background(), d, binding.Capability, map[string]any{"domain": "blocked.example.invalid", "reason": "Fixture"}, 0)
	require.ErrorContains(t, err, "SF_MUTATION_REQUIRES_CHANGE")
	require.Equal(t, before, calls)
}
