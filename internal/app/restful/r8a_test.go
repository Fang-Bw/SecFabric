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

func TestR8aApproverCapabilityTitleWithoutCatalogPermission(t *testing.T) {
	for _, capability := range []string{"network.block_ip", "x-secfabric.response"} {
		t.Run(capability, func(t *testing.T) { testR8aApproverTitle(t, capability) })
	}
}

func testR8aApproverTitle(t *testing.T, capability string) {
	f := newFixture(t)
	f.loginAndChange()
	source := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["capabilities.yaml"] = append(files["capabilities.yaml"], []byte(`
  - capability: x-secfabric.response
    steps: [{id: inspect, operation: system.info}]
    output: {applied: true}
definitions:
  - id: x-secfabric.response
    kind: mutation
    risk: L2
    title: {en: Custom response, zh: 自定义响应}
    input: {type: object, properties: {ip: {type: string, x-sf-target: ip-or-cidr}}, required: [ip]}
    output: {type: object}
`)...)
	})
	archive := filepath.Join(t.TempDir(), "response.sfpkg")
	require.NoError(t, pkgspec.Pack(source, archive))
	raw, err := os.ReadFile(archive)
	require.NoError(t, err)
	status, result := upload(t, f, raw, true, "")
	require.Equal(t, 200, status, "%+v", result)
	fw := httptest.NewServer(firewall.New(firewall.Options{Username: "demo", Password: "fake-r8a-device-password"}))
	t.Cleanup(fw.Close)
	changes := map[string]string{}
	for _, zone := range []string{"edge", "core"} {
		device, _ := f.request("POST", "/api/v1/devices", `{"name":"`+zone+`","packageName":"demo-firewall","packageVersion":"`+testutil.PackageVersion(t)+`","labels":{"zone":"`+zone+`"},"config":{"base_url":"`+fw.URL+`","username":"demo"},"secrets":{"password":"fake-r8a-device-password"}}`, 200)
		c, _ := f.request("POST", "/api/v1/changes", `{"capability":"`+capability+`","selector":{"deviceIds":[`+idPath(device["id"])+`]},"input":{"ip":"192.0.0.0/20"},"reason":"Review test incident"}`, 200)
		require.Equal(t, "pending_approval", c["status"])
		changes[zone] = idPath(c["id"])
	}
	roles, _ := f.request("GET", "/api/v1/roles", "", 200)
	var roleID string
	for _, item := range roles["items"].([]any) {
		role := item.(map[string]any)
		if role["name"] == "approver" {
			roleID = idPath(role["id"])
		}
	}
	require.NotEmpty(t, roleID)
	user, _ := f.request("POST", "/api/v1/users", `{"username":"reviewer","password":"fake-r8a-initial-password"}`, 200)
	f.request("POST", "/api/v1/users/"+idPath(user["user"].(map[string]any)["id"])+"/bindings", `{"roleId":`+roleID+`,"scope":{"labels":{"zone":["edge"]}}}`, 200)
	f.request("POST", "/api/v1/auth/logout", `{}`, 200)
	f.request("POST", "/api/v1/auth/login", `{"username":"reviewer","password":"fake-r8a-initial-password"}`, 200)
	f.request("POST", "/api/v1/auth/change-password", `{"currentPassword":"fake-r8a-initial-password","newPassword":"fake-r8a-changed-password"}`, 200)
	me, _ := f.request("GET", "/api/v1/auth/me", "", 200)
	require.ElementsMatch(t, []any{"dispatch:read", "device:read", "change:read", "change:approve"}, me["permissions"])
	f.request("GET", "/api/v1/capabilities", "", 403)
	f.request("GET", "/api/v1/changes/capabilities", "", 403)
	f.request("GET", "/api/v1/changes/"+changes["core"], "", 404)
	detail, _ := f.request("GET", "/api/v1/changes/"+changes["edge"], "", 200)
	require.Equal(t, true, detail["canApprove"])
	want := map[string]any{"en": "Block IP", "zh": "封禁 IP"}
	if capability == "x-secfabric.response" {
		want = map[string]any{"en": "Custom response", "zh": "自定义响应"}
	}
	require.Equal(t, want, detail["capabilityTitle"])
	encoded, err := json.Marshal(detail)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "fake-r8a-device-password")
}
