package restful

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR11bHiddenIsAbsentFromSelectorsAndDeniedByAPIAndOAPI(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	source := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["operations/hidden.yaml"] = []byte("operations: [{id: credential.read, kind: readonly, input: {type: object}, request: {method: GET, path: /credential}}]")
		var manifest map[string][]map[string]any
		require.NoError(t, json.Unmarshal(files["interfaces.yaml"], &manifest))
		manifest["interfaces"] = append(manifest["interfaces"], map[string]any{"operation": "credential.read", "class": "hidden", "fieldSource": "none", "status": "confirmed"})
		var err error
		files["interfaces.yaml"], err = json.Marshal(manifest)
		require.NoError(t, err)
	})
	archive := filepath.Join(t.TempDir(), "hidden.sfpkg")
	require.NoError(t, pkgspec.Pack(source, archive))
	data, err := os.ReadFile(archive)
	require.NoError(t, err)
	status, imported := upload(t, f, data, true, "")
	require.Equal(t, 200, status)
	detail, _ := f.request("GET", "/api/v1/packages/"+idPath(imported["package"].(map[string]any)["id"]), "", 200)
	for _, value := range detail["operations"].([]any) {
		require.NotEqual(t, "credential.read", value.(map[string]any)["id"])
	}
	device, _ := f.request("POST", "/api/v1/devices", `{"name":"hidden-device","packageName":"demo-firewall","packageVersion":"`+testutil.PackageVersion(t)+`","config":{"base_url":"http://127.0.0.1:1","username":"demo"},"secrets":{"password":"fake-hidden-password"}}`, 200)
	id := idPath(device["id"])
	response, _ := f.request("POST", "/api/v1/devices/"+id+"/operations/credential.read/invoke", `{}`, 404)
	require.Equal(t, "SF_NOT_FOUND", response["code"])
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"hidden-reader","scopes":["package:read","query:execute"]}`, 200)
	headers := []string{"Authorization", "Bearer " + token["secret"].(string)}
	response, _ = f.request("POST", "/oapi/v1/devices/"+id+"/operations/credential.read/invoke", `{}`, 404, headers...)
	require.Equal(t, "SF_NOT_FOUND", response["code"])
}
