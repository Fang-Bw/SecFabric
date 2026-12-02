package restful

import (
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestR27AssignmentSaveAndPreviewContract(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	installDispatchITSM(t, f)
	var device model.Device
	require.NoError(t, f.app.Services.DB.First(&device).Error)
	// The installed package requires an assignee for problem tickets.
	config := map[string]any{"base_url": "http://invalid.example.test", "username": "demo", "table": "problem"}
	require.NoError(t, f.app.Services.DB.Model(&device).Update("config", metastore.JSON(config)).Error)
	rule := map[string]any{"name": "Assignment check", "enabled": true, "type": "event", "kind": "event", "filter": map[string]any{}, "target": map[string]any{"deviceIds": []int64{device.ID}}, "ticketType": "problem", "template": map[string]any{"title": "Event ${host_ip}", "description": "Routing test", "priority": "p3"}, "dedupKeyTemplate": "${host_ip}", "windowSeconds": 3600, "windowLimit": 3}
	rejected, _ := f.request("POST", "/api/v1/dispatch-rules", metastore.JSON(rule), 400)
	require.Equal(t, "SF_PRECHECK_FAILED", rejected["code"])
	require.Contains(t, rejected["message"], "assignee")
	rule["template"].(map[string]any)["assignee"] = "${host_name}"
	saved, _ := f.request("POST", "/api/v1/dispatch-rules", metastore.JSON(rule), 200)
	require.NotEmpty(t, saved["warnings"])
	id := idPath(saved["id"])
	updated, _ := f.request("PUT", "/api/v1/dispatch-rules/"+id, metastore.JSON(rule), 200)
	require.NotEmpty(t, updated["warnings"])
	preview, _ := f.request("POST", "/api/v1/dispatches/preview", `{"kind":"event","event":{"host_ip":"192.0.2.10","host_name":"Analyst"}}`, 200)
	require.NotEmpty(t, preview["warnings"])
	f.request("POST", "/api/v1/dispatches/preview", `{"kind":"event","event":{"host_ip":"192.0.2.10"}}`, 400)
	targets, _ := f.request("GET", "/api/v1/dispatch-targets", "", 200)
	require.Contains(t, metastore.JSON(targets), `"assignment"`)
}
