package packages_test

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	packagedata "github.com/JimWen/secfabric/packages"
	"github.com/stretchr/testify/require"
)

func TestCompressedCatalogBudgetAndFlattenedEquivalence(t *testing.T) {
	archive, err := os.ReadFile("catalog.zip")
	require.NoError(t, err, "run make catalog")
	stats, err := packagedata.CompressedBudget(archive)
	require.NoError(t, err)
	require.NoError(t, stats.Check())
	roots, err := packagedata.Roots()
	require.NoError(t, err)
	require.Len(t, roots, len(stats.Packages))
	for _, root := range roots {
		t.Run(root, func(t *testing.T) {
			files, err := packagedata.Files(root)
			require.NoError(t, err)
			embedded, report := pkgspec.FromFiles(files)
			require.Empty(t, report.Errors, report.String())
			source, report := pkgspec.Load(root)
			require.Empty(t, report.Errors, report.String())
			require.Equal(t, len(source.Files), len(embedded.Files))
			for name, data := range source.Files {
				require.Equal(t, sha256.Sum256(data), sha256.Sum256(embedded.Files[name]), filepath.Join(root, name))
			}
		})
	}
	_, err = packagedata.Files("../demo")
	require.Error(t, err)
}
