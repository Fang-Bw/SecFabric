// Package mockvendor models native Fortinet objects without preloaded addresses.
package mockvendor

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

type server struct {
	mu        sync.Mutex
	token     string
	addresses map[string]map[string]any
	groups    map[string]map[string]any
}

// New starts with empty object collections.
func New(_ int64, credential string) http.Handler {
	return &server{token: credential, addresses: map[string]map[string]any{}, groups: map[string]map[string]any{}}
}
func output(w http.ResponseWriter, status int, rows any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	s := "success"
	if status != 200 {
		s = "error"
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"status": s, "http_status": status, "results": rows})
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer "+s.token {
		output(w, 401, []any{})
		return
	}
	prefix := "/api/v2/cmdb/firewall/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		http.NotFound(w, r)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, prefix), "/")
	objects := s.addresses
	if parts[0] == "addrgrp" {
		objects = s.groups
	} else if parts[0] != "address" {
		http.NotFound(w, r)
		return
	}
	if len(parts) > 2 {
		s.member(w, r, parts)
		return
	}
	var body map[string]any
	if r.Method == "POST" || r.Method == "PUT" {
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			output(w, 400, []any{})
			return
		}
	}
	if len(parts) == 1 {
		name, _ := body["name"].(string)
		if r.Method != "POST" || name == "" {
			output(w, 400, []any{})
			return
		}
		if _, ok := objects[name]; ok {
			output(w, 409, []any{})
			return
		}
		objects[name] = body
		output(w, 200, []any{})
		return
	}
	name := parts[1]
	item, found := objects[name]
	if !found {
		output(w, 404, []any{})
		return
	}
	switch r.Method {
	case "GET":
		output(w, 200, []any{item})
	case "DELETE":
		delete(objects, name)
		output(w, 200, []any{})
	case "PUT":
		if body["name"] != name {
			output(w, 400, []any{})
			return
		}
		objects[name] = body
		output(w, 200, []any{})
	default:
		output(w, 405, []any{})
	}
}
func (s *server) member(w http.ResponseWriter, r *http.Request, parts []string) {
	if parts[0] != "addrgrp" || parts[2] != "member" {
		http.NotFound(w, r)
		return
	}
	group, found := s.groups[parts[1]]
	if !found {
		output(w, 404, []any{})
		return
	}
	members, _ := group["member"].([]any)
	if len(parts) == 3 && r.Method == "POST" {
		var m map[string]any
		if json.NewDecoder(r.Body).Decode(&m) != nil {
			output(w, 400, []any{})
			return
		}
		name, _ := m["name"].(string)
		if _, ok := s.addresses[name]; !ok {
			output(w, 404, []any{})
			return
		}
		group["member"] = append(members, m)
		output(w, 200, []any{})
		return
	}
	if len(parts) != 4 || r.Method != "DELETE" {
		output(w, 405, []any{})
		return
	}
	kept := []any{}
	for _, m := range members {
		v, _ := m.(map[string]any)
		if v["name"] != parts[3] {
			kept = append(kept, m)
		}
	}
	group["member"] = kept
	output(w, 200, []any{})
}
