package restful

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/demo"
	"github.com/stretchr/testify/require"
)

func TestR13bHostInvestigationAndGovernedResponse(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	sim, err := demo.StartWithOptions(context.Background(), f.app.Services.Registry, f.app.Services.Devices, f.app.Services.Executor, demo.Options{Devices: 3, FaultDevice: 3, DataSources: true, Vendors: true})
	require.NoError(t, err)
	t.Cleanup(sim.Close)
	encode := func(v any) string { b, err := json.Marshal(v); require.NoError(t, err); return string(b) }
	devices := vendorStoryDevices(t, f.allItems("/api/v1/devices?"))
	var hidsID, f5ID any
	for _, d := range devices {
		if d["packageName"] == "f5-awaf" {
			f5ID = d["id"]
		}
		if d["packageName"] == "qingteng-hids-v3-4" {
			hidsID = d["id"]
		}
	}
	require.NotNil(t, hidsID)
	require.NotNil(t, f5ID)
	host := map[string]any{"field": "host_ip", "op": "eq", "value": "192.0.2.41"}
	assets, _ := f.request("POST", "/api/v1/data/searches", encode(map[string]any{"kind": "asset", "dataTypes": []string{"host"}, "filter": host}), 200)
	require.Contains(t, encode(assets), "agent-neutral-01")
	alerts, _ := f.request("POST", "/api/v1/data/searches", encode(map[string]any{"kind": "alert", "filter": host}), 200)
	assertR13bSources(t, alerts)
	baselineFilter := map[string]any{"logic": "or", "children": []any{host, map[string]any{"field": "x-qingteng.agent_id", "op": "eq", "value": "agent-neutral-01"}}}
	baseline, _ := f.request("POST", "/api/v1/data/searches", encode(map[string]any{"kind": "baseline", "filter": baselineFilter}), 200)
	assertR13bSources(t, baseline)
	for _, raw := range baseline["rows"].([]any) {
		row := raw.(map[string]any)
		if row["x-qingteng.agent_id"] == "agent-neutral-01" {
			require.NotContains(t, row, "host_ip")
		}
	}
	// R13c adds evidenced read-back and rollback for Wanxiang only.
	changes := []string{}
	for _, capability := range []string{"host.isolate", "host.release"} {
		body := map[string]any{"capability": capability, "selector": map[string]any{"deviceIds": []any{hidsID}}, "input": map[string]any{"host": "192.0.2.41"}, "reason": "Review neutral incident host", "allowInternal": true}
		if capability == "host.isolate" {
			body["input"].(map[string]any)["mode"] = "network"
			body["ttl"] = "1h"
		}
		change, _ := f.request("POST", "/api/v1/changes", encode(body), 200)
		require.Equal(t, "L1", change["risk"])
		require.Equal(t, "succeeded", change["status"])
		require.Equal(t, true, change["targets"].([]any)[0].(map[string]any)["verified"])
		plan := change["plan"].([]any)[0].(map[string]any)
		require.Empty(t, plan["irreversible"])
		require.NotEmpty(t, plan["rollbackSteps"])
		restored, _ := f.request("POST", "/api/v1/changes/"+idPath(change["id"])+"/rollback", `{"reason":"Restore verified mock state"}`, 200)
		require.Equal(t, "rolled_back", restored["status"])
	}
	// The projected F5 exception read can verify absence, but cannot restore the
	// full deleted record. Unblocking therefore requires irreversible approval.
	blocked, _ := f.request("POST", "/api/v1/changes", encode(map[string]any{"capability": "network.block_ip", "selector": map[string]any{"deviceIds": []any{f5ID}}, "input": map[string]any{"ip": "203.0.113.241"}, "reason": "Exercise F5 irreversible release", "ttl": "1h"}), 200)
	require.Equal(t, "succeeded", blocked["status"])
	unblockBody := map[string]any{"capability": "network.unblock_ip", "selector": map[string]any{"deviceIds": []any{f5ID}}, "input": map[string]any{"ip": "203.0.113.241"}, "reason": "Remove confirmed policy exception", "ttl": "1h"}
	denied, _ := f.request("POST", "/api/v1/changes", encode(unblockBody), 400)
	require.Equal(t, "SF_GUARD_TTL", denied["code"])
	delete(unblockBody, "ttl")
	unblock, _ := f.request("POST", "/api/v1/changes", encode(unblockBody), 200)
	require.Equal(t, "L2", unblock["risk"])
	require.Equal(t, "pending_approval", unblock["status"])
	unblockPlan := unblock["plan"].([]any)[0].(map[string]any)
	require.NotEmpty(t, unblockPlan["irreversible"])
	require.Empty(t, unblockPlan["rollbackSteps"])
	unblockID := idPath(unblock["id"])
	changes = append(changes, unblockID)
	roles, _ := f.request("GET", "/api/v1/roles", "", 200)
	var adminRole any
	for _, raw := range roles["items"].([]any) {
		role := raw.(map[string]any)
		if role["name"] == "admin" {
			adminRole = role["id"]
		}
	}
	reviewer, _ := f.request("POST", "/api/v1/users", `{"username":"r13b.reviewer","password":"fake-r13b-review-password"}`, 200)
	f.request("POST", "/api/v1/users/"+idPath(reviewer["user"].(map[string]any)["id"])+"/bindings", encode(map[string]any{"roleId": adminRole}), 200)
	f.request("POST", "/api/v1/auth/logout", `{}`, 200)
	f.request("POST", "/api/v1/auth/login", `{"username":"r13b.reviewer","password":"fake-r13b-review-password"}`, 200)
	f.request("POST", "/api/v1/auth/change-password", `{"currentPassword":"fake-r13b-review-password","newPassword":"fake-r13b-review-changed"}`, 200)
	for _, id := range changes {
		approved, _ := f.request("POST", "/api/v1/changes/"+id+"/approve", `{"comment":"Accept submission-only limitation"}`, 200)
		require.Equal(t, "succeeded", approved["status"])
		require.Nil(t, approved["expireAt"])
		require.Equal(t, id == unblockID, approved["targets"].([]any)[0].(map[string]any)["verified"])
		denied, _ := f.request("POST", "/api/v1/changes/"+id+"/rollback", `{"reason":"No state restoration evidence"}`, 400)
		require.Equal(t, "SF_ROLLBACK_UNAVAILABLE", denied["code"])
	}
	audit, _ := f.request("GET", "/api/v1/audit/verify", "", 200)
	require.Equal(t, true, audit["ok"])
}

func assertR13bSources(t *testing.T, result map[string]any) {
	t.Helper()
	qt, demo := false, false
	for _, raw := range result["sources"].([]any) {
		source := raw.(map[string]any)
		if source["status"] != "ok" || source["matched"].(float64) == 0 {
			continue
		}
		name := source["deviceName"].(string)
		qt = qt || strings.Contains(name, "Qingteng")
		demo = demo || name == "secfabric HIDS（模拟）"
	}
	require.True(t, qt, "expected Qingteng rows: %+v", result["sources"])
	require.True(t, demo, "expected first-party demo rows: %+v", result["sources"])
}
