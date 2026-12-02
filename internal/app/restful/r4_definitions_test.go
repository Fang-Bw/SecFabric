package restful

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestHTTPCustomCapabilitySourcePackages(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	archive := filepath.Join(t.TempDir(), "custom.sfpkg")
	require.NoError(t, pkgspec.Pack(testutil.CustomPackage(t, "2.0.0", "string"), archive))
	raw, err := os.ReadFile(archive)
	require.NoError(t, err)
	status, result := upload(t, f, raw, true, "")
	require.Equal(t, 200, status, "%+v", result)
	response, _ := f.request("GET", "/api/v1/capabilities", "", 200)
	found := false
	for _, raw := range response["items"].([]any) {
		entry := raw.(map[string]any)
		if entry["id"] != "x-secfabric.logs.read" {
			continue
		}
		found = true
		require.Equal(t, []any{map[string]any{"id": result["package"].(map[string]any)["id"], "name": "demo-firewall", "version": "2.0.0"}}, entry["sourcePackages"])
		require.EqualValues(t, 0, entry["deviceCount"])
	}
	require.True(t, found)
}
