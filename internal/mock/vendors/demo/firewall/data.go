package firewall

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/mock/protocol"
	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
)

// readonly describes the firewall-specific endpoints; the same virtual world
// supplies host identities across firewall metrics and the R9 security feeds.
func (f *Firewall) readonly(w http.ResponseWriter, r *http.Request) bool {
	switch r.URL.Path {
	case "/api/v1/system/status":
		reply(w, 200, 0, "", map[string]any{"cpu": 23, "memory": 46, "disk": 31, "sessions": 1240, "uptime": 86400, "version": "1.0.0-demo", "license": map[string]any{"status": "valid", "expiresAt": "2030-01-01T00:00:00Z"}, "ha": map[string]any{"mode": "active-passive", "status": "active", "peer": "demo-fw-peer"}, "interfaces": []any{map[string]any{"name": "eth0", "status": "up", "ip": "192.0.2.1", "rxBytes": 123456, "txBytes": 654321}}})
	case "/api/v1/allowlist":
		f.respondItems(w, r, []map[string]any{{"target": "192.0.2.10", "kind": "ip", "expiresAt": nil, "source": "administrator", "raw": map[string]any{"address": "192.0.2.10"}}}, "target")
	case "/api/v1/address-groups":
		f.respondItems(w, r, []map[string]any{{"id": "trusted", "name": "Trusted services", "members": []string{"192.0.2.10", "198.51.100.0/24"}, "raw": map[string]any{"group": "trusted"}}}, "name")
	case "/api/v1/policies":
		f.respondItems(w, r, []map[string]any{{"id": "policy-1", "name": "Allow trusted DNS", "enabled": true, "action": "allow", "sources": []string{"192.0.2.10"}, "destinations": []string{"192.0.2.53"}, "services": []string{"udp/53"}, "raw": map[string]any{"rule": 1}}}, "name")
	default:
		if !strings.HasPrefix(r.URL.Path, "/api/v1/records/") {
			return false
		}
		f.records(w, r)
	}
	return true
}
func (f *Firewall) respondItems(w http.ResponseWriter, r *http.Request, rows []map[string]any, key string) {
	filtered := []map[string]any{}
	for _, row := range rows {
		if r.URL.Query().Get(key) == "" || row[key] == r.URL.Query().Get(key) {
			filtered = append(filtered, row)
		}
	}
	page := protocol.Paginate(len(filtered), r.URL.Query(), "offset/limit")
	reply(w, 200, 0, "", map[string]any{"items": filtered[page.Start:page.End], "total": page.Total})
}
func (f *Firewall) records(w http.ResponseWriter, r *http.Request) {
	dataset := strings.TrimPrefix(r.URL.Path, "/api/v1/records/")
	if !knownDataset(dataset) {
		reply(w, 404, 404, "dataset not found", nil)
		return
	}
	if strings.HasPrefix(dataset, "config-") && r.URL.Query().Get("from") == "" && r.URL.Query().Get("to") == "" {
		to := f.options.Now().UTC().Truncate(time.Hour)
		f.respondItems(w, r, Records(f.options.Seed, dataset, to.Add(-time.Hour), to), "")
		return
	}
	from, e1 := time.Parse(time.RFC3339Nano, r.URL.Query().Get("from"))
	to, e2 := time.Parse(time.RFC3339Nano, r.URL.Query().Get("to"))
	if e1 != nil || e2 != nil || !from.Before(to) || to.Sub(from) > 31*24*time.Hour {
		reply(w, 400, 400, "invalid time range", nil)
		return
	}
	f.respondItems(w, r, Records(f.options.Seed, dataset, from, to), "")
}
func knownDataset(id string) bool {
	switch id {
	case "config-route", "config-object", "config-log-forward", "metric-top-source", "metric-traffic", "event-audit":
		return true
	}
	return false
}

// Records produces stable half-open UTC-hour records independent of pagination.
func Records(seed int64, dataset string, from, to time.Time) []map[string]any {
	out := []map[string]any{}
	world := datasources.World(seed)
	for bucket := from.Truncate(time.Hour); bucket.Before(to); bucket = bucket.Add(time.Hour) {
		for i := 0; i < 6; i++ {
			at := bucket.Add(time.Duration(i) * 10 * time.Minute)
			if at.Before(from) || !at.Before(to) {
				continue
			}
			row := map[string]any{"event_time": at.Format(time.RFC3339Nano), "severity": 0, "host_ip": world[i].IP, "host_name": world[i].Name}
			populateRecord(row, dataset, at, i, world[i])
			out = append(out, row)
		}
	}
	return out
}
func populateRecord(row map[string]any, dataset string, at time.Time, i int, host datasources.Host) {
	switch {
	case strings.HasPrefix(dataset, "config-"):
		sub := strings.ReplaceAll(strings.TrimPrefix(dataset, "config-"), "-", "_")
		row["data_type"], row["config_type"], row["object_id"], row["object_name"] = sub, sub, fmt.Sprintf("%s-%d", sub, i), fmt.Sprintf("%s %d", sub, i+1)
		row["enabled"], row["last_modified"], row["summary"] = true, at.Format(time.RFC3339Nano), "Demonstration "+sub
		attributes := map[string]any{"address": host.IP}
		if sub == "route" {
			attributes = map[string]any{"destination": fmt.Sprintf("10.%d.0.0/16", i), "gateway": "192.0.2.254", "interface": "eth0"}
		}
		if sub == "log_forward" {
			attributes = map[string]any{"server": "192.0.2.100", "port": 514, "protocol": "udp"}
		}
		row["attributes"] = attributes
	case strings.HasPrefix(dataset, "metric-"):
		row["data_type"], row["metric_name"], row["unit"] = "traffic", "traffic.bytes", "bytes"
		row["dimension"], row["dimension_value"] = "src_ip", host.IP
		if dataset == "metric-traffic" {
			row["dimension"], row["dimension_value"] = "interface", "eth0"
		}
		row["value"], row["window_start"], row["window_end"] = float64(1000*(i+1)), at.Add(-10*time.Minute).Format(time.RFC3339Nano), row["event_time"]
	default:
		row["data_type"], row["operator"], row["operator_ip"], row["action"], row["object"], row["result"], row["detail"] = "audit", "demo-admin", host.IP, []string{"login", "config_change"}[i%2], []string{"management", "route"}[i%2], "success", "Demonstration administrator activity"
	}
}
