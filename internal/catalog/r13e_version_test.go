package catalog_test

import (
	"encoding/json"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	packagedata "github.com/JimWen/secfabric/packages"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestR13eNinePackagePatchUpgrades(t *testing.T) {
	versions := map[string][2]string{
		"demo/demo-firewall":         {"1.0.3", "1.0.5"},
		"demo/demo-hids":             {"1.0.2", "1.0.4"},
		"demo/demo-intel":            {"1.0.2", "1.0.4"},
		"demo/demo-scanner":          {"1.0.2", "1.0.4"},
		"firewall/dptech-fw-v4-6-10": {"1.0.0", "1.0.2"},
		"hids/qingteng-hids-v3-4":    {"1.0.0", "1.0.3"},
		"hids/qingteng-hids-v5":      {"1.0.0", "1.0.3"},
		"waf/hillstone-waf-v5-5-r12": {"1.0.0", "1.0.2"},
		"waf/nsfocus-waf-v6-0-7":     {"1.0.0", "1.0.2"},
	}
	for path, version := range versions {
		t.Run(path, func(t *testing.T) {
			files, err := packagedata.Files(path)
			require.NoError(t, err)
			current, report := pkgspec.FromFiles(files)
			require.Empty(t, report.Errors, report.String())
			packagehistory.RequireCurrent(t, current.Metadata.Name, current.Metadata.Version, current.Digest, version[1])
			var manifest map[string]any
			require.NoError(t, yaml.Unmarshal(files["package.yaml"], &manifest))
			manifest["metadata"].(map[string]any)["version"] = version[0]
			files["package.yaml"], err = json.Marshal(manifest)
			require.NoError(t, err)
			f := testutil.Setup(t)
			reg := registry.New(f.DB, f.Auth, true)
			old, err := reg.ImportFiles(f.Context, files)
			require.NoError(t, err)
			s := catalog.New(f.DB, reg)
			before, err := s.Get(f.Context, current.Metadata.Name)
			require.NoError(t, err)
			require.True(t, before.CanUpgrade)
			installed, err := s.Install(f.Context, current.Metadata.Name)
			require.NoError(t, err)
			require.NotEqual(t, old.Package.ID, installed.Package.ID)
			require.Equal(t, current.Digest, installed.Package.Digest)
			after, err := s.Get(f.Context, current.Metadata.Name)
			require.NoError(t, err)
			require.Len(t, after.InstalledVersions, 2)
			require.True(t, after.Installed)
			require.False(t, after.CanUpgrade)
		})
	}
}
