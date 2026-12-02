package pkgspec_test

import (
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func TestRollbackIDsCannotShadowApplyContext(t *testing.T) {
	p, report := pkgspec.Load(testutil.PackagePath(t))
	require.Empty(t, report.Errors)
	dir := t.TempDir()
	for name, data := range p.Files {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0700))
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), data, 0600))
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "capabilities.yaml"), []byte("bindings:\n- capability: network.block_ip\n  steps: [{id: same, operation: blocklist.add}]\n  rollback: [{id: same, operation: blocklist.remove}]\n"), 0600))
	_, report = pkgspec.Load(dir)
	require.Contains(t, report.String(), "bindings[0].rollback[0].id")
}
