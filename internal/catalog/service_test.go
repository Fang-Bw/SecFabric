package catalog_test

import (
	"bytes"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestBuiltinFirstEnabledStartupAndNoReinstall(t *testing.T) {
	f := testutil.Setup(t)
	reg := registry.New(f.DB, f.Auth, true)
	s := catalog.New(f.DB, reg)
	require.NoError(t, s.Bootstrap(f.Context, false))
	var count int64
	require.NoError(t, f.DB.Model(&model.PackageRecord{}).Count(&count).Error)
	require.Zero(t, count)
	require.NoError(t, s.Bootstrap(f.Context, true))
	require.NoError(t, f.DB.Model(&model.PackageRecord{}).Count(&count).Error)
	entries, err := catalog.Entries()
	require.NoError(t, err)
	builtin := []string{}
	for _, entry := range entries {
		if entry.Tier == "builtin" {
			builtin = append(builtin, entry.Name)
		}
	}
	require.NotEmpty(t, builtin)
	require.EqualValues(t, len(builtin), count)
	var records []model.PackageRecord
	require.NoError(t, f.DB.Find(&records).Error)
	installed := []string{}
	for _, p := range records {
		installed = append(installed, p.Name)
	}
	require.ElementsMatch(t, builtin, installed)
	require.NoError(t, reg.Delete(f.Context, records[0].ID))
	require.NoError(t, s.Bootstrap(f.Context, true))
	require.NoError(t, f.DB.Model(&model.PackageRecord{}).Count(&count).Error)
	require.EqualValues(t, len(builtin)-1, count, "restart respects an explicitly deleted builtin")
}
func TestCatalogUpgradeRetainsOldVersionAndImportsCurrent(t *testing.T) {
	f := testutil.Setup(t)
	reg := registry.New(f.DB, f.Auth, true)
	s := catalog.New(f.DB, reg)
	path := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.ReplaceAll(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 1.0.2"))
	})
	old, err := reg.Import(f.Context, path)
	require.NoError(t, err)
	before, err := s.Get(f.Context, "demo-firewall")
	require.NoError(t, err)
	require.True(t, before.CanUpgrade)
	require.False(t, before.Installed)
	upgraded, err := s.Install(f.Context, "demo-firewall")
	require.NoError(t, err)
	require.NotEqual(t, old.Package.ID, upgraded.Package.ID)
	after, err := s.Get(f.Context, "demo-firewall")
	require.NoError(t, err)
	require.True(t, after.Installed)
	require.False(t, after.CanUpgrade)
	require.Len(t, after.InstalledVersions, 2)
}

func TestCatalogMergedIdentityOffersUpgradeFromConvertedPackage(t *testing.T) {
	f := testutil.Setup(t)
	reg := registry.New(f.DB, f.Auth, true)
	s := catalog.New(f.DB, reg)
	path := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.ReplaceAll(files["package.yaml"], []byte("name: demo-firewall"), []byte("name: chaitin-safeline-waf-v1-0-0"))
		// The original converted manifest used 1.0.0; do not lower it to make upgrades pass.
		files["package.yaml"] = bytes.ReplaceAll(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 1.0.0"))
	})
	previous, err := reg.Import(f.Context, path)
	require.NoError(t, err)
	before, err := s.Get(f.Context, "chaitin-safeline-v1-0-0")
	require.NoError(t, err)
	require.True(t, before.CanUpgrade, "merged catalog should recognize installed converted predecessor")
	require.Len(t, before.InstalledVersions, 1)
	require.Equal(t, previous.Package.ID, before.InstalledVersions[0].ID)
	current, err := s.Install(f.Context, "chaitin-safeline-v1-0-0")
	require.NoError(t, err)
	require.NotEqual(t, previous.Package.ID, current.Package.ID)
	after, err := s.Get(f.Context, "chaitin-safeline-v1-0-0")
	require.NoError(t, err)
	require.True(t, after.Installed)
	require.False(t, after.CanUpgrade)
	require.Len(t, after.InstalledVersions, 2)
}
