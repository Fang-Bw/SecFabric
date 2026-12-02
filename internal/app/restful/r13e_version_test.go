package restful

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR13eCatalogContentConflictRequiresNewVersion(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	source := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["README.md"] = []byte("Previously installed package content.")
	})
	archive := filepath.Join(t.TempDir(), "previous.sfpkg")
	require.NoError(t, pkgspec.Pack(source, archive))
	data, err := os.ReadFile(archive)
	require.NoError(t, err)
	status, installed := upload(t, f, data, true, "")
	require.Equal(t, 200, status)
	result, _ := f.request("POST", "/api/v1/catalog/demo-firewall/install", "{}", 409)
	require.Equal(t, "SF_PACKAGE_CONFLICT", result["code"])
	require.Contains(t, result["message"], "different content")
	require.Contains(t, result["message"], "new package version")
	require.NotEmpty(t, result["requestId"])
	require.Contains(t, result, "details")
	var records []model.PackageRecord
	require.NoError(t, f.app.Services.DB.Find(&records).Error)
	require.Len(t, records, 1)
	require.Equal(t, installed["package"].(map[string]any)["digest"], records[0].Digest)
}
