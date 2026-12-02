// Package hillstone implements local fixtures for versioned firewall protocols.
package hillstone

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
)

type server struct {
	mu                         sync.Mutex
	version, credential, token string
	groups                     map[string]map[string]any
}

// New keeps each device independent while deriving inventory from the shared world.
func New(version string, seed int64, credential string) http.Handler {
	s := &server{version: version, credential: credential, token: fmt.Sprintf("fake-hillstone-%d", seed), groups: map[string]map[string]any{}}
	s.groups["secfabric-deny"] = map[string]any{"name": "secfabric-deny", "ip": []any{
		map[string]any{"ip_addr": "198.51.100.241", "netmask": "32", "flag": 0},
		map[string]any{"ip_addr": "198.51.100.242", "netmask": "32", "flag": 0},
	}}
	for _, host := range datasources.World(seed) {
		s.groups[host.Name] = map[string]any{"name": host.Name, "ip": []any{map[string]any{"ip_addr": host.IP, "netmask": "32", "flag": 0}}}
	}
	return s
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
func reject(w http.ResponseWriter, status int) { reply(w, status, map[string]any{"success": false}) }
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prefix := "/rest/doc"
	if s.version == "r10" {
		prefix = "/rest/api"
	}
	if r.URL.Path == prefix+"/login" {
		s.login(w, r)
		return
	}
	if r.URL.Path != prefix+"/addrbook" {
		reject(w, 404)
		return
	}
	if !s.authorized(r) {
		reject(w, 401)
		return
	}
	switch r.Method {
	case "GET":
		s.query(w, r)
	case "POST", "PUT":
		s.write(w, r)
	default:
		reject(w, 405)
	}
}
func (s *server) authorized(r *http.Request) bool {
	expected := map[string]string{"token": s.token, "role": "admin", "vsysId": "0", "fromrootvsys": "true", "username": "demo", "lang": "zh_CN"}
	for key, value := range expected {
		c, err := r.Cookie(key)
		if err != nil || c.Value != value {
			return false
		}
	}
	return strings.HasPrefix(r.Header.Get("Content-Type"), "text/plain")
}
func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&body) != nil {
		reject(w, 400)
		return
	}
	password := s.credential
	if s.version == "r4" {
		password = base64.StdEncoding.EncodeToString([]byte(password))
	}
	if body["userName"] != "demo" || body["password"] != password || body["lang"] != "zh_CN" {
		reject(w, 401)
		return
	}
	if s.version == "r4" && (body["ifVsysId"] != "0" || body["vrId"] != "1") {
		reject(w, 400)
		return
	}
	if s.version != "r4" && (body["encodeUserName"] != "0" || body["encodePassword"] != "0") {
		reject(w, 400)
		return
	}
	reply(w, 200, map[string]any{"success": true, "result": []any{map[string]any{"token": s.token, "role": "admin", "vsysId": "0", "fromrootvsys": "true"}}})
}
func (s *server) query(w http.ResponseWriter, r *http.Request) {
	var query struct {
		Conditions         []struct{ Field, Value string }
		Start, Limit, Page int
	}
	if json.Unmarshal([]byte(r.URL.Query().Get("query")), &query) != nil || len(query.Conditions) != 1 || query.Conditions[0].Field != "name" || query.Limit < 1 {
		reject(w, 400)
		return
	}
	rows := []any{}
	if item, ok := s.groups[query.Conditions[0].Value]; ok && query.Start == 0 && s.version != "r4" {
		rows = append(rows, item)
	}
	reply(w, 200, map[string]any{"success": true, "result": rows})
}
func (s *server) write(w http.ResponseWriter, r *http.Request) {
	var groups []map[string]any
	if json.NewDecoder(r.Body).Decode(&groups) != nil || len(groups) == 0 {
		reject(w, 400)
		return
	}
	for _, g := range groups {
		if _, ok := g["name"].(string); !ok {
			reject(w, 400)
			return
		}
		if _, ok := g["ip"].([]any); !ok {
			reject(w, 400)
			return
		}
	}
	for _, g := range groups {
		s.groups[g["name"].(string)] = g
	}
	reply(w, 200, map[string]any{"success": true, "result": groups})
}
