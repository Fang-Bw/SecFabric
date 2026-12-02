package onesig

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// change is called under the simulator lock. Entry IDs survive reads and are
// never reused, so compensation can distinguish a later replacement entry.
func (s *simulator) change(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Objects  []string `json:"object"`
		IDs      []string `json:"ids"`
		Kind     string   `json:"objectType"`
		Seconds  int      `json:"lifeCycle"`
		Comments string   `json:"comments"`
		Threat   string   `json:"threatName"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil || in.Kind != "ip" {
		respond(w, 400, 400, "invalid mutation", nil)
		return
	}
	if r.Method == http.MethodDelete {
		kept := []map[string]any{}
		for _, row := range s.rows {
			if !contains(in.IDs, row["id"].(string)) {
				kept = append(kept, row)
			}
		}
		s.rows = kept
		respond(w, 200, 0, "ok", map[string]any{})
		return
	}
	if r.Method != http.MethodPost || len(in.Objects) == 0 {
		respond(w, 400, 400, "IP addresses required", nil)
		return
	}
	added := []map[string]any{}
	for _, ip := range in.Objects {
		s.nextID++
		row := map[string]any{"id": "sf-created-" + strconv.Itoa(s.nextID), "object": ip, "objectType": "ip", "lifeCycle": in.Seconds, "state": "enabled", "comments": in.Comments, "threatName": in.Threat}
		s.rows = append(s.rows, row)
		added = append(added, row)
	}
	respond(w, 200, 0, "ok", map[string]any{"list": added})
}
func contains(values []string, value string) bool {
	for _, s := range values {
		if s == value {
			return true
		}
	}
	return false
}

func (s *simulator) policyRead(w http.ResponseWriter, r *http.Request) {
	methods := map[string]string{"/api/v3/asset/group": "GET", "/api/v3/asset/list": "POST", "/api/v3/globalWhitelist/list": "POST", "/api/v3/globalBlacklist/list": "POST", "/api/v3/httpBlacklist/list": "POST"}
	if methods[r.URL.Path] != r.Method {
		respond(w, 404, 404, "unknown endpoint", nil)
		return
	}
	data := map[string]any{}
	if r.URL.Path == "/api/v3/globalBlacklist/list" {
		data["list"] = []any{}
	}
	respond(w, 200, 0, "ok", data)
}
