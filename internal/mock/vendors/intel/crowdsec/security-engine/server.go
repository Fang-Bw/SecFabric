// Package mockvendor implements an isolated CrowdSec LAPI simulator.
package mockvendor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
)

type simulator struct {
	mu         sync.Mutex
	credential string
	token      string
	loggedIn   bool
	next       int
	alerts     map[string]map[string]any
	decisions  map[string]map[string]any
}

// New includes unrelated inventory records; story targets are only added by requests.
func New(seed int64, credential string) http.Handler {
	s := &simulator{credential: credential, token: fmt.Sprintf("fake-b1-crowdsec-session-%d", seed), next: 1, alerts: map[string]map[string]any{}, decisions: map[string]map[string]any{}}
	for i, ip := range []string{"192.0.2.240", "192.0.2.241"} {
		id := fmt.Sprint(10000 + i)
		d := map[string]any{"id": 10000 + i, "scope": "ip", "value": ip, "type": "ban", "duration": "24h", "origin": "crowdsec", "scenario": "synthetic-inventory"}
		s.decisions[id] = d
		s.alerts[id] = map[string]any{"id": 10000 + i, "uuid": "synthetic-inventory-" + id, "scenario": "synthetic-inventory", "message": "Synthetic inventory alert", "source": map[string]any{"ip": ip, "scope": "ip", "value": ip}, "start_at": "2026-10-07T12:00:00Z", "stop_at": "2026-10-07T12:00:00Z", "created_at": "2026-10-07T12:00:00Z", "decisions": []any{d}}
	}
	return s
}
func reply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func fail(w http.ResponseWriter, status int) {
	reply(w, status, map[string]string{"message": http.StatusText(status)})
}
func (s *simulator) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !known(r) {
		fail(w, 404)
		return
	}
	if r.Method == "POST" && r.URL.Path == "/v1/watchers/login" {
		s.login(w, r)
		return
	}
	bouncer := r.Method == "GET" && r.URL.Path == "/v1/decisions" && r.Header.Get("X-Api-Key") == s.credential
	if !bouncer && (!s.loggedIn || r.Header.Get("Authorization") != "Bearer "+s.token) {
		fail(w, 401)
		return
	}
	s.dispatch(w, r)
}
func known(r *http.Request) bool {
	switch r.URL.Path {
	case "/v1/watchers/login":
		return r.Method == "POST"
	case "/v1/alerts":
		return r.Method == "GET" || r.Method == "POST"
	case "/v1/decisions":
		return r.Method == "GET" || r.Method == "DELETE"
	}
	return r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/v1/alerts/") || r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/v1/decisions/")
}
func (s *simulator) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Machine  string `json:"machine_id"`
		Password string `json:"password"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.Machine == "" {
		fail(w, 400)
		return
	}
	if body.Password != s.credential {
		fail(w, 401)
		return
	}
	s.loggedIn = true
	reply(w, 200, map[string]string{"token": s.token})
}
func (s *simulator) dispatch(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	switch {
	case r.Method == "POST":
		s.create(w, r)
	case r.Method == "DELETE":
		s.remove(w, r)
	case path == "/v1/decisions":
		reply(w, 200, s.matching(r))
	case path == "/v1/alerts":
		rows := []any{}
		for _, key := range sortedKeys(s.alerts) {
			a := s.alerts[key]
			if matchesAlert(a, r.URL.Query().Get("ip")) {
				rows = append(rows, a)
			}
		}
		reply(w, 200, rows)
	default:
		a, ok := s.alerts[strings.TrimPrefix(path, "/v1/alerts/")]
		if !ok {
			fail(w, 404)
			return
		}
		reply(w, 200, a)
	}
}
func matchesAlert(a map[string]any, ip string) bool {
	source, _ := a["source"].(map[string]any)
	return ip == "" || source["ip"] == ip
}
func (s *simulator) matching(r *http.Request) []any {
	out := []any{}
	q := r.URL.Query()
	for _, key := range sortedKeys(s.decisions) {
		d := s.decisions[key]
		if matchesDecision(d, q.Get("ip"), q.Get("type")) {
			out = append(out, d)
		}
	}
	return out
}
func sortedKeys(rows map[string]map[string]any) []string {
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
func matchesDecision(d map[string]any, ip, kind string) bool {
	return (ip == "" || d["value"] == ip) && (kind == "" || d["type"] == kind)
}
func (s *simulator) create(w http.ResponseWriter, r *http.Request) {
	var list []map[string]any
	if json.NewDecoder(r.Body).Decode(&list) != nil || len(list) != 1 {
		fail(w, 400)
		return
	}
	a := list[0]
	raw, ok := a["decisions"].([]any)
	if !ok || len(raw) != 1 {
		fail(w, 400)
		return
	}
	d, ok := raw[0].(map[string]any)
	if !ok || d["value"] == nil || d["value"] == "" || d["scope"] != "ip" || d["type"] == nil {
		fail(w, 400)
		return
	}
	id := fmt.Sprint(s.next)
	s.next++
	a["id"] = s.next
	alertID := fmt.Sprint(s.next)
	s.next++
	d["id"] = json.Number(id)
	a["uuid"] = "b1-alert-" + alertID
	a["created_at"] = a["start_at"]
	s.decisions[id] = d
	s.alerts[alertID] = a
	reply(w, 201, []string{alertID})
}
func (s *simulator) remove(w http.ResponseWriter, r *http.Request) {
	count := 0
	if r.URL.Path != "/v1/decisions" {
		id := strings.TrimPrefix(r.URL.Path, "/v1/decisions/")
		if _, ok := s.decisions[id]; ok {
			delete(s.decisions, id)
			count = 1
		}
		reply(w, 200, map[string]string{"nbDeleted": fmt.Sprint(count)})
		return
	}
	ip := r.URL.Query().Get("ip")
	if ip == "" {
		fail(w, 400)
		return
	}
	for id, d := range s.decisions {
		if d["value"] == ip {
			delete(s.decisions, id)
			count++
		}
	}
	reply(w, 200, map[string]string{"nbDeleted": fmt.Sprint(count)})
}
