package cmd

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScaffoldCreatesIsolatedTemplatesWithoutOverwriting(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	output, err := execute(t, "", "pkg", "scaffold", "--category", "hids", "--vendor", "fixture", "--product", "agent", "--version", "5.1", "--octobus", "fixture__agent")
	require.NoError(t, err)
	require.Contains(t, output, "packages/hids/fixture-agent-v5-1")
	pkg := filepath.Join(root, "packages/hids/fixture-agent-v5-1")
	for _, name := range []string{"package.yaml", "connector.yaml", "interfaces.yaml", "datasets.yaml", "capabilities.yaml", "operations/main.yaml", "tests/cases/template.yaml", "tests/parity/template.json", "README.md"} {
		require.FileExists(t, filepath.Join(pkg, name))
	}
	manifest, err := os.ReadFile(filepath.Join(pkg, "package.yaml"))
	require.NoError(t, err)
	require.Contains(t, string(manifest), "octobus@<commit>:services/fixture__agent#")
	require.Contains(t, string(manifest), `"verification": "none"`)
	files, err := filepath.Glob(filepath.Join(root, "internal/mock/registry_*.go"))
	require.NoError(t, err)
	require.Len(t, files, 1)
	code, err := os.ReadFile(files[0])
	require.NoError(t, err)
	require.Contains(t, string(code), "func init()")
	_, err = parser.ParseFile(token.NewFileSet(), files[0], code, parser.AllErrors)
	require.NoError(t, err)
	_, err = execute(t, "", "pkg", "scaffold", "--category", "hids", "--vendor", "fixture", "--product", "agent", "--version", "5.1")
	require.Error(t, err)
	again, err := os.ReadFile(filepath.Join(pkg, "package.yaml"))
	require.NoError(t, err)
	require.Equal(t, manifest, again)
}

func TestScaffoldRejectsUnsafeNamesAndSymlinkParents(t *testing.T) {
	t.Chdir(t.TempDir())
	_, err := execute(t, "", "pkg", "scaffold", "--category", "../escape", "--vendor", "fixture", "--product", "agent")
	require.Error(t, err)
	require.NoError(t, os.MkdirAll("packages", 0755))
	require.NoError(t, os.Symlink(t.TempDir(), "packages/hids"))
	_, err = execute(t, "", "pkg", "scaffold", "--category", "hids", "--vendor", "fixture", "--product", "agent")
	require.Error(t, err)
	require.NoDirExists(t, "internal")
}
