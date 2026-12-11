package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

type lockedPackage struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

func catalogFixture(t *testing.T) map[string][]byte {
	t.Helper()
	p, report := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, report.Errors, report.String())
	t.Chdir(t.TempDir())
	for k, v := range p.Files {
		p.Files[k] = bytes.ReplaceAll(v, []byte("\r\n"), []byte("\n"))
	}
	p.Files["package.yaml"] = bytes.Replace(p.Files["package.yaml"], []byte("version: "+p.Metadata.Version), []byte("version: 1.0.0"), 1)
	writePackage(t, "demo-firewall", p.Files)
	return p.Files
}

func writePackage(t *testing.T, name string, files map[string][]byte) {
	t.Helper()
	for file, data := range files {
		path := filepath.Join("packages/demo", name, file)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
		require.NoError(t, os.WriteFile(path, data, 0600))
	}
}

func readCatalogFile(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("packages", name))
	require.NoError(t, err)
	return raw
}

func readLock(t *testing.T) []lockedPackage {
	t.Helper()
	var records []lockedPackage
	require.NoError(t, json.Unmarshal(readCatalogFile(t, "versions.lock"), &records))
	return records
}

func TestCatalogVersionLockRejectsChangedContentWithoutWriting(t *testing.T) {
	files := catalogFixture(t)
	require.NoError(t, run(false))
	lock, archive := readCatalogFile(t, "versions.lock"), readCatalogFile(t, "catalog.zip")
	files["README.md"] = append(files["README.md"], []byte("\nChanged documentation.\n")...)
	writePackage(t, "demo-firewall", files)
	for _, check := range []bool{false, true} {
		err := run(check)
		require.ErrorContains(t, err, "demo-firewall@1.0.0")
		require.ErrorContains(t, err, "increment the package version")
		require.Equal(t, lock, readCatalogFile(t, "versions.lock"))
		require.Equal(t, archive, readCatalogFile(t, "catalog.zip"))
	}
}

func TestCatalogVersionLockUpgradeNewAndDeletedPackages(t *testing.T) {
	files := catalogFixture(t)
	require.NoError(t, run(false))
	initial := readLock(t)
	require.Len(t, initial, 1)
	files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: 1.0.0"), []byte("version: 1.0.1"), 1)
	files["README.md"] = []byte("Changed content with a new version.")
	writePackage(t, "demo-firewall", files)
	require.ErrorContains(t, run(true), "versions.lock has drift")
	require.Equal(t, initial, readLock(t), "check mode never accepts a new record")
	require.NoError(t, run(false))
	upgraded := readLock(t)
	require.Len(t, upgraded, 2)
	require.Contains(t, upgraded, initial[0])
	files["package.yaml"] = bytes.ReplaceAll(files["package.yaml"], []byte("demo-firewall"), []byte("new-firewall"))
	files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: 1.0.1"), []byte("version: 1.0.0"), 1)
	writePackage(t, "new-firewall", files)
	require.NoError(t, run(false))
	all := readLock(t)
	require.Len(t, all, 3)
	require.NoError(t, os.RemoveAll("packages/demo/demo-firewall"))
	require.NoError(t, run(false))
	require.Equal(t, all, readLock(t), "deleted packages retain all published identities")
	require.NoError(t, run(true))
	lock := readCatalogFile(t, "versions.lock")
	require.NoError(t, run(false))
	require.Equal(t, lock, readCatalogFile(t, "versions.lock"), "generation is deterministic")
	files["package.yaml"] = bytes.ReplaceAll(files["package.yaml"], []byte("new-firewall"), []byte("demo-firewall"))
	writePackage(t, "demo-firewall", files)
	require.ErrorContains(t, run(false), "increment the package version")
	require.Equal(t, all, readLock(t), "a deleted name/version cannot be reused with changed content")
}

func TestCatalogVersionLockUsesFlattenedImportDigest(t *testing.T) {
	files := catalogFixture(t)
	// An overridden upstream document must not affect the installed content hash.
	writePackage(t, "demo-firewall", map[string][]byte{"upstream/README.md": []byte("Source layer")})
	require.NoError(t, run(false))
	p, report := pkgspec.Load("packages/demo/demo-firewall")
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, []lockedPackage{{p.Metadata.Name, p.Metadata.Version, p.Digest}}, readLock(t))
	require.NoError(t, pkgspec.Pack("packages/demo/demo-firewall", "package.sfpkg"))
	packed, report := pkgspec.Load("package.sfpkg")
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, p.Digest, packed.Digest)
	writePackage(t, "demo-firewall", map[string][]byte{"upstream/README.md": []byte("Source layer changed")})
	require.NoError(t, run(false), "overridden source bytes are not installed")
	require.Equal(t, p.Digest, readLock(t)[0].Digest)
	files["README.md"] = []byte("Installed README changed")
	writePackage(t, "demo-firewall", files)
	require.ErrorContains(t, run(false), "increment the package version")
}

func TestCatalogVersionLockRejectsInvalidHistory(t *testing.T) {
	for _, history := range []string{"not JSON", "null", `[{"name":"demo-firewall","version":"bad","digest":"bad"}]`} {
		t.Run(history, func(t *testing.T) {
			catalogFixture(t)
			require.NoError(t, os.WriteFile("packages/versions.lock", []byte(history), 0600))
			require.ErrorContains(t, run(false), "versions.lock")
			require.Equal(t, history, string(readCatalogFile(t, "versions.lock")))
			require.NoFileExists(t, "packages/catalog.zip")
		})
	}
}

func TestCatalogVersionLockRejectsDuplicateHistoryAndDowngrade(t *testing.T) {
	files := catalogFixture(t)
	require.NoError(t, run(false))
	initial := readCatalogFile(t, "versions.lock")
	duplicate, err := json.Marshal(append(readLock(t), readLock(t)...))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile("packages/versions.lock", duplicate, 0600))
	require.ErrorContains(t, run(false), "duplicate record")
	require.Equal(t, duplicate, readCatalogFile(t, "versions.lock"))
	require.NoError(t, os.WriteFile("packages/versions.lock", initial, 0600))
	files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: 1.0.0"), []byte("version: 0.9.0"), 1)
	writePackage(t, "demo-firewall", files)
	require.ErrorContains(t, run(false), "must be newer than 1.0.0")
	require.Equal(t, initial, readCatalogFile(t, "versions.lock"))
	require.NoError(t, os.RemoveAll("packages/demo/demo-firewall"))
	require.ErrorContains(t, run(false), "no catalog packages found")
	require.Equal(t, initial, readCatalogFile(t, "versions.lock"), "removing the last package cannot erase history")
}

func TestCatalogBundleVersionsAndArchiveHaveNoDrift(t *testing.T) {
	t.Chdir("../..")
	require.NoError(t, run(true), "run make catalog after incrementing changed package versions")
}
