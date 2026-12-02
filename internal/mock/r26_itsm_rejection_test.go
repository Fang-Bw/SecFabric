package mock_test

import (
	"context"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	wiremock "github.com/JimWen/secfabric/internal/executor/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestR26AllITSMCreateRejectionsDoNotCompensate(t *testing.T) {
	paths, err := filepath.Glob("../../packages/itsm/*")
	require.NoError(t, err)
	require.Len(t, paths, 7)
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			p, report := pkgspec.Load(path)
			require.Empty(t, report.Errors, report.String())
			var fixture pkgspec.TestCase
			for _, c := range p.Cases {
				if c.Capability == "ticket.create" && c.Expect.Success {
					fixture = c
					break
				}
			}
			require.NotEmpty(t, fixture.Name)
			create := -1
			for i, rule := range fixture.Mock {
				if rule.Match.Method == "POST" && !strings.Contains(rule.Match.Path, "/token") {
					create = i
					break
				}
			}
			require.GreaterOrEqual(t, create, 0)
			rules := append([]pkgspec.MockRule{}, fixture.Mock[:create+1]...)
			rules[create].Respond = pkgspec.MockResponse{Status: 400, Body: map[string]any{"error": "synthetic create rejection"}}
			server := wiremock.New(rules)
			defer server.Close()
			config := maps.Clone(fixture.Config)
			config["base_url"] = server.URL
			p.Connector.HTTP.BaseURL = server.URL
			e := executor.New(executor.Options{})
			defer e.Close()
			state, err := runner.New(e).Apply(context.Background(), executor.Device{ID: t.Name(), PackageRef: p, Config: config, Secret: fixture.Secret}, "ticket.create", fixture.Input, nil)
			require.Error(t, err)
			require.Equal(t, "failed", state.Status)
			require.False(t, state.Drift)
			require.False(t, state.Applied)
			require.Empty(t, state.RollbackSteps)
			require.NoError(t, server.Verify())
			require.Len(t, server.Requests(), create+1)
		})
	}
}
