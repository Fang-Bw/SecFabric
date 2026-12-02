package restful

import (
	"context"
	"encoding/json"
	"io"
	"testing"

	"github.com/JimWen/secfabric/internal/demo"
	"github.com/stretchr/testify/require"
)

func TestR9FullDemoAttackStoryAndExport(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	sim, err := demo.StartWithOptions(context.Background(), f.app.Services.Registry, f.app.Services.Devices, f.app.Services.Executor, demo.Options{Devices: 3, FaultDevice: 3, DataSources: true})
	require.NoError(t, err)
	defer sim.Close()
	devices, _ := f.request("GET", "/api/v1/devices", "", 200)
	require.EqualValues(t, 9, devices["total"])
	for _, tc := range []struct{ kind, sub, q string }{{"event", "login", `host_ip=10.20.0.10 login_result=failure`}, {"event", "login", `host_ip=10.20.0.10 login_result=success`}, {"event", "process_start", `host_ip=10.20.0.10 pname=curl`}, {"event", "network_connection", `dst_ip=203.0.113.66`}, {"alert", "brute_force", `host_ip=10.20.0.10`}, {"intel", "domain", `ioc_value=c2.attack.example`}, {"asset", "software", `host_ip=10.20.0.10 software_name=log4j`}, {"alert", "c2", `host_ip=10.20.0.10`}, {"vulnerability", "", `host_ip=10.20.0.10 cve_id=CVE-2021-44228`}, {"risk", "weak_password", `host_ip=10.20.0.10`}, {"intel", "ip", `ioc_value=203.0.113.66`}} {
		t.Run(tc.kind+"/"+tc.sub+tc.q, func(t *testing.T) {
			body := map[string]any{"kind": tc.kind, "q": tc.q, "time": map[string]string{"earliest": "2026-10-06T09:00:00Z", "latest": "2026-10-06T10:00:00Z"}}
			if tc.sub != "" {
				body["dataTypes"] = []string{tc.sub}
			}
			b, _ := json.Marshal(body)
			result, _ := f.request("POST", "/api/v1/data/searches", string(b), 200)
			require.Greater(t, result["basis"].(map[string]any)["matched"].(float64), 0.)
			if tc.sub == "network_connection" || tc.kind == "alert" {
				require.Equal(t, true, result["partial"])
			}
			id := result["id"].(string)
			exported, resp := f.request("GET", "/api/v1/data/searches/"+id+"/export?format=json", "", 200)
			require.Contains(t, exported, "basis")
			require.Contains(t, resp.Header.Get("Content-Disposition"), tc.kind)
			csv, err := f.client.Get(f.server.URL + "/api/v1/data/searches/" + id + "/export?format=csv&columns=event_time,host_ip")
			require.NoError(t, err)
			defer csv.Body.Close()
			require.Equal(t, 200, csv.StatusCode)
			raw, err := io.ReadAll(csv.Body)
			require.NoError(t, err)
			require.Contains(t, string(raw), "event_time,host_ip")
		})
	}
}
