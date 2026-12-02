package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParityWorkspaceUsesTMPDIR(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMPDIR", root)
	work, err := parityWorkspace()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(work)) })
	require.Equal(t, root, filepath.Dir(work))
	require.DirExists(t, work)
	t.Setenv("TMPDIR", filepath.Join(root, "missing"))
	_, err = parityWorkspace()
	require.Error(t, err, "invalid isolation root must fail, never fall back to /tmp")
}
