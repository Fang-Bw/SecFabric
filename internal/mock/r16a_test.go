package mock_test

import (
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	packagedata "github.com/JimWen/secfabric/packages"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestR16aCatalogDemoNamesFitDeviceLimit(t *testing.T) {
	roots, err := packagedata.Roots()
	require.NoError(t, err)
	for _, root := range roots {
		files, err := packagedata.Files(root)
		require.NoError(t, err)
		pkg, report := pkgspec.FromFiles(files)
		require.Empty(t, report.Errors)
		for _, definition := range mock.List() {
			if definition.ID != pkg.Catalog.Mock || definition.Demo == nil {
				continue
			}
			name := definition.Demo.Name(pkg)
			require.LessOrEqual(t, len(name), 128, pkg.Metadata.Name+": "+name)
		}
	}
}
