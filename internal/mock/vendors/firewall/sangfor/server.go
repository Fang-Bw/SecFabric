// Package sangfor provides independently authored AF/FW protocol fixtures.
package sangfor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
)

type server struct {
	mu                                  sync.Mutex
	credential, token, version          string
	blocked                             []map[string]any
	blockTime                           string
	groups, entries, policies, sessions []map[string]any
}

// New accepts username demo and the supplied password; all addresses come from
// the demo world's seed or its shared external attacker.
func New(seed int64, credential string) http.Handler {
	s := &server{credential: credential, token: fmt.Sprintf("fake-af-session-%d", seed)}
	s.groups = append(s.groups, group("story-deny"))
	s.entries = []map[string]any{entry("10.20.0.10", "WHITE")}
	for i, h := range datasources.World(seed) {
		s.groups = append(s.groups, group(h.Name, h.IP))
		s.policies = append(s.policies, map[string]any{"name": "protect-" + h.Name, "enable": true, "policyType": "INTERNET_ACCESS", "srcZones": []string{"untrust"}, "dstZones": []string{"trust"}})
		s.sessions = append(s.sessions, map[string]any{"id": 100 + i, "policyName": "protect-" + h.Name, "flow0": map[string]any{"srcIp": "203.0.113.66", "dstIp": h.IP, "srcPort": 45100 + i, "dstPort": 443, "proto": 6}})
	}
	return s
}
func group(name string, ips ...string) map[string]any {
	ranges := []any{}
	for _, ip := range ips {
		ranges = append(ranges, map[string]any{"start": ip, "end": ip})
	}
	return map[string]any{"name": name, "businessType": "IP", "addressType": "IPV4", "ipRanges": ranges}
}
func entry(target, kind string) map[string]any {
	return map[string]any{"url": target, "type": kind, "enable": true, "domain": 0, "isDefault": false, "description": "secfabric story", "createTime": "2026-10-07 00:00:00"}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prefix := "/api/v1/namespaces/public/"
	if s.version != "" && strings.HasPrefix(r.URL.Path, "/api/batch/v1/namespaces/public/") {
		prefix = "/api/batch/v1/namespaces/public/"
	}
	if !strings.HasPrefix(r.URL.Path, prefix) {
		respond(w, 404, 1002, "unknown route", "")
		return
	}
	route := strings.TrimPrefix(r.URL.Path, prefix)
	if s.version != "" && !s.nativeRoute(r, route) {
		respond(w, 404, 1002, "unknown version route", "")
		return
	}
	if route == "login" {
		s.login(w, r)
		return
	}
	token, err := r.Cookie("token")
	if err != nil || token.Value != s.token {
		respond(w, 200, 1003, "session required", "")
		return
	}
	if s.version != "" && s.native(w, r, route) {
		return
	}
	switch {
	case route == "keepalive":
		if r.Method != "GET" {
			respond(w, 405, 22, "method not allowed", "")
			return
		}
		respond(w, 200, 0, "ok", 0)
	case route == "logout":
		if r.Method != "POST" {
			respond(w, 405, 22, "method not allowed", "")
			return
		}
		s.token += "-expired"
		respond(w, 200, 0, "ok", map[string]any{"name": "demo"})
	case route == "systemversion":
		if r.Method != "GET" {
			respond(w, 405, 22, "method not allowed", "")
			return
		}
		respond(w, 200, 0, "ok", map[string]any{"version": "mock-reference"}) // Legacy fixture only.
	case route == "ipgroups":
		s.list(w, r, s.groups)
	case strings.HasPrefix(route, "ipgroups/"):
		s.ipgroup(w, r, strings.TrimPrefix(route, "ipgroups/"))
	case route == "whiteblacklist":
		s.whiteblacklist(w, r)
	case strings.HasPrefix(route, "whiteblacklist/"):
		s.removeEntry(w, r, strings.TrimPrefix(route, "whiteblacklist/"))
	case route == "blockiptime" && r.Method == "GET":
		respond(w, 200, 0, "ok", map[string]any{"blockTime": "1d"})
	case strings.HasPrefix(route, "securitys/") && r.Method == "GET":
		name := strings.TrimPrefix(route, "securitys/")
		for _, p := range s.policies {
			if p["name"] == name {
				respond(w, 200, 0, "ok", p)
				return
			}
		}
		respond(w, 200, 1004, "policy not found", nil)
	case route == "securitys":
		s.list(w, r, s.policies)
	case route == "sessions/status" && r.Method == "PATCH":
		s.blockSession(w, r)
	case route == "sessions" && r.Method == "POST" && r.URL.Query().Get("_method") == "get":
		s.querySessions(w, r)
	default:
		respond(w, 404, 1002, "unknown route", "")
	}
}
func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var body struct{ Name, Password string }
	if r.Method != "POST" || !decode(w, r, &body) || body.Name != "demo" || s.credential == "" || body.Password != s.credential {
		respond(w, 200, 22, "invalid credentials", "")
		return
	}
	respond(w, 200, 0, "ok", map[string]any{"name": "demo", "loginResult": map[string]any{"token": s.token}})
}
func (s *server) list(w http.ResponseWriter, r *http.Request, rows []map[string]any) {
	if r.Method != "GET" && !(r.URL.Path == "/api/v1/namespaces/public/sessions" && r.Method == "POST") {
		respond(w, 405, 22, "method not allowed", "")
		return
	}
	start, ok := number(r, "_start", 0, 0)
	if !ok {
		respond(w, 200, 22, "invalid offset", "")
		return
	}
	size, ok := number(r, "_length", 50, 1)
	if !ok || size > 1000 {
		respond(w, 200, 22, "invalid page size", "")
		return
	}
	first := min(start, len(rows))
	end := first + min(size, len(rows)-first)
	respond(w, 200, 0, "ok", map[string]any{"items": rows[first:end], "totalItems": len(rows), "totalPages": (len(rows) + size - 1) / size, "pageNumber": first/size + 1, "pageSize": size, "itemsOffset": start, "itemLength": end - first})
}
func (s *server) ipgroup(w http.ResponseWriter, r *http.Request, name string) {
	index := slices.IndexFunc(s.groups, func(g map[string]any) bool { return g["name"] == name })
	if index < 0 {
		respond(w, 200, 1004, "group not found", "")
		return
	}
	if r.Method == "PATCH" {
		var body struct {
			Obj struct {
				IPRanges []map[string]any `json:"ipRanges"`
			} `json:"obj"`
		}
		if !decode(w, r, &body) || body.Obj.IPRanges == nil {
			respond(w, 200, 22, "invalid group update", "")
			return
		}
		s.groups[index]["ipRanges"] = body.Obj.IPRanges
	} else if r.Method != "GET" {
		respond(w, 405, 22, "method not allowed", "")
		return
	}
	respond(w, 200, 0, "ok", s.groups[index])
}
func (s *server) whiteblacklist(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		s.addEntry(w, r)
		return
	}
	selected := []map[string]any{}
	for _, row := range s.entries {
		if kind := r.URL.Query().Get("type"); kind != "" && row["type"] != kind {
			continue
		}
		if target := r.URL.Query().Get("url"); target != "" && row["url"] != target {
			continue
		}
		selected = append(selected, row)
	}
	s.list(w, r, selected)
}
func (s *server) addEntry(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Obj map[string]any `json:"obj"`
	}
	if !decode(w, r, &body) || body.Obj["url"] == nil {
		respond(w, 200, 22, "invalid entry", "")
		return
	}
	s.entries = append(s.entries, body.Obj)
	respond(w, 200, 0, "ok", body.Obj)
}
func (s *server) removeEntry(w http.ResponseWriter, r *http.Request, target string) {
	if r.Method != "DELETE" {
		respond(w, 405, 22, "method not allowed", "")
		return
	}
	s.entries = slices.DeleteFunc(s.entries, func(row map[string]any) bool { return row["url"] == target })
	respond(w, 200, 0, "ok", map[string]any{"url": target})
}
func number(r *http.Request, key string, fallback, minimum int) (int, bool) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback, true
	}
	v, e := strconv.Atoi(raw)
	return v, e == nil && v >= minimum
}
func decode(w http.ResponseWriter, r *http.Request, out any) bool {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(out) == nil
}
func respond(w http.ResponseWriter, status, code int, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "message": message, "data": data})
}

func (s *server) querySessions(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decode(w, r, &body) || body == nil {
		respond(w, 200, 22, "invalid session filter", "")
		return
	}
	s.list(w, r, s.sessions)
}

func (s *server) blockSession(w http.ResponseWriter, r *http.Request) {
	var in map[string]any
	if !decode(w, r, &in) {
		return
	}
	kept := []map[string]any{}
	for _, row := range s.sessions {
		flow := row["flow0"].(map[string]any)
		same := true
		for _, key := range []string{"srcIp", "dstIp", "proto", "srcPort", "dstPort"} {
			if fmt.Sprint(flow[key]) != fmt.Sprint(in[key]) {
				same = false
			}
		}
		if !same {
			kept = append(kept, row)
		}
	}
	s.sessions = kept
	respond(w, 200, 0, "ok", map[string]any{})
}
