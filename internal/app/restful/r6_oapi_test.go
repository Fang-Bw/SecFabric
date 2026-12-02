package restful

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/demo/firewall"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func oapiFixture(t *testing.T) (*fixture, string, string) {
	t.Helper()
	f := newFixture(t)
	f.loginAndChange()
	path := filepath.Join(t.TempDir(), "demo.sfpkg")
	require.NoError(t, pkgspec.Pack(testutil.PackagePath(t), path))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	status, _ := upload(t, f, data, true, "")
	require.Equal(t, 200, status)
	fw := httptest.NewServer(firewall.New(firewall.Options{Username: "demo", Password: "fake-oapi-device-password"}))
	t.Cleanup(fw.Close)
	d, _ := f.request("POST", "/api/v1/devices", `{"name":"OAPI device","packageName":"demo-firewall","packageVersion":"`+testutil.PackageVersion(t)+`","labels":{"zone":"test"},"config":{"base_url":"`+fw.URL+`","username":"demo"},"secrets":{"password":"fake-oapi-device-password"}}`, 200)
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"oapi-test","scopes":["data:search","device:read","query:execute","change:read","change:create","change:approve","change:rollback","audit:read"]}`, 200)
	return f, token["secret"].(string), idPath(d["id"])
}

func TestOAPIGovernanceAndStableLists(t *testing.T) {
	f, token, id := oapiFixture(t)
	headers := []string{"Authorization", "Bearer " + token}
	for _, path := range []string{"/devices", "/capabilities", "/changes", "/audit"} {
		result, _ := f.request("GET", "/oapi/v1"+path+"?page=1&pageSize=1", "", 200, headers...)
		require.Contains(t, result, "items")
		require.Contains(t, result, "total")
		require.NotContains(t, result, "page")
	}
	queried, _ := f.request("POST", "/oapi/v1/query/capability", `{"capability":"blocklist.read","selector":{"deviceIds":[`+id+`]}}`, 200, headers...)
	require.EqualValues(t, 1, queried["summary"].(map[string]any)["ok"])
	f.request("POST", "/oapi/v1/devices/"+id+"/operations/blocklist.list/invoke", `{}`, 200, headers...)
	body := `{"capability":"network.block_ip","selector":{"deviceIds":[` + id + `]},"input":{"ip":"192.0.2.123"},"reason":"OAPI incident","idempotencyKey":"body-key"}`
	c, _ := f.request("POST", "/oapi/v1/changes", body, 200, append(headers, "Idempotency-Key", "header-key")...)
	require.Equal(t, "succeeded", c["status"])
	var other map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &other))
	other["idempotencyKey"] = "different-body-key"
	raw, _ := json.Marshal(other)
	duplicate, _ := f.request("POST", "/oapi/v1/changes", string(raw), 200, append(headers, "Idempotency-Key", "header-key")...)
	require.Equal(t, c["id"], duplicate["id"])
	require.Equal(t, true, duplicate["idempotent"])
	changeID := idPath(c["id"])
	detail, _ := f.request("GET", "/oapi/v1/changes/"+changeID, "", 200, headers...)
	require.Equal(t, c["id"], detail["id"])
	rolled, _ := f.request("POST", "/oapi/v1/changes/"+changeID+"/rollback", `{"reason":"restore"}`, 200, headers...)
	require.Equal(t, "rolled_back", rolled["status"])
	f.request("POST", "/api/v1/protected-targets", `{"kind":"ip","value":"192.0.2.123","reason":"protected service"}`, 200)
	other["idempotencyKey"] = "protected-new-key"
	raw, _ = json.Marshal(other)
	denied, _ := f.request("POST", "/oapi/v1/changes", string(raw), 400, headers...)
	require.Equal(t, "SF_GUARD_PROTECTED", denied["code"])
}

func TestOAPIScopesAndSelectors(t *testing.T) {
	f, _, id := oapiFixture(t)
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"narrow","scopes":["device:read","query:execute","change:create"],"selector":{"labels":{"zone":["different"]}}}`, 200)
	headers := []string{"Authorization", "Bearer " + token["secret"].(string)}
	d, _ := f.request("GET", "/oapi/v1/devices", "", 200, headers...)
	require.Empty(t, d["items"])
	f.request("GET", "/oapi/v1/audit", "", 403, headers...)
	f.request("POST", "/oapi/v1/query/capability", `{"capability":"blocklist.read","selector":{"deviceIds":[`+id+`]}}`, 403, headers...)
	f.request("POST", "/oapi/v1/changes", `{"capability":"network.block_ip","selector":{"deviceIds":[`+id+`]},"input":{"ip":"192.0.2.10"},"reason":"must deny"}`, 403, headers...)
}

func TestOAPIPublicDocumentContainsDynamicSchemas(t *testing.T) {
	f := newFixture(t)
	doc, _ := f.request("GET", "/oapi/v1/openapi.json", "", 200)
	require.Equal(t, "3.1.0", doc["openapi"])
	paths, ok := doc["paths"].(map[string]any)
	require.True(t, ok, "OpenAPI paths must be returned")
	query := paths["/oapi/v1/query/capability"].(map[string]any)["post"].(map[string]any)
	schema := query["requestBody"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)
	require.NotEmpty(t, schema["oneOf"])
	raw, err := json.Marshal(doc)
	require.NoError(t, err)
	require.Contains(t, string(raw), "blocklist.read")
	require.Contains(t, string(raw), "network.block_ip")
	require.NotContains(t, string(raw), "fake-oapi-device-password")
}

func TestOAPINormalizedRouteNeverAcceptsSession(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"normalized-path-test","scopes":["device:read"]}`, 200)
	for _, path := range []string{"/oapi/v1/devices", "/oapi//v1/devices", "/other/../oapi/v1/devices", "//oapi/v1/devices", "/oapi/v1/./devices"} {
		denied, _ := f.request("GET", path, "", 401)
		require.Equal(t, "SF_UNAUTHENTICATED", denied["code"], path)
		f.request("GET", path, "", 200, "Authorization", "Bearer "+token["secret"].(string))
	}
}
