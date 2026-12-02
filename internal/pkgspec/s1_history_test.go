package pkgspec

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

type s1Rewrite struct {
	OldPath, NewPath, OldName, NewName, OldVersion, NewVersion string
	Operations, Cases                                          map[string]string
}

type s1VersionRecord struct {
	Name, Version, Digest string
}

func s1Rewrites(t *testing.T) map[string]s1Rewrite {
	t.Helper()
	var mapping struct{ Packages []s1Rewrite }
	readS1JSON(t, "../../docs/conversion/s1-qianxin-etc-mapping.json", &mapping)
	require.Len(t, mapping.Packages, 13)
	byPath := map[string]s1Rewrite{}
	for _, rewrite := range mapping.Packages {
		byPath["packages/"+rewrite.OldPath] = rewrite
	}
	return byPath
}

// S1 intentionally rewrites ten R15 packages. Their pre/post-flattening version
// records remain immutable; the other eleven packages still use every original
// R15 byte assertion. The historical hash fixture is never refreshed to S1 bytes.
func assertS1HistoryAndRewrite(t *testing.T, before r15Snapshot, rewrite s1Rewrite) {
	t.Helper()
	var history, records []s1VersionRecord
	readS1JSON(t, "testdata/s1-version-history.json", &history)
	readS1JSON(t, "../../packages/versions.lock", &records)
	require.Len(t, history, 20)
	locked := map[string]string{}
	for _, record := range records {
		locked[record.Name+"@"+record.Version] = record.Digest
	}
	for _, record := range history {
		require.Equal(t, record.Digest, locked[record.Name+"@"+record.Version], "historical version is still readable with its original digest")
	}
	require.Equal(t, before.Name, rewrite.OldName)
	require.NotEmpty(t, locked[before.Name+"@"+before.Version])
	require.NotEmpty(t, locked[rewrite.OldName+"@"+rewrite.OldVersion])
	root := filepath.Join("../../packages", rewrite.NewPath)
	require.NoDirExists(t, filepath.Join(root, "upstream"))
	p, report := Load(root)
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, rewrite.NewName, p.Metadata.Name)
	require.NotEmpty(t, locked[rewrite.NewName+"@"+rewrite.NewVersion], "original S1 release remains locked")
	// R15c continues the predecessor release sequence without rewriting S1's mapping.
	releases := map[string]string{
		"qianxin-ngsoc-v4-15-1": "1.0.7", "chaitin-dongjian-v2-8": "1.0.7",
		"qianxin-skyeye-v4-0-14-0-sp2": "1.0.6", "huorong-edr-v1-0": "1.0.9",
		"qihoo360-firewall-v5-5": "1.0.6", "qihoo360-waf-v5-5": "1.0.6",
		"qianxin-secgate3600-v3-6-6-0": "1.0.8", "chaitin-muyun-v3": "1.0.6",
		"chaitin-safeline-v1-0-0": "1.0.9", "huaweicloud-waf": "1.0.7",
	}
	version := rewrite.NewVersion
	if released, ok := releases[rewrite.NewName]; ok {
		version = released
	}
	packagehistory.RequireCurrent(t, p.Metadata.Name, p.Metadata.Version, p.Digest, version)
	require.Equal(t, p.Digest, locked[p.Metadata.Name+"@"+p.Metadata.Version])
	require.NotEqual(t, locked[rewrite.OldName+"@"+rewrite.OldVersion], p.Digest, "S1 is an explicit new release, not the R15 mechanical flattening")
	require.NotEqual(t, before.Files["README.md"], fmt.Sprintf("%x", sha256.Sum256(p.Files["README.md"])), "S1 independently rewrites package prose")
	caseCount, bindingCount := before.Cases, before.Bindings
	if rewrite.NewName == "qianxin-secgate3600-v3-6-6-0" {
		caseCount += 11 // Three address cases, six policy cases, pagination and health regressions.
		bindingCount++  // The shared session adds the original B2 health binding.
	}
	require.GreaterOrEqual(t, len(p.Operations), before.Operations)
	require.GreaterOrEqual(t, len(p.Cases), caseCount)
	require.GreaterOrEqual(t, len(p.Datasets), before.Datasets)
	require.GreaterOrEqual(t, len(p.Bindings), bindingCount)
	for oldID, newID := range rewrite.Operations {
		_, ok := p.Operation(newID)
		require.True(t, ok, "%s -> %s", oldID, newID)
	}
	cases := map[string]bool{}
	for _, c := range p.Cases {
		cases[c.Name] = true
	}
	require.Len(t, rewrite.Cases, before.Cases)
	for oldName, newName := range rewrite.Cases {
		require.True(t, cases[newName], "%s -> %s", oldName, newName)
	}
	require.NotContains(t, string(p.Files["NOTICE"]), "flocks")
	license, err := os.ReadFile("../../LICENSE")
	require.NoError(t, err)
	require.Equal(t, license, p.Files["LICENSE"])
}

func readS1JSON(t *testing.T, path string, result any) {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, result))
}
