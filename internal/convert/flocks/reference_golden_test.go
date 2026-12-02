package flocks

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/stretchr/testify/require"
	"os"
	"testing"
)

var updateReferenceHashes = flag.Bool("update-reference-hashes", false, "Update hashes of independently generated standard package files; requires SF_FLOCKS_REFERENCE")

func compareReferenceHashes(t *testing.T, source string, files map[string][]byte) {
	t.Helper()
	const path = "testdata/reference-hashes.json"
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var all map[string]map[string]string
	require.NoError(t, json.Unmarshal(data, &all))
	actual := map[string]string{}
	for name, data := range files {
		actual[name] = fmt.Sprintf("%x", sha256.Sum256(data))
	}
	if *updateReferenceHashes {
		all[source] = actual
		data, err = json.MarshalIndent(all, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, append(data, '\n'), 0644))
	}
	require.Equal(t, all[source], actual, "whole-file hashes of the standard package; no reference source text stored")
}
