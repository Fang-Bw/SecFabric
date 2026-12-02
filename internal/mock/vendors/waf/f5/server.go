package f5

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
)

type server struct {
	mu       sync.Mutex
	password string
	rows     []map[string]any
	policy   map[string]any
	next     int64
}

// New exposes only independently authored iControl REST fixture shapes.
func New(seed int64, credential string) http.Handler {
	return &server{password: credential, rows: []map[string]any{
		{"id": "synthetic-block-1", "ipAddress": "198.51.100.241", "blockRequests": "always"},
		{"id": "synthetic-block-2", "ipAddress": "198.51.100.242", "blockRequests": "always"},
		{"id": "synthetic-allow-1", "ipAddress": "198.51.100.243", "blockRequests": "never"},
		{"id": "synthetic-allow-2", "ipAddress": "198.51.100.244", "blockRequests": "never"},
	}, policy: map[string]any{"id": "secfabric-policy", "name": "secfabric-deny", "enforcementMode": "blocking", "active": true}, next: seed + 100}
}
func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if status != 204 {
		_ = json.NewEncoder(w).Encode(data)
	}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.URL.Path == "/mgmt/shared/authn/login" && r.Method == http.MethodPost {
		var body struct{ Username, Password, LoginProviderName string }
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.Username == "" || body.Password != s.password || body.LoginProviderName != "tmos" {
			reply(w, 401, nil)
			return
		}
		reply(w, 200, map[string]any{"token": map[string]any{"token": "fake-r13b-token", "name": "fake-token-id"}})
		return
	}
	if r.Header.Get("X-F5-Auth-Token") != "fake-r13b-token" {
		reply(w, 401, nil)
		return
	}
	switch {
	case r.URL.Path == "/mgmt/tm/asm/policies" && r.Method == http.MethodGet:
		reply(w, 200, map[string]any{"items": []any{s.policy, map[string]any{"id": "synthetic-monitor-policy", "name": "synthetic-monitor", "enforcementMode": "transparent", "active": true}}})
	case r.URL.Path == "/mgmt/tm/asm/policies/secfabric-policy" && r.Method == http.MethodPatch:
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			reply(w, 400, nil)
			return
		}
		s.policy["enforcementMode"] = body["enforcementMode"]
		reply(w, 200, s.policy)
	case r.URL.Path == "/mgmt/tm/asm/tasks/apply-policy" && r.Method == http.MethodPost:
		reply(w, 200, map[string]any{"status": "COMPLETED"})
	case strings.HasPrefix(r.URL.Path, "/mgmt/tm/asm/policies/secfabric-policy/whitelist-ips"):
		s.exceptions(w, r)
	case r.URL.Path == "/mgmt/shared/authz/tokens/fake-r13b-token" && r.Method == http.MethodDelete:
		reply(w, 204, nil)
	default:
		reply(w, 404, nil)
	}
}
func (s *server) exceptions(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/mgmt/tm/asm/policies/secfabric-policy/whitelist-ips")
	id = strings.TrimPrefix(id, "/")
	if id == "" && r.Method == http.MethodGet {
		rows := []map[string]any{}
		for _, row := range s.rows {
			rows = append(rows, map[string]any{"id": row["id"], "ipAddress": row["ipAddress"], "blockRequests": row["blockRequests"]})
		}
		reply(w, 200, map[string]any{"items": rows})
		return
	}
	if id == "" && r.Method == http.MethodPost {
		var row map[string]any
		if json.NewDecoder(r.Body).Decode(&row) != nil || row["ipAddress"] == nil {
			reply(w, 400, nil)
			return
		}
		if slices.ContainsFunc(s.rows, func(old map[string]any) bool { return old["ipAddress"] == row["ipAddress"] }) {
			reply(w, 409, nil)
			return
		}
		s.next++
		row["id"] = fmt.Sprintf("exception-%d", s.next)
		s.rows = append(s.rows, row)
		reply(w, 201, row)
		return
	}
	index := slices.IndexFunc(s.rows, func(row map[string]any) bool { return row["id"] == id })
	if index < 0 {
		reply(w, 404, nil)
		return
	}
	switch r.Method {
	case http.MethodDelete:
		s.rows = slices.Delete(s.rows, index, index+1)
		reply(w, 204, nil)
	case http.MethodPatch:
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			reply(w, 400, nil)
			return
		}
		s.rows[index]["blockRequests"] = body["blockRequests"]
		reply(w, 200, s.rows[index])
	default:
		reply(w, 405, nil)
	}
}
