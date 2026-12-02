package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPackageClassifyReportsUnclassifiedAndNeverConfirmsSuggestions(t *testing.T) {
	source := t.TempDir()
	files := map[string]string{
		"package.yaml":         "apiVersion: secfabric.io/v1\nkind: Package\nmetadata: {name: classify-test, version: 1.0.0, vendor: test, product: test, license: MIT, source: {kind: native}}\nspec: {engine: '>=0.1.0'}\n",
		"connector.yaml":       "transport: http\nhttp: {baseURL: '${config.base_url}'}\ncredentials: {type: object}\nauth: {type: none}\n",
		"operations/read.yaml": "operations: [{id: config.list, kind: readonly, input: {type: object}, request: {method: GET, path: /config}}]",
		"tests/probe.yaml":     "probe: {operation: config.list, assert: 'true'}",
		"README.md":            "# Example",
	}
	for name, value := range files {
		path := filepath.Join(source, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
		require.NoError(t, os.WriteFile(path, []byte(value), 0600))
	}
	out, err := execute(t, "", "pkg", "classify", source, "--suggest")
	require.NoError(t, err)
	var report struct {
		TotalReadonly int              `json:"totalReadonly"`
		Confirmed     int              `json:"confirmed"`
		Unclassified  []string         `json:"unclassified"`
		Suggestions   []map[string]any `json:"suggestions"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	require.Positive(t, report.TotalReadonly)
	require.Zero(t, report.Confirmed)
	require.Len(t, report.Unclassified, report.TotalReadonly)
	require.Len(t, report.Suggestions, report.TotalReadonly)
	for _, suggestion := range report.Suggestions {
		require.Equal(t, "suggested", suggestion["status"])
	}
	_, err = os.Stat(filepath.Join(source, "interfaces.yaml"))
	require.True(t, os.IsNotExist(err), "classify suggests without rewriting the source")
}
