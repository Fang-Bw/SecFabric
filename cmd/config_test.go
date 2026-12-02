package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReleaseConfigLookupOutsideCheckout(t *testing.T) {
	bundle := t.TempDir()
	config := filepath.Join(bundle, "secfabric.yaml")
	require.NoError(t, os.WriteFile(config, []byte("Name: release-test\n"), 0600))
	t.Chdir(t.TempDir())
	path := resolveConfigPath(defaultConfig, false, filepath.Join(bundle, "secfabric"))
	require.Equal(t, config, path)
	require.Equal(t, "explicit.yaml", resolveConfigPath("explicit.yaml", true, filepath.Join(bundle, "secfabric")))
}
