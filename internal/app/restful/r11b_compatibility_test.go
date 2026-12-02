package restful

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR11bLegacyImportAndDetailExposeUnclassifiedCount(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	source := testutil.PackageCopy(t, func(files map[string][]byte) { delete(files, "interfaces.yaml") })
	p, report := pkgspec.Load(source)
	require.Empty(t, report.Errors, report.String())
	count := len(pkgspec.Classify(p).Unclassified)
	require.Positive(t, count)
	archive := filepath.Join(t.TempDir(), "legacy.sfpkg")
	require.NoError(t, pkgspec.Pack(source, archive))
	data, err := os.ReadFile(archive)
	require.NoError(t, err)
	status, imported := upload(t, f, data, true, "")
	require.Equal(t, 200, status)
	require.Equal(t, float64(count), imported["unclassifiedCount"])
	detail, _ := f.request("GET", "/api/v1/packages/"+idPath(imported["package"].(map[string]any)["id"]), "", 200)
	require.Equal(t, float64(count), detail["unclassifiedCount"])
}
