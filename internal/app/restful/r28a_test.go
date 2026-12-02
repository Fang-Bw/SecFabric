package restful

import (
	"fmt"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/stretchr/testify/require"
)

func TestR28aGuardrailSettingsAndDispatchAPIQuota(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	settings, _ := f.request("GET", "/api/v1/settings/guardrails", "", 200)
	require.Equal(t, float64(300), settings["dispatchRateLimit"])
	require.Equal(t, float64(3600), settings["dispatchRateWindowSeconds"])
	for _, field := range []string{"dispatchRateLimit", "dispatchRateWindowSeconds"} {
		for _, bad := range []int{-1, 10001, 86401} {
			if field == "dispatchRateWindowSeconds" && bad == 10001 {
				continue
			}
			settings[field] = bad
			f.request("PUT", "/api/v1/settings/guardrails", metastore.JSON(settings), 400)
		}
		settings[field] = 1
	}
	settings["dispatchRateWindowSeconds"] = 3600
	settings["rateLimit"] = 1
	f.request("PUT", "/api/v1/settings/guardrails", metastore.JSON(settings), 200)
	saved, _ := f.request("GET", "/api/v1/settings/guardrails", "", 200)
	require.Equal(t, float64(1), saved["dispatchRateLimit"])
	// A client written before the dispatch quota omits both fields and keeps the saved values.
	legacy := map[string]any{}
	for key, value := range saved {
		if key != "dispatchRateLimit" && key != "dispatchRateWindowSeconds" {
			legacy[key] = value
		}
	}
	legacy["rateLimit"] = 2
	f.request("PUT", "/api/v1/settings/guardrails", metastore.JSON(legacy), 200)
	saved, _ = f.request("GET", "/api/v1/settings/guardrails", "", 200)
	require.Equal(t, float64(2), saved["rateLimit"])
	require.Equal(t, float64(1), saved["dispatchRateLimit"])
	require.Equal(t, float64(3600), saved["dispatchRateWindowSeconds"])
	settings["rateLimit"] = 1
	f.request("PUT", "/api/v1/settings/guardrails", metastore.JSON(settings), 200)
	installDispatchITSM(t, f)
	f.request("POST", "/api/v1/dispatch-rules", `{"name":"R28a rule","enabled":true,"type":"event","kind":"event","target":{"deviceIds":[1]},"ticketType":"incident","template":{"title":"Event ${host_ip}","description":"${host_ip}","priority":"p3"},"dedupKeyTemplate":"${host_ip}","windowSeconds":3600,"windowLimit":10}`, 200)
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"fake-r28a-token","scopes":["dispatch:execute","change:create"]}`, 200)
	for pathIndex, path := range []string{"/api/v1/dispatches", "/oapi/v1/dispatches"} {
		headers := []string{}
		if path == "/oapi/v1/dispatches" {
			headers = []string{"Authorization", "Bearer " + token["secret"].(string)}
		}
		for i := 1; i <= 2; i++ {
			out, _ := f.request("POST", path, fmt.Sprintf(`{"kind":"event","event":{"host_ip":"192.0.2.%d"},"reason":"Investigate synthetic event"}`, i+pathIndex*10), 200, headers...)
			match := out["matches"].([]any)[0].(map[string]any)
			if i == 1 {
				require.Equal(t, "created", match["result"])
				continue
			}
			require.Equal(t, "SF_GUARD_RATE", match["failureCode"])
			require.Contains(t, match["failureMessage"], "Dispatch rate limit")
		}
	}
	records, _ := f.request("GET", "/api/v1/dispatch-records?result=failed", "", 200)
	require.Equal(t, float64(2), records["total"])
	for _, row := range records["items"].([]any) {
		require.Contains(t, row.(map[string]any)["failureMessage"], "Dispatch rate limit")
	}
	// Internal source flags are not part of either public mutation contract.
	manual := `{"dispatchGenerated":true,"capability":"ticket.create","selector":{"deviceIds":[1]},"reason":"Manual investigation","input":{"title":"Manual ticket","description":"Manual investigation","priority":"p3","type":"incident"},"idempotencyKey":"manual-ticket"}`
	f.request("POST", "/api/v1/changes", manual, 400)
	manual = strings.Replace(manual, `"dispatchGenerated":true,`, "", 1)
	created, _ := f.request("POST", "/api/v1/changes", manual, 200)
	require.Equal(t, "succeeded", created["status"])
	var persisted model.Change
	require.NoError(t, f.app.Services.DB.First(&persisted, int64(created["id"].(float64))).Error)
	require.False(t, persisted.DispatchGenerated)
	var dispatched int64
	require.NoError(t, f.app.Services.DB.Model(&model.Change{}).Where("dispatch_generated = ?", true).Count(&dispatched).Error)
	require.Equal(t, int64(2), dispatched)
	denied, _ := f.request("POST", "/api/v1/changes", strings.Replace(manual, "manual-ticket", "another-manual-ticket", 1), 400)
	require.Equal(t, "SF_GUARD_RATE", denied["code"])
	require.NotContains(t, denied["message"], "Dispatch")
}
