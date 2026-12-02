package restful

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDispatchManagementAPI(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	installDispatchITSM(t, f)
	empty, _ := f.request("GET", "/api/v1/dispatch-rules", "", 200)
	require.Empty(t, empty["items"])
	rule := `{"name":"R23 rule","enabled":true,"order":0,"type":"event","kind":"event","filter":{},"target":{"deviceIds":[1]},"ticketType":"incident","template":{"title":"Event ${host_ip}","description":"${host_ip}","priority":"p3"},"dedupKeyTemplate":"${host_ip}","windowSeconds":3600,"windowLimit":3,"suppressionSeconds":60,"continueMatching":false}`
	saved, _ := f.request("POST", "/api/v1/dispatch-rules", rule, 200)
	id := idPath(saved["id"])
	f.request("GET", "/api/v1/dispatch-rules/"+id, "", 200)
	f.request("PUT", "/api/v1/dispatch-rules/"+id, rule, 200)
	f.request("PUT", "/api/v1/dispatch-rules/order", `{"ids":[]}`, 400)
	f.request("PUT", "/api/v1/dispatch-rules/order", `{"ids":[`+id+`]}`, 200)
	f.request("GET", "/api/v1/dispatch-records", "", 200)
	f.request("DELETE", "/api/v1/dispatch-rules/"+id, "", 200)
	f.request("GET", "/api/v1/dispatch-rules/"+id, "", 404)
}

func TestDispatchAPIAuthenticationAndPermissionBoundary(t *testing.T) {
	f := newFixture(t)
	f.request("GET", "/api/v1/dispatch-rules", "", 401)
	f.loginAndChange()
	payload := `{"kind":"event","event":{"host_ip":"192.0.2.10"},"reason":"Investigate event"}`
	f.request("POST", "/oapi/v1/dispatches", payload, 401)
	reader, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"dispatch-reader","scopes":["dispatch:read"]}`, 200)
	headers := []string{"Authorization", "Bearer " + reader["secret"].(string)}
	f.request("GET", "/api/v1/dispatch-rules", "", 200, headers...)
	f.request("POST", "/api/v1/dispatch-rules", `{}`, 403, headers...)
	f.request("POST", "/api/v1/dispatches/preview", payload, 403, headers...)
	f.request("POST", "/oapi/v1/dispatches", payload, 403, headers...)
	executeOnly, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"dispatch-only","scopes":["dispatch:execute"]}`, 200)
	f.request("POST", "/oapi/v1/dispatches", payload, 403, "Authorization", "Bearer "+executeOnly["secret"].(string))
	executor, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"dispatch-executor","scopes":["dispatch:execute","change:create"]}`, 200)
	result, _ := f.request("POST", "/oapi/v1/dispatches", payload, 200, "Authorization", "Bearer "+executor["secret"].(string), "Idempotency-Key", "fake-r23-key")
	require.Empty(t, result["matches"])
}
