package restful

import (
	itsm "github.com/JimWen/secfabric/internal/mock/vendors/itsm/servicenow"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestR26DispatchReasonContractRESTAndOAPI(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	body := `{"kind":"event","event":{"host_ip":"192.0.2.10"},"reason":"中危"}`
	out, _ := f.request("POST", "/api/v1/dispatches", body, 400)
	require.Equal(t, "SF_GUARD_REASON", out["code"])
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"fake-r26-executor","scopes":["dispatch:execute","change:create"]}`, 200)
	out, _ = f.request("POST", "/oapi/v1/dispatches", body, 400, "Authorization", "Bearer "+token["secret"].(string))
	require.Equal(t, "SF_GUARD_REASON", out["code"])
	records, _ := f.request("GET", "/api/v1/dispatch-records", "", 200)
	require.Empty(t, records["items"])
}
func TestR26DispatchTargetsAndRecordFilterContract(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	targets, _ := f.request("GET", "/api/v1/dispatch-targets", "", 200)
	require.Empty(t, targets["items"])
	f.request("GET", "/api/v1/dispatch-records?ruleId=1&result=failed&from=2026-10-01T00:00:00Z&to=2026-10-02T00:00:00Z&sourceChangeId=1&changeId=2", "", 200)
	f.request("GET", "/api/v1/dispatch-records?from=invalid", "", 400)
	f.request("GET", "/api/v1/dispatch-records?result=made-up", "", 400)
}

func installDispatchITSM(t *testing.T, f *fixture) {
	t.Helper()
	path := filepath.Join(filepath.Dir(filepath.Dir(testutil.PackagePath(t))), "itsm/servicenow-itsm")
	pkg, report := pkgspec.Load(path)
	require.Empty(t, report.Errors)
	archive := filepath.Join(t.TempDir(), "ticket.sfpkg")
	require.NoError(t, pkgspec.Pack(path, archive))
	data, err := os.ReadFile(archive)
	require.NoError(t, err)
	status, _ := upload(t, f, data, true, "")
	require.Equal(t, 200, status)
	server := httptest.NewServer(itsm.New(1, "fake-dispatch-password"))
	t.Cleanup(server.Close)
	f.request("POST", "/api/v1/devices", `{"name":"Dispatch ITSM","packageName":"servicenow-itsm","packageVersion":"`+pkg.Metadata.Version+`","config":{"base_url":"`+server.URL+`","username":"demo","table":"incident"},"secrets":{"password":"fake-dispatch-password"}}`, 200)
}
