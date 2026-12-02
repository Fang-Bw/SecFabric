package main

import (
	"context"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func TestRunRequiresExemptionRegistryBeforePublishing(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join(t.TempDir(), "report")
	err := run(context.Background(), dir, false)
	require.ErrorContains(t, err, "mock-coverage-exemptions.yaml")
	_, err = os.Stat(dir)
	require.True(t, os.IsNotExist(err), "a missing registration must not publish output")
}

func TestCheckDetectsDriftWithoutWriting(t *testing.T) {
	dir := t.TempDir()
	files := map[string][]byte{"mock-coverage.json": []byte("fresh\n"), "mock-coverage.md": []byte("generated\n")}
	require.Error(t, syncFiles(dir, files, true))
	require.NoError(t, syncFiles(dir, files, false))
	require.NoError(t, syncFiles(dir, files, true))
	path := filepath.Join(dir, "mock-coverage.json")
	require.NoError(t, os.WriteFile(path, []byte("stale\n"), 0644))
	require.Error(t, syncFiles(dir, files, true))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "stale\n", string(data))
}

func TestRunChecksRegistryDriftAndStaleEntriesWithoutWriting(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	registry := filepath.Join("docs", "catalog", "mock-coverage-exemptions.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(registry), 0755))
	require.NoError(t, os.WriteFile(registry, []byte("schemaVersion: 1\nentries: []\n"), 0644))
	dir := filepath.Join(root, "output")
	require.NoError(t, run(context.Background(), dir, false))
	original := map[string][]byte{}
	for _, name := range []string{"mock-coverage.json", "mock-coverage.md"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		require.NoError(t, err)
		original[name] = data
	}
	require.NoError(t, os.WriteFile(registry, []byte("# Reviewed again\nschemaVersion: 1\nentries: []\n"), 0644))
	require.ErrorContains(t, run(context.Background(), dir, true), "has drift")
	require.NoError(t, os.WriteFile("evidence.md", []byte("合成证据"), 0644))
	stale := `schemaVersion: 1
entries:
  - package: demo-firewall
    kind: readonly
    id: device.health
    status: gap
    reason: empty_data
    category: initial_state
    rationale: 过期登记；该检查实际已经通过。
    evidence: [evidence.md]
`
	require.NoError(t, os.WriteFile(registry, []byte(stale), 0644))
	require.ErrorContains(t, run(context.Background(), dir, false), "stale exemption demo-firewall/readonly/device.health")
	for name, want := range original {
		actual, err := os.ReadFile(filepath.Join(dir, name))
		require.NoError(t, err)
		require.Equal(t, want, actual)
	}
}
