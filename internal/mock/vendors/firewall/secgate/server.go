// Package secgate simulates the documented SecGate RPC envelope using synthetic data.
package secgate

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
)

type server struct {
	credential string
	seed       int64
	mu         sync.RWMutex
	rows       []map[string]any
	policyRows []map[string]any
	sessions   map[string]bool
}

// New returns a deterministic inventory with authenticated, per-login sessions.
// The simulator username is demo; credential supplies its password.
func New(seed int64, credential string) http.Handler {
	s := &server{credential: credential, seed: seed, sessions: map[string]bool{}}
	s.rows = s.initialBlacklist("")
	s.policyRows = s.initialPolicies()
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		send(w, 405, map[string]any{"head": head(2, "POST required")})
		return
	}
	if r.URL.Path == "/v1.0/login" {
		s.login(w, r)
		return
	}
	if r.URL.Path != "/v1.0/rest/" && r.URL.Path != "/v1.0/out" {
		send(w, 404, map[string]any{"head": head(404, "unknown endpoint")})
		return
	}
	token, err := r.Cookie("token")
	if err != nil || !s.authenticated(token.Value) {
		send(w, 401, map[string]any{"head": head(1, "unauthorized")})
		return
	}
	if r.URL.Path == "/v1.0/out" {
		s.mu.Lock()
		delete(s.sessions, token.Value)
		s.mu.Unlock()
		send(w, 200, map[string]any{"head": head(0, "ok")})
		return
	}
	var entries []rpcEntry
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&entries) != nil || len(entries) != 1 || len(r.URL.Query()) != 0 {
		send(w, 200, map[string]any{"head": head(2, "invalid envelope")})
		return
	}
	entry := entries[0]
	switch entry.Head.Module + "/" + entry.Head.Function {
	case "addr_blacklist/add_blacklist_ip", "addr_blacklist/del_blacklist_by_id":
		s.changeBlacklist(w, entry)
	case "addr_blacklist/get_blacklist_config":
		s.queryBlacklist(w, entry)
	case "sec_policy/get_sec_policy":
		s.queryPolicies(w, entry)
	case "obj_address/set_obj_addr_conf", "sec_policy/set_sec_policy", "sec_policy/set_move_sec_policy_pri":
		s.administrativeRequest(w, entry)
	default:
		send(w, 200, map[string]any{"head": head(3, "unknown function")})
	}
}

type rpcEntry struct {
	Head rpcHead         `json:"head"`
	Body json.RawMessage `json:"body"`
}
type rpcHead struct {
	Module   string `json:"module"`
	Function string `json:"function"`
	Page     int    `json:"page_index"`
	Size     int    `json:"page_size"`
}

func (s *server) queryBlacklist(w http.ResponseWriter, entry rpcEntry) {
	var body struct {
		Filter struct {
			Search string `json:"search_key"`
		} `json:"addr_blacklist_cp"`
	}
	if json.Unmarshal(entry.Body, &body) != nil {
		send(w, 200, map[string]any{"head": head(2, "invalid filter")})
		return
	}
	rows := s.blacklist(body.Filter.Search)
	sendRows(w, entry.Head.Module, entry.Head.Function, rows, len(rows), -1, -1)
}
func (s *server) queryPolicies(w http.ResponseWriter, entry rpcEntry) {
	var body struct {
		Policies []struct {
			Name string `json:"name"`
		} `json:"sec_policy"`
	}
	if json.Unmarshal(entry.Body, &body) != nil || entry.Head.Page < 1 || entry.Head.Size < 1 {
		send(w, 200, map[string]any{"head": head(2, "invalid page")})
		return
	}
	names := map[string]bool{}
	for _, policy := range body.Policies {
		if policy.Name != "" {
			names[policy.Name] = true
		}
	}
	rows := s.policies(names)
	start := len(rows)
	if entry.Head.Page-1 <= len(rows)/entry.Head.Size {
		start = min((entry.Head.Page-1)*entry.Head.Size, len(rows))
	}
	end := start + min(entry.Head.Size, len(rows)-start)
	sendRows(w, entry.Head.Module, entry.Head.Function, rows[start:end], len(rows), entry.Head.Page, entry.Head.Size)
}

func (s *server) authenticated(token string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sessions[token]
}
func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil || in.Username != "demo" || in.Password != s.credential {
		send(w, 200, map[string]any{"success": false, "result": map[string]any{"error_code": "auth_failed"}})
		return
	}
	var entropy [24]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		send(w, 500, map[string]any{"head": head(3, "session unavailable")})
		return
	}
	token := hex.EncodeToString(entropy[:])
	s.mu.Lock()
	s.sessions[token] = true
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "PHPSESSID", Value: "sf-" + token, Path: "/", HttpOnly: true})
	http.SetCookie(w, &http.Cookie{Name: "token", Value: token, Path: "/", HttpOnly: true})
	send(w, 200, map[string]any{"success": true, "result": map[string]any{"error_code": "success", "token": token}})
}
func (s *server) initialBlacklist(filter string) []map[string]any {
	rows := []map[string]any{}
	victim := datasources.World(s.seed)[0]
	for _, ip := range []string{"198.51.100.44"} {
		if filter != "" && !strings.Contains(ip, filter) {
			continue
		}
		rows = append(rows, map[string]any{"ip_start": ip, "ip_end": ip, "enable": "enable", "desc": "Protect " + victim.Name + " (" + victim.IP + ")", "schedule": "always"})
	}
	return rows
}
func (s *server) initialPolicies() []map[string]any {
	rows := []map[string]any{}
	for i, h := range datasources.World(s.seed) {
		name := fmt.Sprintf("protect-host-%02d", i)
		rows = append(rows, map[string]any{"name": name, "action": "deny", "state": "enable", "src_zone": "external", "dst_zone": "internal", "desc": "Protect " + h.Name + " (" + h.IP + ") from 203.0.113.66"})
	}
	return rows
}

func (s *server) policies(names map[string]bool) []map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows := []map[string]any{}
	for _, row := range s.policyRows {
		if len(names) == 0 || names[row["name"].(string)] {
			rows = append(rows, row)
		}
	}
	return rows
}
func head(code int, message string) map[string]any {
	return map[string]any{"error_code": code, "error_string": message}
}
func sendRows(w http.ResponseWriter, module, function string, rows []map[string]any, total, page, size int) {
	h := head(0, "ok")
	h["module"] = module
	h["function"] = function
	h["total"] = total
	h["page_index"] = page
	h["page_size"] = size
	send(w, 200, map[string]any{"head": h, "data": rows})
}
func send(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *server) blacklist(filter string) []map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows := []map[string]any{}
	for _, row := range s.rows {
		if filter == "" || strings.Contains(row["ip_start"].(string), filter) {
			rows = append(rows, row)
		}
	}
	return rows
}
