package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPackageDebugOpAndCaptureCommands(t *testing.T) {
	firewallPkg := "../packages/demo/demo-firewall"
	dorisPkg := "../packages/siem/apache-doris"

	// 1. debug-op HTTP mock case
	out, err := execute(t, "", "pkg", "debug-op", firewallPkg, "--op", "system.info", "--mock-case", "system info", "--json")
	require.NoError(t, err)
	var dbg map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &dbg))
	require.Equal(t, "system.info", dbg["operation"])
	require.EqualValues(t, 200, dbg["status"])
	require.NotNil(t, dbg["data"])

	// 2. debug-op SQL mock case + dataset normalization preview
	out, err = execute(t, "", "pkg", "debug-op", dorisPkg,
		"--op", "event.logs.query",
		"--mock-case", "dataset_doris_events_pushdown",
		"--dataset", "doris-events",
		"--input", `{"start_time":"2026-10-08 11:00:00","end_time":"2026-10-08 12:00:00"}`,
		"--json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal([]byte(out), &dbg))
	require.Equal(t, "event.logs.query", dbg["operation"])
	require.EqualValues(t, 1, dbg["itemsCount"])
	normalizedRows := dbg["normalizedRows"].([]any)
	require.Len(t, normalizedRows, 1)
	require.Equal(t, "bash", normalizedRows[0].(map[string]any)["pname"])

	// 3. Rejects mutation operations strictly
	_, err = execute(t, "", "pkg", "debug-op", firewallPkg, "--op", "blocklist.add", "--mock-case", "block IP")
	require.Error(t, err)
	require.Contains(t, err.Error(), "readonly")

	// 4. capture prints sanitized offline YAML case and supports --write on temp package copy
	tmpPkg := filepath.Join(t.TempDir(), "apache-doris-copy")
	require.NoError(t, copyDirForTest(dorisPkg, tmpPkg))

	yamlOut, err := execute(t, "", "pkg", "capture", tmpPkg,
		"--op", "event.logs.query",
		"--case-name", "events_smoke",
		"--mock-case", "dataset_doris_events_pushdown",
		"--dataset", "doris-events",
		"--input", `{"start_time":"2026-10-08 11:00:00","end_time":"2026-10-08 12:00:00"}`,
		"--write")
	require.NoError(t, err)
	require.Contains(t, yamlOut, "events_smoke")
	require.Contains(t, yamlOut, "dataset: doris-events")

	writtenPath := filepath.Join(tmpPkg, "tests", "cases", "captured_events_smoke.yaml")
	rawWritten, err := os.ReadFile(writtenPath)
	require.NoError(t, err)
	require.Equal(t, yamlOut, string(rawWritten))
}

func copyDirForTest(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
}
