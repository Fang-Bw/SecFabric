package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReferencePreparationOnlyAddsDeclaredMissingDependencies(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "reference", "services", "fixture")
	require.NoError(t, os.MkdirAll(dir, 0700))
	manifest := filepath.Join(dir, "package.json")
	require.NoError(t, os.WriteFile(manifest, []byte(`{"name":"fixture","dependencies":{"existing":"1.0.0"}}`), 0600))
	cases := []Case{{Reference: Call{Service: "fixture", RuntimeDependencies: map[string]string{"runtime-helper": "1.2.3"}}}}
	prepared, err := prepareReferenceDependencies(root, cases)
	require.NoError(t, err)
	require.Equal(t, "1.2.3", prepared["fixture"]["runtime-helper"])
	data, err := os.ReadFile(manifest)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(data, &decoded))
	require.Equal(t, "1.2.3", decoded["dependencies"].(map[string]any)["runtime-helper"])
	require.Equal(t, "1.0.0", decoded["dependencies"].(map[string]any)["existing"])
	cases[0].Reference.RuntimeDependencies = map[string]string{"existing": "2.0.0"}
	_, err = prepareReferenceDependencies(root, cases)
	require.Error(t, err, "cannot silently override reference dependency versions")
}
