package mock_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

// The batch contract is open to other vendors; only this batch's service set is required.
func b5ObservePackages(t *testing.T) map[string]string {
	t.Helper()
	services := strings.Fields(`wazuh__siem elastic__elasticsearch_7-10-0 elastic__kibana_7-10-0 elastic__kibana_7-17-26 prometheus__alertmanager_0-27-0 prometheus__prometheus_3-0-1 ailpha__platform chaitin__cosmos openobserve__openobserve_v0-15-1 apache__apisix_3-17 api7__enterprise_v3-10-2 kubernetes__kubernetes_api openinfra__openstack-yoga_2022-1 huawei__ccm huawei__dns tencent__ssl ctyun__accessone hermes__gateway`)
	manifests, err := filepath.Glob("../../packages/*/*/package.yaml")
	require.NoError(t, err)
	paths := map[string]string{}
	for _, name := range manifests {
		raw, readErr := os.ReadFile(name)
		require.NoError(t, readErr)
		var manifest pkgspec.Package
		require.NoError(t, yaml.Unmarshal(raw, &manifest))
		for _, service := range services {
			if strings.HasSuffix(strings.SplitN(manifest.Metadata.Source.Ref, "#", 2)[0], ":services/"+service) {
				require.Empty(t, paths[service], "duplicate source service %s", service)
				paths[service] = filepath.Dir(name)
			}
		}
	}
	for _, service := range services {
		require.NotEmpty(t, paths[service], "batch service has no package: %s", service)
	}
	return paths
}

func TestB5ObservePackagesResolveRegisteredMocks(t *testing.T) {
	paths := b5ObservePackages(t)
	for service := range paths {
		t.Run(service, func(t *testing.T) {
			require.NotEmpty(t, paths[service], "batch service has no package")
			p, report := pkgspec.Load(paths[service])
			require.Empty(t, report.Errors)
			require.NotNil(t, p.Catalog)
			require.Contains(t, p.Catalog.Sources, "octobus")
			require.NotEmpty(t, p.Operations)
			h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-b5-observe-key"})
			require.NoError(t, err, "catalog mock must be constructible")
			require.NotNil(t, h)
			for _, op := range p.Operations {
				require.Contains(t, op.SourceRef, "octobus@fe5f59b:services/"+service+"#")
				require.NotContains(t, op.SourceRef, "<commit>")
			}
			for _, entry := range p.Interfaces {
				require.Equal(t, "confirmed", entry.Status, entry.Operation)
			}
		})
	}
}
