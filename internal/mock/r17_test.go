package mock

import (
	"context"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"testing"
)

func TestR17QingtengDemoConfigEnablesDeclaredDatasets(t *testing.T) {
	for _, tc := range []struct{ id, dataset string }{{"hids/qingteng-hids-v3-4", "baseline-results"}, {"hids/qingteng-hids-v5", "asset-account"}} {
		t.Run(tc.id, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/" + tc.id)
			require.Empty(t, validation.Errors)
			var spec *DemoDeviceSpec
			for _, definition := range List() {
				if definition.ID == tc.id {
					spec = definition.Demo
				}
			}
			require.NotNil(t, spec)
			h, err := New(tc.id, Options{Seed: 42, Credential: "fake-r17-demo-credential"})
			require.NoError(t, err)
			server := httptest.NewServer(h)
			defer server.Close()
			config, secrets := spec.Credentials(p, server.URL, "fake-r17-demo-credential")
			d, ok := p.Dataset(tc.dataset)
			require.True(t, ok)
			require.Empty(t, d.MissingConfig(config), "demo must supply the registered mock's dataset prerequisites")
			e := executor.New(executor.Options{ReadOnly: true})
			defer e.Close()
			result, err := e.Invoke(context.Background(), executor.Device{ID: t.Name(), PackageRef: p, Config: config, Secret: secrets}, d.Operation, nil, executor.WithLimit(10))
			require.NoError(t, err)
			require.NotEmpty(t, result.Items)
			for _, raw := range result.Items {
				_, err = d.Normalize(context.Background(), raw)
				require.NoError(t, err)
			}
		})
	}
}
