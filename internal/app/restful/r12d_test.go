package restful

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/demo"
	"github.com/stretchr/testify/require"
)

func TestR12eVendorStoryAPILifecycle(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	sim, err := demo.StartWithOptions(context.Background(), f.app.Services.Registry, f.app.Services.Devices, f.app.Services.Executor, demo.Options{Devices: 3, FaultDevice: 3, DataSources: true, Vendors: true})
	require.NoError(t, err)
	t.Cleanup(sim.Close)
	encode := func(value any) string { raw, err := json.Marshal(value); require.NoError(t, err); return string(raw) }
	devices := vendorStoryDevices(t, f.allItems("/api/v1/devices?"))
	var atrust any
	storyIDs := []any{}
	queryIDs := []any{}
	for _, d := range devices {
		storyIDs = append(storyIDs, d["id"])
		if d["packageName"] != "hillstone-waf-v5-5-r12" {
			queryIDs = append(queryIDs, d["id"])
		}
		probe, _ := f.request("POST", "/api/v1/devices/"+idPath(d["id"])+"/probe", `{}`, 200)
		require.Equal(t, true, probe["success"], d["name"])
		for _, value := range d["secrets"].(map[string]any) {
			require.Equal(t, "set", value)
		}
		if d["packageName"] == "sangfor-atrust-v3" {
			atrust = d["id"]
		}
	}
	require.NotNil(t, atrust)
	selector := map[string]any{"deviceIds": storyIDs}
	query := map[string]any{"capability": "blocklist.read", "selector": map[string]any{"deviceIds": queryIDs}, "input": map[string]any{"target": "203.0.113.66"}}
	result, _ := f.request("POST", "/api/v1/query/capability", encode(query), 200)
	// The named baseline story has fifteen blockers and seven unsupported peers;
	// this is a fixed governance scenario, not the global demo fleet size.
	require.EqualValues(t, 15, result["summary"].(map[string]any)["ok"])
	require.EqualValues(t, 0, result["summary"].(map[string]any)["failed"])
	for _, item := range result["results"].([]any) {
		row := item.(map[string]any)
		if row["status"] == "ok" {
			require.Empty(t, row["data"].(map[string]any)["items"])
		}
	}
	settings, _ := f.request("GET", "/api/v1/settings/guardrails", "", 200)
	settings["batchThreshold"] = 2
	f.request("PUT", "/api/v1/settings/guardrails", encode(settings), 200)
	body := map[string]any{"capability": "network.block_ip", "selector": selector, "input": map[string]any{"ip": "203.0.113.66"}, "reason": "R12d multi vendor containment", "ttl": "1h", "dryRun": true}
	preview, _ := f.request("POST", "/api/v1/changes", encode(body), 200)
	require.Equal(t, "L2", preview["risk"])
	require.Len(t, preview["plan"], len(devices))
	excluded := 0
	for _, item := range preview["plan"].([]any) {
		if item.(map[string]any)["excluded"] == "unsupported" {
			excluded++
		}
	}
	require.Equal(t, 7, excluded)
	body["dryRun"] = false
	change, _ := f.request("POST", "/api/v1/changes", encode(body), 200)
	require.Equal(t, "pending_approval", change["status"])
	blockID := idPath(change["id"])
	f.request("POST", "/api/v1/changes/"+blockID+"/approve", `{"comment":"Self review denied"}`, 403)
	kickBody := map[string]any{"capability": "identity.session.kickout", "selector": map[string]any{"deviceIds": []any{atrust}}, "input": map[string]any{"account": "sf-user-10"}, "reason": "R12d disconnect compromised session"}
	kick, _ := f.request("POST", "/api/v1/changes", encode(kickBody), 200)
	require.Equal(t, "L2", kick["risk"])
	require.Equal(t, "pending_approval", kick["status"])
	kickID := idPath(kick["id"])
	kickBody["ttl"] = "1h"
	denied, _ := f.request("POST", "/api/v1/changes", encode(kickBody), 400)
	require.Equal(t, "SF_GUARD_TTL", denied["code"])
	roles, _ := f.request("GET", "/api/v1/roles", "", 200)
	var adminID any
	for _, item := range roles["items"].([]any) {
		role := item.(map[string]any)
		if role["name"] == "admin" {
			adminID = role["id"]
		}
	}
	reviewer, _ := f.request("POST", "/api/v1/users", `{"username":"r12d.reviewer","password":"fake-r12d-reviewer-password"}`, 200)
	f.request("POST", "/api/v1/users/"+idPath(reviewer["user"].(map[string]any)["id"])+"/bindings", encode(map[string]any{"roleId": adminID}), 200)
	f.request("POST", "/api/v1/auth/logout", `{}`, 200)
	f.request("POST", "/api/v1/auth/login", `{"username":"r12d.reviewer","password":"fake-r12d-reviewer-password"}`, 200)
	f.request("POST", "/api/v1/auth/change-password", `{"currentPassword":"fake-r12d-reviewer-password","newPassword":"fake-r12d-reviewer-changed"}`, 200)
	approved, _ := f.request("POST", "/api/v1/changes/"+blockID+"/approve", `{"comment":"Independent multi device review"}`, 200)
	require.Equal(t, "succeeded", approved["status"])
	require.Len(t, approved["targets"], 15)
	for _, item := range approved["targets"].([]any) {
		require.Equal(t, true, item.(map[string]any)["verified"])
		for _, raw := range item.(map[string]any)["steps"].([]any) {
			step := raw.(map[string]any)
			if step["phase"] == "apply" {
				require.Equal(t, "succeeded", step["status"])
			}
		}
	}
	result, _ = f.request("POST", "/api/v1/query/capability", encode(query), 200)
	for _, item := range result["results"].([]any) {
		row := item.(map[string]any)
		if row["status"] == "ok" {
			require.Len(t, row["data"].(map[string]any)["items"], 1)
		}
	}
	rolled, _ := f.request("POST", "/api/v1/changes/"+blockID+"/rollback", `{"reason":"Restore original vendor state"}`, 200)
	require.Equal(t, "rolled_back", rolled["status"])
	require.Equal(t, false, rolled["drift"])
	result, _ = f.request("POST", "/api/v1/query/capability", encode(query), 200)
	for _, item := range result["results"].([]any) {
		row := item.(map[string]any)
		if row["status"] == "ok" {
			require.Empty(t, row["data"].(map[string]any)["items"])
		}
	}
	kicked, _ := f.request("POST", "/api/v1/changes/"+kickID+"/approve", `{"comment":"Acknowledge session cannot be restored"}`, 200)
	require.Equal(t, "succeeded", kicked["status"])
	require.Nil(t, kicked["expireAt"])
	kickPlan := kicked["plan"].([]any)[0].(map[string]any)
	require.NotEmpty(t, kickPlan["irreversible"])
	require.Empty(t, kickPlan["rollbackSteps"])
	require.Equal(t, true, kicked["targets"].([]any)[0].(map[string]any)["verified"])
	denied, _ = f.request("POST", "/api/v1/changes/"+kickID+"/rollback", `{"reason":"No inverse operation exists"}`, 400)
	require.Equal(t, "SF_ROLLBACK_UNAVAILABLE", denied["code"])
	audit, _ := f.request("GET", "/api/v1/audit/verify", "", 200)
	require.Equal(t, true, audit["ok"])
	imports, _ := f.request("GET", "/api/v1/audit?action=package.import&pageSize=100", "", 200)
	require.GreaterOrEqual(t, imports["total"].(float64), float64(len(devices)))
}
