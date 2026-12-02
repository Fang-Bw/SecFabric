// Package mockvendor implements an independent, empty-state Venus MAF simulator.
package mockvendor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"sync"
)

type server struct {
	mu       sync.Mutex
	password string
	sites    map[int]map[string]any
	next     int
}

// New accepts only fake test credentials and never seeds appliance data.
func New(_ int64, credential string) http.Handler {
	return &server{password: credential, sites: map[int]map[string]any{}, next: 1}
}
func reply(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "data": data})
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.URL.Path == "/api/v3/login" && r.Method == "POST" {
		s.login(w, r)
		return
	}
	if r.Header.Get("authorization") != s.password+"-session" || r.Header.Get("device-type") != "api" || r.Header.Get("auth-token") != "CMCC_NFV" {
		w.WriteHeader(401)
		reply(w, 2, nil)
		return
	}
	switch r.Method + " " + r.URL.Path {
	case "GET /api/v3/protect/vs/find":
		s.list(w, r)
	case "POST /api/v3/protect/vs/add":
		s.create(w, r)
	case "POST /api/v3/protect/vs/delete":
		s.remove(w, r)
	default:
		w.WriteHeader(404)
		reply(w, 4, nil)
	}
}
func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var b map[string]string
	sum := sha256.Sum256([]byte(s.password))
	if json.NewDecoder(r.Body).Decode(&b) != nil || b["username"] != "demo" || b["password"] != hex.EncodeToString(sum[:]) || r.Header.Get("device-type") != "api" {
		reply(w, 2, nil)
		return
	}
	reply(w, 0, map[string]any{"authorization": s.password + "-session"})
}
func (s *server) list(w http.ResponseWriter, r *http.Request) {
	page, e := strconv.Atoi(r.URL.Query().Get("page"))
	limit, e2 := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if e != nil || e2 != nil || page < 1 || limit < 1 || limit > 100 {
		reply(w, 4, nil)
		return
	}
	ids := []int{}
	for id, site := range s.sites {
		if name := r.URL.Query().Get("name"); name == "" || site["name"] == name {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	rows := []any{}
	start := (page - 1) * limit
	for i, id := range ids {
		if i >= start && i < start+limit {
			rows = append(rows, s.sites[id])
		}
	}
	reply(w, 0, map[string]any{"list": rows, "total": len(ids), "page": page, "pageSize": limit})
}
func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var b map[string]any
	if json.NewDecoder(r.Body).Decode(&b) != nil || b["name"] == nil || b["ip"] == nil || b["upstream"] == nil {
		reply(w, 4, nil)
		return
	}
	for _, site := range s.sites {
		if site["name"] == b["name"] {
			reply(w, 9, nil)
			return
		}
	}
	b["id"] = s.next
	s.sites[s.next] = b
	s.next++
	reply(w, 0, nil)
}
func (s *server) remove(w http.ResponseWriter, r *http.Request) {
	var entries []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	if json.NewDecoder(r.Body).Decode(&entries) != nil || len(entries) != 1 {
		reply(w, 4, nil)
		return
	}
	entry := entries[0]
	site, ok := s.sites[entry.ID]
	if !ok || (entry.Name != "" && site["name"] != entry.Name) {
		reply(w, 9, nil)
		return
	}
	delete(s.sites, entry.ID)
	reply(w, 0, nil)
}
