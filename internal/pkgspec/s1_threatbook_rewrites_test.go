package pkgspec

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type s1HistoricalVersion struct {
	Name, Version, Digest string
}

type s1IntentionalRewrite struct {
	Path, Name, Version, Digest           string
	HistoricalVersions                    []s1HistoricalVersion
	Files                                 map[string]string
	Operations, Cases, Datasets, Bindings int
}

func s1ThreatBookRewrites(t *testing.T) map[string]s1IntentionalRewrite {
	t.Helper()
	raw, err := os.ReadFile("testdata/s1-threatbook-rewrites.json")
	require.NoError(t, err)
	var rewrites map[string]s1IntentionalRewrite
	require.NoError(t, json.Unmarshal(raw, &rewrites))
	require.Len(t, rewrites, 4, "only S1's four intentionally rewritten R15 packages")
	return rewrites
}

// R15's original hashes stay frozen. Each deliberate S1 rewrite has its own
// exact file inventory, while both pre-flattening and flattened versions retain
// their original immutable digest records.
func assertS1ThreatBookRewrite(t *testing.T, before r15StandardRecord, rewrite s1IntentionalRewrite) {
	t.Helper()
	if strings.HasPrefix(rewrite.Name, "threatbook-onesig-") {
		require.Len(t, rewrite.HistoricalVersions, 4, "R16a retains R15c; R15c also preserves the original S1 release")
		require.Equal(t, rewrite.Name, rewrite.HistoricalVersions[2].Name)
		require.Equal(t, "1.0.2", rewrite.HistoricalVersions[2].Version)
		require.Equal(t, "1.0.10", rewrite.Version)
		require.Equal(t, "1.0.9", rewrite.HistoricalVersions[3].Version)
	} else {
		require.Len(t, rewrite.HistoricalVersions, 3)
	}
	require.Equal(t, before.Name, rewrite.HistoricalVersions[0].Name)
	require.Equal(t, before.Version, rewrite.HistoricalVersions[0].Version)
	require.Equal(t, before.Name, rewrite.HistoricalVersions[1].Name)
	root := filepath.Join("../..", rewrite.Path)
	require.NoDirExists(t, filepath.Join(root, "upstream"))
	p, report := Load(root)
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, rewrite.Name, p.Metadata.Name)
	packagehistory.RequireCurrent(t, p.Metadata.Name, p.Metadata.Version, p.Digest, rewrite.Version)
	historical := historicalPackage(t, rewrite.Path)
	require.Equal(t, rewrite.Version, historical.Metadata.Version)
	require.Equal(t, rewrite.Digest, historical.Digest)
	require.Equal(t, rewrite.Files, s1PackageFileHashes(packagehistory.Files(t, rewrite.Path)))
	require.GreaterOrEqual(t, len(p.Operations), rewrite.Operations)
	require.GreaterOrEqual(t, len(p.Cases), rewrite.Cases)
	require.Equal(t, before.Cases, rewrite.Cases, "all pre-S1 cases remain covered")
	require.GreaterOrEqual(t, len(p.Datasets), before.Datasets)
	require.GreaterOrEqual(t, len(p.Bindings), before.Bindings)
	require.Equal(t, before.Datasets, rewrite.Datasets)
	require.Equal(t, before.Bindings, rewrite.Bindings)
	license, err := os.ReadFile("../../LICENSE")
	require.NoError(t, err)
	require.Equal(t, license, p.Files["LICENSE"])
	require.NotContains(t, string(p.Files["NOTICE"]), "flocks")
	assertS1VersionHistory(t, rewrite)
}

func assertS1VersionHistory(t *testing.T, rewrite s1IntentionalRewrite) {
	t.Helper()
	raw, err := os.ReadFile("../../packages/versions.lock")
	require.NoError(t, err)
	var versions []s1HistoricalVersion
	require.NoError(t, json.Unmarshal(raw, &versions))
	for _, previous := range rewrite.HistoricalVersions {
		require.Contains(t, versions, previous, "historical identity and digest must remain readable")
		require.NotEqual(t, previous.Digest, rewrite.Digest, "S1 is an explicit new revision")
		require.False(t, previous.Name == rewrite.Name && previous.Version == rewrite.Version)
	}
	require.Contains(t, versions, s1HistoricalVersion{rewrite.Name, rewrite.Version, rewrite.Digest})
}

func s1PackageFileHashes(files map[string][]byte) map[string]string {
	hashes := map[string]string{}
	for name, data := range files {
		hashes[name] = fmt.Sprintf("%x", sha256.Sum256(data))
	}
	return hashes
}
