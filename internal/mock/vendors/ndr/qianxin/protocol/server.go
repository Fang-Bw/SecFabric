// Package protocol provides independently authored Qi-Anxin HTTP fixtures.
package protocol

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type server struct {
	mu      sync.Mutex
	token   string
	skyeye  bool
	seed    int64
	handled map[string]bool
}

// New returns isolated state. Tokens are externally provisioned, as required by
// these fixtures; this handler makes no claim of implementing the vendor SSO.
func New(seed int64, token string, skyeye bool) http.Handler {
	return &server{token: token, skyeye: skyeye, seed: seed, handled: map[string]bool{}}
}
func jsonReply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func reject(w http.ResponseWriter, status int) {
	jsonReply(w, status, map[string]any{"error": map[string]any{"code": status, "message": "fixture rejected"}})
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.known(r.URL.Path) {
		reject(w, 404)
		return
	}
	if r.URL.Query().Get("csrf_token") != s.token {
		reject(w, 401)
		return
	}
	if !s.skyeye && r.Header.Get("Cookie") != "session="+s.token {
		reject(w, 401)
		return
	}
	if r.Method == "PUT" && r.URL.Path == "/alarm/alarm/list" {
		s.updateAlarm(w, r)
		return
	}
	if r.Method != "GET" {
		reject(w, 405)
		return
	}
	s.read(w, r)
}
func (s *server) known(path string) bool {
	paths := []string{"/skyeye/v1/alarm/alarm/list"}
	if s.skyeye {
		paths = append(paths, "/skyeye/v1/alarm/alarm/info/packet", "/skyeye/v1/alarm/alarm/info/pcap/download", "/skyeye/v1/analysis/log-search/list")
	} else {
		paths = append(paths, "/alarm/alarm/list", "/analysis/log-search/list", "/analysis/log-search/spl-search", "/asset/asset/manage/info", "/asset/vul/leaks/list", "/analysis/hunt/search", "/system/rule_cfg/white_list_flow", "/analysis/hunting/stuck_host/status")
	}
	for _, known := range paths {
		if path == known {
			return true
		}
	}
	return false
}
func (s *server) read(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/skyeye/v1/alarm/alarm/list":
		s.alarms(w, r)
	case "/skyeye/v1/alarm/alarm/info/packet":
		jsonReply(w, 200, map[string]any{"status": 200, "data": map[string]any{"items": []map[string]any{{"sip": "192.0.2.72", "dip": "198.51.100.73", "sport": 1234, "dport": 443}}}})
	case "/skyeye/v1/alarm/alarm/info/pcap/download":
		jsonReply(w, 200, map[string]any{"status": 1000, "data": "Zml4dHVyZS1jYXB0dXJl"})
	case "/asset/asset/manage/info":
		s.assets(w, r)
	case "/asset/vul/leaks/list":
		s.page(w, r, []map[string]any{{"id": "finding-17", "cve": "CVE-2025-12345"}}, "items")
	case "/analysis/hunting/stuck_host/status":
		jsonReply(w, 200, map[string]any{"data": map[string]any{"alarm_count": 2, "risk_value": 31, "ioc_count": 1}})
	case "/analysis/hunt/search":
		jsonReply(w, 200, map[string]any{"data": map[string]any{"nodes": []any{}, "links": []any{}}})
	case "/analysis/log-search/spl-search":
		jsonReply(w, 200, map[string]any{"data": map[string]any{"data": map[string]any{"fields": []string{"sip"}, "results": []any{}}}})
	default:
		s.logs(w, r)
	}
}
func (s *server) assets(w http.ResponseWriter, r *http.Request) {
	rows := []map[string]any{}
	for n := 0; n < 205; n++ {
		rows = append(rows, map[string]any{"id": fmt.Sprintf("asset-%d-%d", s.seed, n), "asset_sip": fmt.Sprintf("192.0.2.%d", n%250+1)})
	}
	s.page(w, r, rows, "data")
}
func (s *server) alarms(w http.ResponseWriter, r *http.Request) {
	if s.skyeye && r.URL.Query().Get("staff_name") == "" {
		reject(w, 400)
		return
	}
	rows := []map[string]any{}
	if !s.skyeye {
		s.platformAlarms(w, r)
		return
	}
	begin, _ := strconv.ParseInt(r.URL.Query().Get("start_time"), 10, 64)
	end, _ := strconv.ParseInt(r.URL.Query().Get("end_time"), 10, 64)
	if begin <= 1791244920000 && end > 1791244920000 {
		rows = s.skyeyeRows()
	}
	s.page(w, r, rows, "items")
}
func (s *server) skyeyeRows() []map[string]any {
	rows := []map[string]any{}
	for n := 0; n < 205; n++ {
		rows = append(rows, map[string]any{"id": fmt.Sprintf("alarm-%d-%d", s.seed, n), "alarm_sip": "192.0.2.72", "attack_sip": "198.51.100.73", "threat_name": "Synthetic detection", "hazard_level": "高危", "earliest_time": int64(1791244860000), "latest_time": int64(1791244920000), "repeat_count": 2})
	}
	return rows
}
func (s *server) platformAlarms(w http.ResponseWriter, r *http.Request) {
	rows := []map[string]any{}
	if r.URL.Query().Get("status") != "1" || s.handled["alarm-17"] {
		rows = append(rows, map[string]any{"id": "alarm-17", "name": "Synthetic detection"})
	}
	s.page(w, r, rows, "items")
}
func (s *server) page(w http.ResponseWriter, r *http.Request, rows []map[string]any, key string) {
	start, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	size, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if size == 0 {
		size = 200
	}
	if start < 0 || size < 1 || size > 1000 {
		reject(w, 400)
		return
	}
	if start > len(rows) {
		start = len(rows)
	}
	end := start + size
	if end > len(rows) {
		end = len(rows)
	}
	data := map[string]any{"status": 1000, key: append([]map[string]any{}, rows[start:end]...)}
	if !s.skyeye {
		data["total"] = len(rows)
	}
	jsonReply(w, 200, map[string]any{"data": data})
}
func (s *server) logs(w http.ResponseWriter, r *http.Request) {
	if !strings.Contains(r.URL.Path, "log-search/list") {
		reject(w, 404)
		return
	}
	jsonReply(w, 200, map[string]any{"data": map[string]any{"status": 1000, "data": map[string]any{"fields": []string{"sip", "dip"}, "search": map[string]any{"hits": []map[string]any{{"_source": map[string]any{"sip": "192.0.2.72", "dip": "198.51.100.73"}}}, "total": 1}}}})
}
func (s *server) updateAlarm(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs    []string `json:"ids"`
		Status int      `json:"status"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil || len(body.IDs) == 0 || body.Status != 1 {
		reject(w, 400)
		return
	}
	for _, id := range body.IDs {
		if id != "alarm-17" {
			reject(w, 404)
			return
		}
	}
	for _, id := range body.IDs {
		s.handled[id] = true
	}
	jsonReply(w, 200, map[string]any{"data": map[string]any{"status": 1000}})
}
