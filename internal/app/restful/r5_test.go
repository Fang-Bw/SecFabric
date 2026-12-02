package restful

import (
	"encoding/json"
	"github.com/JimWen/secfabric/internal/demo/firewall"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestHTTPGovernedChangePreviewApplyRollbackAndGuards(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	path := filepath.Join(t.TempDir(), "demo.sfpkg")
	require.NoError(t, pkgspec.Pack(testutil.PackagePath(t), path))
	data, e := os.ReadFile(path)
	require.NoError(t, e)
	status, _ := upload(t, f, data, true, "")
	require.Equal(t, 200, status)
	fw := httptest.NewServer(firewall.New(firewall.Options{Username: "demo", Password: "fake-http-device-password"}))
	defer fw.Close()
	d, _ := f.request("POST", "/api/v1/devices", `{"name":"response-device","packageName":"demo-firewall","packageVersion":"`+testutil.PackageVersion(t)+`","config":{"base_url":"`+fw.URL+`","username":"demo"},"secrets":{"password":"fake-http-device-password"}}`, 200)
	catalog, _ := f.request("GET", "/api/v1/changes/capabilities", "", 200)
	require.NotEmpty(t, catalog["items"])
	targets, _ := f.request("GET", "/api/v1/changes/devices", "", 200)
	require.Len(t, targets["items"], 1)
	body := map[string]any{"capability": "network.block_ip", "selector": map[string]any{"deviceIds": []any{d["id"]}}, "input": map[string]any{"ip": "192.0.2.123"}, "reason": "test incident", "dryRun": true}
	encode := func() string { b, _ := json.Marshal(body); return string(b) }
	plan, _ := f.request("POST", "/api/v1/changes", encode(), 200)
	require.Equal(t, true, plan["dryRun"])
	require.EqualValues(t, 0, plan["id"])
	body["dryRun"] = false
	c, _ := f.request("POST", "/api/v1/changes", encode(), 200)
	require.Equal(t, "succeeded", c["status"])
	id := idPath(c["id"])
	duplicate, _ := f.request("POST", "/api/v1/changes", encode(), 200)
	require.Equal(t, true, duplicate["idempotent"])
	c, _ = f.request("POST", "/api/v1/changes/"+id+"/rollback", `{"reason":"restore baseline"}`, 200)
	require.Equal(t, "rolled_back", c["status"])
	f.request("POST", "/api/v1/protected-targets", `{"kind":"ip","value":"192.0.2.123","reason":"core service"}`, 200)
	denied, _ := f.request("POST", "/api/v1/changes", encode(), 400)
	require.Equal(t, "SF_GUARD_PROTECTED", denied["code"])
	f.request("GET", "/api/v1/changes", "", 200)
	f.request("GET", "/api/v1/changes?drift=true&pageSize=1", "", 200)
	f.request("GET", "/api/v1/changes?drift=false&pageSize=1", "", 200)
	f.request("GET", "/api/v1/changes?status=applying&pageSize=1", "", 200)
	f.request("GET", "/api/v1/changes?drift=invalid", "", 400)
	f.request("GET", "/api/v1/changes?drift=", "", 400)
	f.request("GET", "/api/v1/changes/"+id, "", 200)
	f.request("GET", "/api/v1/approvals?status=pending", "", 200)
	f.request("GET", "/api/v1/settings/guardrails", "", 200)
	f.request("GET", "/api/v1/webhooks", "", 200)
}
