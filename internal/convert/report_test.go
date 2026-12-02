package convert

import (
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func TestDevelopmentReportLocationResolvesSymlinks(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "checkout")
	require.NoError(t, os.MkdirAll(filepath.Join(repo, ".git"), 0700))
	require.NoError(t, os.MkdirAll(filepath.Join(repo, "packages"), 0700))
	require.NoError(t, os.MkdirAll(filepath.Join(repo, "docs", "conversion"), 0700))
	alias := filepath.Join(root, "alias")
	require.NoError(t, os.Symlink(filepath.Join(repo, "packages"), alias))
	out := filepath.Join(root, "out")
	for _, bad := range []string{filepath.Join(out, "report.json"), filepath.Join(alias, "report.json"), filepath.Join(repo, "docs", "other.json")} {
		_, err := ReportPath(bad, out)
		require.Error(t, err)
	}
	for _, good := range []string{filepath.Join(root, "report.json"), filepath.Join(repo, "docs", "conversion", "report.json")} {
		got, err := ReportPath(good, out)
		require.NoError(t, err)
		parent, err := filepath.EvalSymlinks(filepath.Dir(good))
		require.NoError(t, err)
		require.Equal(t, filepath.Join(parent, filepath.Base(good)), got)
	}
}
