// Package ngsoc provides independent fixtures for NGSOC request contracts.
package ngsoc

import (
	"encoding/json"
	"net/http"
	"strings"
)

// New models only the documented HTTP envelope; opaque data is synthetic.
func New(_ int64, credential string) http.Handler {
	mux := http.NewServeMux()
	for _, route := range routes {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			if !validRequest(r) {
				http.Error(w, "invalid request contract", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"errCode": 0, "data": map[string]any{"fixture": "unmapped"}})
		})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("NGSOC-Access-Token") != credential {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func validRequest(r *http.Request) bool {
	for _, key := range []string{"SLASwitch", "noticeSwitch", "coordinate", "updated", "showNative"} {
		value := r.URL.Query().Get(key)
		if value != "" && value != "true" && value != "false" {
			return false
		}
	}
	if r.Method == "GET" {
		return true
	}
	if r.URL.Path == "/api/v1/risks/asset/asset-risks" && r.ContentLength == 0 {
		return r.URL.Query().Get("viewId") != ""
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return false
	}
	var body map[string]any
	if json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&body) != nil {
		return false
	}
	for _, value := range body {
		if value == nil {
			return false
		}
	}
	if r.URL.Path == "/api/v1/risks/asset/asset-risks" {
		return r.URL.Query().Get("viewId") != "" && body["viewId"] == nil && r.URL.Query().Get("groupIds") == ""
	}
	return true
}

// Route methods and paths are facts extracted from the pinned ActionSpec table.
var routes = []string{
	"PUT /api/v1/alarms/ticket-state/{ticket}",
	"GET /api/v1/alarms/{raw}/evidence",
	"POST /api/v1/alarms/list-data",
	"GET /api/v1/alarms/detail/summary/{uuid}",
	"PUT /api/v1/alarms/dispose-state",
	"POST /api/v1/alarms/list",
	"GET /api/v1/alarms/{alarm}/raw-alarms",
	"POST /api/v1/alarms/list-total",
	"GET /api/v1/alarms/kvstore/export-file/status",
	"GET /api/v1/app-ai-alarm-judgment/result/{alarm}",
	"POST /api/v1/alarms/judgment-record",
	"GET /api/v1/alarms/judgment-record",
	"GET /api/v1/assets/asset/{id}",
	"GET /api/v1/assets/id-list",
	"GET /api/v1/assets/asset-group-list",
	"GET /api/v1/vuls/vuls-by-assetid",
	"GET /api/v1/vuls/config/vuls-by-assetid",
	"POST /api/v1/vuls/raw-data-vul-list",
	"POST /api/v1/vuls/web-raw-data",
	"POST /api/v1/vuls/pwd/raw-data",
	"POST /api/v1/risks/asset/asset-risks",
	"GET /api/v1/risks/asset/{asset}/asset-risk",
	"GET /api/v1/users/accounts/nicknames",
	"PUT /api/v1/workorders/list/status",
	"GET /api/v1/workorders/work-orders",
	"GET /api/v1/workorders/work-order/{id}",
	"GET /api/v1/bigscreens/vulnerability/getleakusedtop",
	"GET /api/v1/bigscreens/bigscreen/getattackassettopX",
	"GET /api/v1/bigscreens/bigscreen/getthreattype",
	"GET /api/v1/bigscreens/bigscreen/getattacksourceiptopX",
	"GET /api/v1/bigscreens/bigscreen/getattacklist",
	"GET /api/v1/bigscreens/attacker-situation/victim-survey",
}
