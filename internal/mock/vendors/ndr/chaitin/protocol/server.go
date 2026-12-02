// Package protocol contains independently authored local Chaitin JSON-RPC fixtures.
package protocol

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

type Server struct {
	mu         sync.Mutex
	credential string
	platform   bool
	methods    map[string]bool
	session    bool
	assets     []map[string]any
	rules      []map[string]any
	nextID     int
}

// New isolates authentication and synthetic device state per instance. Methods maps
// vendor method names to whether a web session is required.
func New(seed int64, credential string, platform bool, methods map[string]bool) http.Handler {
	s := &Server{credential: credential, platform: platform, methods: methods, nextID: 1000}
	if platform {
		// Neutral inventory entries never contain the response-story target.
		s.rules = []map[string]any{
			{"id": 901, "ips": "192.0.2.91:0", "name": "synthetic-inventory-1", "status": 2},
			{"id": 902, "ips": "192.0.2.92:0", "name": "synthetic-inventory-2", "status": 2},
		}
	}
	for n := 0; n < 205; n++ {
		s.assets = append(s.assets, map[string]any{"id": fmt.Sprintf("asset-%d-%d", seed, n)})
	}
	return s
}

type request struct {
	Version string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

func reply(w http.ResponseWriter, status int, id any, result any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
}
func reject(w http.ResponseWriter, status int) {
	reply(w, status, "", map[string]any{"code": status, "message": "fixture request rejected"})
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.URL.Path != "/rpc" {
		reject(w, 404)
		return
	}
	if r.Method != "POST" {
		reject(w, 405)
		return
	}
	var req request
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req) != nil || req.Version != "2.0" || req.ID == nil {
		reject(w, 400)
		return
	}
	params, ok := s.params(req.Params)
	if !ok {
		reject(w, 400)
		return
	}
	if req.Method == "HeraAccountNoAuthService.Login" {
		s.login(w, req, params)
		return
	}
	web, known := s.methods[req.Method]
	if !known {
		reject(w, 404)
		return
	}
	if !s.authorized(r, web) {
		reject(w, 401)
		return
	}
	s.invoke(w, req, params)
}
func (s *Server) params(raw json.RawMessage) (map[string]any, bool) {
	var params map[string]any
	if !s.platform {
		err := json.Unmarshal(raw, &params)
		return params, err == nil && params != nil
	}
	var list []map[string]any
	if json.Unmarshal(raw, &list) != nil || len(list) != 1 || list[0] == nil {
		return nil, false
	}
	return list[0], true
}
func (s *Server) authorized(r *http.Request, web bool) bool {
	if !web {
		return r.Header.Get("API-Token") == s.credential
	}
	cookie, err := r.Cookie("sid")
	return s.session && err == nil && cookie.Value == "fake-chaitin-session"
}
func (s *Server) login(w http.ResponseWriter, req request, p map[string]any) {
	if p["username"] != "demo" || p["password"] != s.credential {
		reject(w, 401)
		return
	}
	s.session = true
	w.Header().Set("Set-Cookie", "sid=fake-chaitin-session; Path=/; HttpOnly")
	reply(w, 200, req.ID, map[string]any{"id": "operator-17", "permissions": map[string]any{}, "product_version": "25.05.001"})
}
func (s *Server) invoke(w http.ResponseWriter, req request, p map[string]any) {
	switch req.Method {
	case "HeraAccountNoAuthService.Logout":
		s.session = false
		reply(w, 200, req.ID, map[string]any{"code": 0})
	case "AssetService.GetAssetList":
		s.list(w, req, p, s.assets)
	case "AlarmService.SearchAlarmList":
		s.list(w, req, p, []map[string]any{{"doc_id": "detection-17", "timestamp": "2026-10-06T12:00:00Z", "name": "Synthetic detection", "src_ip": "192.0.2.43", "dest_ip": "198.51.100.44"}})
	case "RulesService.SearchBlockRules":
		s.list(w, req, p, s.activeRules())
	case "RulesService.CreateBlockRules":
		s.createRule(w, req, p)
	case "RulesService.UpdateBlockRulesStatus":
		s.statusRule(w, req, p)
	case "OpsService.GetBaseInfo":
		reply(w, 200, req.ID, map[string]any{"cpu": "11%", "memory": "22%", "disk": "33%", "system_uptime": "1d"})
	case "AssetService.GetAgentGroups":
		s.list(w, req, p, []map[string]any{{"agent_uuid": "probe-17", "name": "Synthetic probe"}})
	default:
		s.generic(w, req, p)
	}
}
func number(p map[string]any, key string, fallback int) int {
	n, ok := p[key].(float64)
	if !ok {
		return fallback
	}
	return int(n)
}
func (s *Server) list(w http.ResponseWriter, req request, p map[string]any, all []map[string]any) {
	start := number(p, "offset", 0)
	count := number(p, "count", 200)
	if s.platform && req.Method == "AssetService.GetAssetList" {
		count = number(p, "page_size", 200)
		start = (number(p, "page_num", 1) - 1) * count
	}
	if start < 0 || count < 1 || count > 1000 {
		reject(w, 400)
		return
	}
	if start > len(all) {
		start = len(all)
	}
	end := start + count
	if end > len(all) {
		end = len(all)
	}
	rows := append([]map[string]any{}, all[start:end]...)
	field := "total"
	if s.platform {
		field = "total_count"
	}
	reply(w, 200, req.ID, map[string]any{"code": 0, "data": rows, field: len(all)})
}
func (s *Server) activeRules() []map[string]any {
	rows := []map[string]any{}
	for _, r := range s.rules {
		if r["status"] == 2 {
			rows = append(rows, r)
		}
	}
	return rows
}
func (s *Server) createRule(w http.ResponseWriter, req request, p map[string]any) {
	ips, ok := p["Ips"].([]any)
	if !ok || len(ips) != 1 || p["name"] == nil || number(p, "status", 0) != 2 || p["action"] != "block" {
		reject(w, 400)
		return
	}
	agents, ok := p["agent_ids"].([]any)
	if !ok || len(agents) != 1 || agents[0] != "probe-17" {
		reject(w, 400)
		return
	}
	s.nextID++
	s.rules = append(s.rules, map[string]any{"id": s.nextID, "ips": fmt.Sprint(ips[0]) + ":0", "name": p["name"], "status": 2})
	reply(w, 200, req.ID, map[string]any{"code": 0, "data": map[string]any{"id": s.nextID}})
}
func (s *Server) statusRule(w http.ResponseWriter, req request, p map[string]any) {
	if p["agent_id"] != "probe-17" {
		reject(w, 400)
		return
	}
	for _, r := range s.rules {
		if r["id"] == number(p, "id", 0) {
			r["status"] = number(p, "status", 0)
			reply(w, 200, req.ID, map[string]any{"code": 0})
			return
		}
	}
	reject(w, 404)
}
func (s *Server) generic(w http.ResponseWriter, req request, p map[string]any) {
	name := strings.Split(req.Method, ".")[1]
	if strings.HasPrefix(name, "Create") || strings.HasPrefix(name, "Update") || strings.HasPrefix(name, "Delete") || strings.HasPrefix(name, "Batch") || strings.HasPrefix(name, "Start") || strings.HasPrefix(name, "Cancel") || strings.HasPrefix(name, "Load") {
		reject(w, 501)
		return
	}
	s.list(w, req, p, []map[string]any{})
}
