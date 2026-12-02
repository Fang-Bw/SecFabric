package cmd

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"path/filepath"
	"testing"
)

func TestPackageCommands(t *testing.T) {
	source := "../packages/demo/demo-firewall"
	out, err := execute(t, "", "pkg", "validate", source, "--json")
	require.NoError(t, err)
	var report map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	require.Empty(t, report["errors"])
	out, err = execute(t, "", "pkg", "test", source, "--json")
	require.NoError(t, err)
	var results map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &results))
	require.Equal(t, true, results["success"])
	out, err = execute(t, "", "pkg", "test", source)
	require.NoError(t, err)
	require.NotContains(t, out, "SKIPPED")
	require.Contains(t, out, "block capability")
	require.Contains(t, out, "PASS")
	out, err = execute(t, "", "pkg", "test", source, "--case", "system info")
	require.NoError(t, err)
	require.Contains(t, out, "system info")
	require.NotContains(t, out, "block IP")
	_, err = execute(t, "", "pkg", "test", source, "--case", "missing")
	require.Error(t, err)
	dest := filepath.Join(t.TempDir(), "demo.sfpkg")
	_, err = execute(t, "", "pkg", "pack", source, "-o", dest)
	require.NoError(t, err)
	_, err = execute(t, "", "pkg", "test", dest)
	require.NoError(t, err)
	out, err = execute(t, "", "pkg", "validate", t.TempDir(), "--json")
	require.Error(t, err)
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	require.NotEmpty(t, report["errors"])
}

func TestPackageImportCommandPersistsAndIsIdempotent(t *testing.T) {
	config, _ := cliConfig(t)
	for i := 0; i < 2; i++ {
		out, err := execute(t, "", "pkg", "import", "../packages/demo/demo-firewall", "--config", config)
		require.NoError(t, err)
		require.Contains(t, out, "demo-firewall")
		require.Contains(t, out, "1.0.5")
	}
}
