package flocks

import (
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func referenceDir(t *testing.T, builtin bool) string {
	t.Helper()
	root := os.Getenv("SF_FLOCKS_REFERENCE")
	if root == "" {
		t.Skip("real reference regression: set SF_FLOCKS_REFERENCE to an archive of the pinned commit; synthetic fixtures run without it")
	}
	require.DirExists(t, root, "configured reference must exist; never silently skip invalid configuration")
	path := filepath.Join(root, ".flocks", "flockshub", "plugins", "tools", "device")
	if builtin {
		path = filepath.Join(root, ".flocks", "plugins", "tools", "device")
	}
	require.DirExists(t, path)
	return path
}
