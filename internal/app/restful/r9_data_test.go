package restful

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR9DataAPIContract(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	k, _ := f.request("GET", "/api/v1/data/kinds", "", 200)
	require.Len(t, k["items"], 12)
	r, _ := f.request("POST", "/api/v1/data/searches", `{"kind":"event","q":"pname=ngin*"}`, 200)
	id := r["id"].(string)
	require.Contains(t, r, "basis")
	for _, path := range []string{"/events?page=1&pageSize=20", "/timeline?span=auto", "/fields/pname/top?limit=10", "/groups?by=host_ip,pname&limit=50"} {
		result, _ := f.request("GET", "/api/v1/data/searches/"+id+path, "", 200)
		require.Contains(t, result, "basis")
	}
	parsed, _ := f.request("POST", "/api/v1/data/parse", `{"kind":"event","q":"pname=ngin*"}`, 200)
	require.True(t, parsed["representable"].(bool))
	f.request("POST", "/api/v1/data/searches", `{"kind":"event","mode":"collected"}`, 400)
	f.request("GET", "/api/v1/data/searches/unknown/events", "", 404)
	saved, _ := f.request("POST", "/api/v1/data/queries", `{"name":"saved","shared":true,"spec":{"kind":"event"}}`, 200)
	sid := idPath(saved["id"])
	f.request("GET", "/api/v1/data/queries", "", 200)
	f.request("PATCH", "/api/v1/data/queries/"+sid, `{"name":"edited","shared":false,"spec":{"kind":"event"}}`, 200)
	f.request("DELETE", "/api/v1/data/queries/"+sid, "", 200)
	f.request("GET", "/api/v1/data/history", "", 200)
	tok, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"data","scopes":["data:search"]}`, 200)
	headers := []string{"Authorization", "Bearer " + tok["secret"].(string)}
	f.request("GET", "/oapi/v1/data/kinds", "", 200, headers...)
	oapi, _ := f.request("POST", "/oapi/v1/data/search", `{"kind":"event","limit":1000}`, 200, headers...)
	require.Contains(t, oapi, "sources")
	f.request("POST", "/oapi/v1/data/search", `{"kind":"event","limit":1001}`, 400, headers...)
	narrow, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"no-data","scopes":["device:read"]}`, 200)
	f.request("POST", "/oapi/v1/data/search", `{"kind":"event"}`, 403, "Authorization", "Bearer "+narrow["secret"].(string))
}

func TestR9DataAPIBuiltinRoleBoundary(t *testing.T) {
	for _, role := range []string{"viewer", "approver", "auditor", "operator"} {
		t.Run(role, func(t *testing.T) { testDataRole(t, role) })
	}
}

func testDataRole(t *testing.T, roleName string) {
	f := newFixture(t)
	f.loginAndChange()
	roles, _ := f.request("GET", "/api/v1/roles", "", 200)
	var roleID string
	for _, item := range roles["items"].([]any) {
		role := item.(map[string]any)
		if role["name"] == roleName {
			roleID = idPath(role["id"])
		}
	}
	require.NotEmpty(t, roleID)
	user, _ := f.request("POST", "/api/v1/users", `{"username":"data-reader","password":"fake-r9-role-password"}`, 200)
	f.request("POST", "/api/v1/users/"+idPath(user["user"].(map[string]any)["id"])+"/bindings", `{"roleId":`+roleID+`}`, 200)
	f.request("POST", "/api/v1/auth/logout", `{}`, 200)
	f.request("POST", "/api/v1/auth/login", `{"username":"data-reader","password":"fake-r9-role-password"}`, 200)
	f.request("POST", "/api/v1/auth/change-password", `{"currentPassword":"fake-r9-role-password","newPassword":"fake-r9-updated-role-password"}`, 200)
	status := 403
	if roleName == "operator" {
		status = 200
	}
	searchID, queryID := "unknown", "1"
	routes := []struct{ method, path, body string }{
		{"GET", "kinds", ""},
		{"POST", "searches", `{"kind":"event"}`},
		{"GET", "searches/SEARCH/events", ""},
		{"GET", "searches/SEARCH/timeline?span=auto", ""},
		{"GET", "searches/SEARCH/fields/pname/top", ""},
		{"GET", "searches/SEARCH/groups?by=pname", ""},
		{"GET", "searches/SEARCH/export?format=json", ""},
		{"POST", "parse", `{"kind":"event","q":"pname=nginx"}`},
		{"POST", "queries", `{"name":"role query","spec":{"kind":"event"}}`},
		{"GET", "queries", ""},
		{"PATCH", "queries/QUERY", `{"name":"renamed","spec":{"kind":"event"}}`},
		{"DELETE", "queries/QUERY", ""},
		{"GET", "history", ""},
	}
	for _, route := range routes {
		path := strings.NewReplacer("SEARCH", searchID, "QUERY", queryID).Replace(route.path)
		result, _ := f.request(route.method, "/api/v1/data/"+path, route.body, status)
		if status != 200 {
			continue
		}
		if route.method == "POST" && route.path == "searches" {
			searchID = result["id"].(string)
		}
		if route.method == "POST" && route.path == "queries" {
			queryID = idPath(result["id"])
		}
	}
}

func TestR9DataParseUnsupportedRegexpDiagnostic(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	body := `{"kind":"event","q":"cmdline=~\"(\""}`
	parsed, _ := f.request("POST", "/api/v1/data/parse", body, 200)
	require.Equal(t, false, parsed["representable"])
	diagnostics := parsed["diagnostics"].([]any)
	require.Len(t, diagnostics, 1)
	diagnostic := diagnostics[0].(map[string]any)
	require.EqualValues(t, 7, diagnostic["position"])
	require.Contains(t, diagnostic["message"], "use filter regexp")
	failure, _ := f.request("POST", "/api/v1/data/searches", body, 400)
	require.Equal(t, "SF_FILTER_INVALID", failure["code"])
}
