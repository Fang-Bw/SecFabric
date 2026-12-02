package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReferenceBinRenamePreservesTheExistingSoleLauncher(t *testing.T) {
	dir, err := os.MkdirTemp("", "secfabric-parity-bin-rename-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	require.NoError(t, os.Mkdir(filepath.Join(dir, "bin"), 0700))
	path := filepath.Join(dir, "package.json")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bin", "launcher.js"), []byte("synthetic"), 0600))
	require.NoError(t, os.WriteFile(path, []byte(`{"name":"new-name","bin":{"old-name":"bin/launcher.js"}}`), 0600))
	require.NoError(t, renameReferenceBin(path, BinRename{From: "old-name", To: "new-name"}))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var manifest map[string]any
	require.NoError(t, json.Unmarshal(data, &manifest))
	require.Equal(t, map[string]any{"new-name": "bin/launcher.js"}, manifest["bin"])
	require.NoError(t, renameReferenceBin(path, BinRename{From: "old-name", To: "new-name"}), "idempotent repeated case preparation")
	for _, body := range []string{`{"bin":{"unexpected":"bin/launcher.js"}}`, `{"bin":{"old-name":"bin/launcher.js","second":"bin/launcher.js"}}`} {
		require.NoError(t, os.WriteFile(path, []byte(body), 0600))
		require.Error(t, renameReferenceBin(path, BinRename{From: "old-name", To: "new-name"}))
	}
}

func TestReferenceBinRenameRejectsUnsafeOrMissingLaunchers(t *testing.T) {
	dir, err := os.MkdirTemp("", "secfabric-parity-rename-negative-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	require.NoError(t, os.Mkdir(filepath.Join(dir, "bin"), 0700))
	path := filepath.Join(dir, "package.json")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bin", "launcher.js"), []byte("synthetic"), 0600))
	require.NoError(t, os.Symlink("launcher.js", filepath.Join(dir, "bin", "link.js")))
	for _, target := range []string{"../launcher.js", "/tmp/launcher.js", "bin/../launcher.js", "bin/missing.js", "bin/link.js"} {
		t.Run(target, func(t *testing.T) {
			data, err := json.Marshal(map[string]any{"bin": map[string]any{"old": target}})
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(path, data, 0600))
			require.Error(t, renameReferenceBin(path, BinRename{From: "old", To: "new"}))
		})
	}
	require.Error(t, renameReferenceBin(path, BinRename{From: "../old", To: "new"}))
}
func TestReferenceBinRenamePreparationRecordsEvidenceAndRejectsConflicts(t *testing.T) {
	dir, err := os.MkdirTemp("", "secfabric-parity-rename-evidence-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	service := filepath.Join(dir, "reference", "services", "fixture")
	require.NoError(t, os.MkdirAll(filepath.Join(service, "bin"), 0700))
	require.NoError(t, os.WriteFile(filepath.Join(service, "bin", "launcher.js"), []byte("synthetic"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(service, "package.json"), []byte(`{"bin":{"old":"bin/launcher.js"}}`), 0600))
	cases := []Case{{Reference: Call{Service: "fixture", RuntimeBinRename: &BinRename{From: "old", To: "new"}}}}
	prepared, err := prepareReferenceDependencies(dir, cases)
	require.NoError(t, err)
	require.Equal(t, "new", prepared["fixture"]["bin-rename:old"])
	cases = append(cases, Case{Reference: Call{Service: "fixture", RuntimeBinRename: &BinRename{From: "new", To: "other"}}})
	_, err = prepareReferenceDependencies(dir, cases)
	require.ErrorContains(t, err, "conflicting")
}
