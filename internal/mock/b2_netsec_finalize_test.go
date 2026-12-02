package mock_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

var b2R13gPackages = map[string]int{
	"firewall/ruijie-behavior-firewall-v2-3-2-t0": 38,
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestB2R13gPackagesAndOfflineEvidence(t *testing.T) {
	for name, count := range b2R13gPackages {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", name))
			require.Empty(t, report.Errors, report.String())
			require.GreaterOrEqual(t, len(p.Operations), count)
			require.GreaterOrEqual(t, len(p.Interfaces), count)
			for _, entry := range p.Interfaces {
				require.Equal(t, "confirmed", entry.Status)
			}
			results := pkgtest.Run(context.Background(), p, "")
			require.NotEmpty(t, results.Cases)
			for _, c := range results.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

func TestB2RuijieSignedWireAndSecretRejection(t *testing.T) {
	e, d := b2Device(t, "firewall/ruijie-behavior-firewall-v2-3-2-t0")
	d.Config["app_id"] = "fake-b2-app-id"
	d.Secret["signing_secret"] = "fake-b2-test-secret"
	_, err := e.Invoke(context.Background(), d, "list.safe_policies", map[string]any{"payload": map[string]any{"name": "a b&<>"}})
	require.NoError(t, err)
	d.ID += "-bad-key"
	d.Secret["signing_secret"] = "fake-wrong-key"
	_, err = e.Invoke(context.Background(), d, "list.safe_policies", map[string]any{"payload": map[string]any{}})
	require.Error(t, err)
}

func TestB2DemoSpecificationsAndProbes(t *testing.T) {
	definitions := map[string]mock.Definition{}
	for _, d := range mock.List() {
		definitions[d.ID] = d
	}
	names := map[string]bool{}
	for name := range b2Packages {
		names[name] = true
	}
	for name := range b2R13gPackages {
		names[name] = true
	}
	for name := range names {
		t.Run(name, func(t *testing.T) {
			demo := definitions[name].Demo
			if name == "firewall/fortinet-fw" {
				require.Nil(t, demo, "named-group probe requires an existing group")
				return
			}
			require.NotNil(t, demo)
			require.True(t, demo.Probe)
			site := "b2-netsec-demo"
			if name == "firewall/qianxin-secgate3600-v3-6-6-0" {
				site = "vendor-demo"
			}
			require.Equal(t, site, demo.Labels["site"])
			e, device := b2Device(t, name)
			address := device.Config["base_url"].(string)
			device.Config, device.Secret = demo.Credentials(device.PackageRef, address, "fake-b2-test-secret")
			require.NotEmpty(t, demo.Name(device.PackageRef))
			_, err := e.Invoke(context.Background(), device, device.PackageRef.Probe.Operation, device.PackageRef.Probe.Input)
			require.NoError(t, err)
		})
	}
}
