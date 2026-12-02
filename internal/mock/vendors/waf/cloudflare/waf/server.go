// Package mockvendor models access rules independently from protocol field facts.
package mockvendor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type rule struct {
	ID            string            `json:"id"`
	Mode          string            `json:"mode"`
	Configuration map[string]string `json:"configuration"`
	Notes         string            `json:"notes"`
}

type server struct {
	mu     sync.Mutex
	token  string
	next   int
	rules  []rule
	level  string
	scopes map[string]*server
}

// New includes synthetic inventories only in the declared demo zone. Other scopes start empty.
func New(_ int64, credential string) http.Handler {
	demo := &server{token: credential, level: "medium", rules: []rule{
		{ID: "synthetic-block-1", Mode: "block", Configuration: map[string]string{"target": "ip", "value": "198.51.100.241"}, Notes: "synthetic operator rule"},
		{ID: "synthetic-block-2", Mode: "block", Configuration: map[string]string{"target": "ip", "value": "198.51.100.242"}, Notes: "synthetic operator rule"},
		{ID: "synthetic-allow-1", Mode: "whitelist", Configuration: map[string]string{"target": "ip", "value": "198.51.100.243"}, Notes: "synthetic operator rule"},
		{ID: "synthetic-allow-2", Mode: "whitelist", Configuration: map[string]string{"target": "ip", "value": "198.51.100.244"}, Notes: "synthetic operator rule"},
	}}
	return &server{token: credential, level: "medium", rules: []rule{}, scopes: map[string]*server{"zones/fake-b2-zone": demo}}
}
func reply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer "+s.token {
		reply(w, 401, map[string]any{"success": false})
		return
	}
	path := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(path) < 4 || (path[0] != "zones" && path[0] != "accounts") || path[1] == "" {
		http.NotFound(w, r)
		return
	}
	scope := path[0] + "/" + path[1]
	state := s.scopes[scope]
	if state == nil {
		state = &server{token: s.token, level: "medium", rules: []rule{}}
		s.scopes[scope] = state
	}
	s = state
	if strings.Join(path[2:], "/") == "settings/security_level" {
		s.security(w, r)
		return
	}
	if len(path) < 5 || strings.Join(path[2:5], "/") != "firewall/access_rules/rules" {
		http.NotFound(w, r)
		return
	}
	if len(path) == 6 && r.Method == http.MethodDelete {
		s.remove(w, path[5])
		return
	}
	if len(path) != 5 {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.list(w, r)
	case http.MethodPost:
		s.create(w, r)
	default:
		w.WriteHeader(405)
	}
}
func (s *server) security(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPatch {
		var body struct {
			Value string `json:"value"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || !strings.Contains("|off|essentially_off|low|medium|high|under_attack|", "|"+body.Value+"|") {
			w.WriteHeader(400)
			return
		}
		s.level = body.Value
	} else if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}
	reply(w, 200, map[string]any{"success": true, "result": map[string]string{"value": s.level}})
}
func (s *server) list(w http.ResponseWriter, r *http.Request) {
	rows := []rule{}
	q := r.URL.Query()
	for _, item := range s.rules {
		if q.Get("mode") != "" && item.Mode != q.Get("mode") {
			continue
		}
		if q.Get("configuration.value") != "" && item.Configuration["value"] != q.Get("configuration.value") {
			continue
		}
		rows = append(rows, item)
	}
	total := len(rows)
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("per_page"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 100
	}
	start := min((page-1)*size, total)
	end := min(start+size, total)
	reply(w, 200, map[string]any{"success": true, "result": rows[start:end], "result_info": map[string]int{"total_count": total, "total_pages": (total + size - 1) / size}})
}
func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var item rule
	if json.NewDecoder(r.Body).Decode(&item) != nil || item.Configuration["value"] == "" || item.Configuration["target"] == "" || item.Mode == "" {
		w.WriteHeader(400)
		return
	}
	s.next++
	item.ID = fmt.Sprintf("mock-rule-%d", s.next)
	s.rules = append(s.rules, item)
	reply(w, 200, map[string]any{"success": true, "result": item})
}
func (s *server) remove(w http.ResponseWriter, id string) {
	for i, item := range s.rules {
		if item.ID != id {
			continue
		}
		s.rules = append(s.rules[:i], s.rules[i+1:]...)
		reply(w, 200, map[string]any{"success": true, "result": map[string]string{"id": id}})
		return
	}
	reply(w, 404, map[string]any{"success": false})
}
