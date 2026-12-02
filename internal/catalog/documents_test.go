package catalog_test

import (
	"encoding/json"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestR12bRawPackagesRemainVisibleWithoutMigrationTags(t *testing.T) {
	for _, path := range []string{"hids/chaitin-muyun-v3", "vuln/chaitin-dongjian-v2-8", "firewall/qihoo360-firewall-v5-5", "waf/qihoo360-waf-v5-5"} {
		p, report := pkgspec.Load(filepath.Join("../../packages", path))
		require.Empty(t, report.Errors)
		require.NotContains(t, p.Catalog.Tags, "deferred")
		historical, historicalReport := pkgspec.FromFiles(packagehistory.Files(t, path))
		require.Empty(t, historicalReport.Errors, historicalReport.String())
		require.Empty(t, historical.Datasets)
		require.Positive(t, pkgspec.Classify(historical).Suggested)
	}
	generated, err := catalog.GeneratedFiles()
	require.NoError(t, err)
	require.NotContains(t, string(generated["docs/catalog/packages.md"]), "暂缓；按需再迁移")
}

func TestCatalogGeneratedInventoriesAndDrift(t *testing.T) {
	generated, err := catalog.GeneratedFiles()
	require.NoError(t, err)
	require.Len(t, generated, 6)
	require.Contains(t, string(generated["docs/catalog/vendors.md"]), "不可回滚")
	var entries []catalog.Entry
	require.NoError(t, json.Unmarshal(generated["packages/catalog.json"], &entries))
	manifests, err := filepath.Glob("../../packages/*/*/package.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, manifests)
	want := make([]string, 0, len(manifests))
	for _, manifest := range manifests {
		p, report := pkgspec.Load(filepath.Dir(manifest))
		require.Empty(t, report.Errors, manifest)
		want = append(want, p.Metadata.Name)
	}
	got := make([]string, 0, len(entries))
	for _, entry := range entries {
		got = append(got, entry.ID)
	}
	require.ElementsMatch(t, want, got, "generated catalog must include every installable source package exactly once")
	require.Contains(t, string(generated["docs/catalog/packages.md"]), "qihoo360-waf-v5-5")
	require.Contains(t, string(generated["docs/catalog/datasets.md"]), "event_time")
	require.Contains(t, string(generated["docs/catalog/capabilities.md"]), "blocklist.read")
	require.Contains(t, string(generated["docs/catalog/mocks.md"]), "session")
	for name, data := range generated {
		actual, err := os.ReadFile(filepath.Join("../..", name))
		require.NoError(t, err, "run make catalog")
		require.Equal(t, string(data), string(actual), "%s: run make catalog", name)
	}
}
