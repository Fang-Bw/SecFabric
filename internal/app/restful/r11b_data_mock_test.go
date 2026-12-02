package restful

import (
	"context"
	"encoding/json"
	"io"
	"testing"

	"github.com/JimWen/secfabric/internal/demo"
	"github.com/stretchr/testify/require"
)

func TestR11bConfigurationMetricAuditSearchExportAndOAPI(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	sim, err := demo.StartWithOptions(context.Background(), f.app.Services.Registry, f.app.Services.Devices, f.app.Services.Executor, demo.Options{Devices: 1})
	require.NoError(t, err)
	defer sim.Close()
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"r11b-data","scopes":["data:search","query:execute"]}`, 200)
	headers := []string{"Authorization", "Bearer " + token["secret"].(string)}
	for _, tc := range []struct{ kind, sub, q, column, value string }{
		{"config", "route", "enabled=true", "config_type", "route"},
		{"config", "object", "enabled=true", "config_type", "object"},
		{"config", "log_forward", "enabled=true", "config_type", "log_forward"},
		{"metric", "traffic", "value>=1000", "metric_name", "traffic.bytes"},
		{"event", "audit", "action=login", "action", "login"},
		{"event", "audit", "action=config_change", "action", "config_change"},
	} {
		t.Run(tc.kind+"/"+tc.sub+"/"+tc.q, func(t *testing.T) {
			body := map[string]any{"kind": tc.kind, "dataTypes": []string{tc.sub}, "q": tc.q, "time": map[string]string{"earliest": "2026-10-06T09:00:00Z", "latest": "2026-10-06T10:00:00Z"}}
			encoded, err := json.Marshal(body)
			require.NoError(t, err)
			result, _ := f.request("POST", "/api/v1/data/searches", string(encoded), 200)
			require.False(t, result["partial"].(bool))
			require.Positive(t, result["basis"].(map[string]any)["matched"])
			id := result["id"].(string)
			exported, _ := f.request("GET", "/api/v1/data/searches/"+id+"/export?format=json", "", 200)
			require.Contains(t, exported, "rows")
			csv, err := f.client.Get(f.server.URL + "/api/v1/data/searches/" + id + "/export?format=csv&columns=event_time," + tc.column)
			require.NoError(t, err)
			defer csv.Body.Close()
			require.Equal(t, 200, csv.StatusCode)
			raw, err := io.ReadAll(csv.Body)
			require.NoError(t, err)
			require.Contains(t, string(raw), tc.value)
			body["limit"] = 100
			encoded, err = json.Marshal(body)
			require.NoError(t, err)
			oapi, _ := f.request("POST", "/oapi/v1/data/search", string(encoded), 200, headers...)
			require.Positive(t, oapi["basis"].(map[string]any)["matched"])
			require.NotEmpty(t, oapi["rows"])
		})
	}
	for _, capability := range []string{"device.status.read", "allowlist.read", "network.address_group.read", "network.policy.read"} {
		body := `{"capability":"` + capability + `"}`
		result, _ := f.request("POST", "/api/v1/query/capability", body, 200)
		require.EqualValues(t, 1, result["summary"].(map[string]any)["ok"])
		oapi, _ := f.request("POST", "/oapi/v1/query/capability", body, 200, headers...)
		require.EqualValues(t, 1, oapi["summary"].(map[string]any)["ok"])
	}
}
