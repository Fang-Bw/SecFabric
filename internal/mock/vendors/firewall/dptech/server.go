// Package dptech supplies an independently authored Basic-auth firewall fixture.
package dptech

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
)

const base = "/func/web_main/api/"
const addressPath = base + "netaddr/netaddr_obj/netaddrobjlist"
const policyPath = base + "pf_policy/pf_policy/pf_policy/securitypolicylist"
const filterPath = base + "system/sysinfolist/pfInEfList"

type server struct {
	mu               sync.Mutex
	credential       string
	enabled          string
	groups, policies []map[string]any
}

func New(seed int64, credential string) http.Handler {
	s := &server{credential: credential, enabled: "true", groups: []map[string]any{{"name": "secfabric-deny", "ip": "198.51.100.241/32,198.51.100.242/32", "desc": "secfabric managed"}}, policies: []map[string]any{{"name": "secfabric-deny", "enabled": "1", "action": "deny", "sourceIpObjects": "secfabric-deny"}}}
	for _, h := range datasources.World(seed) {
		s.groups = append(s.groups, map[string]any{"name": h.Name, "ip": h.IP + "/32", "desc": "world inventory"})
	}
	return s
}
func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
func reject(w http.ResponseWriter, status int) { reply(w, status, map[string]any{"ret": "-1"}) }
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, password, ok := r.BasicAuth()
	if !ok || user != "demo" || password != s.credential {
		reject(w, 401)
		return
	}
	if r.URL.Path == filterPath {
		s.filter(w, r)
		return
	}
	if r.URL.Path != addressPath && r.URL.Path != policyPath {
		reject(w, 404)
		return
	}
	if r.Method == "GET" {
		s.list(w, r)
		return
	}
	if r.Method != "POST" && r.Method != "PUT" && r.Method != "DELETE" {
		reject(w, 405)
		return
	}
	s.mutate(w, r)
}
func (s *server) filter(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		reply(w, 200, map[string]any{"ret": "0", "pfInEfList": map[string]any{"enable": s.enabled, "ipVersion": "4"}})
		return
	}
	var body struct {
		Filter map[string]string `json:"pfInEfList"`
	}
	if r.Method != "PUT" || json.NewDecoder(r.Body).Decode(&body) != nil || body.Filter["ipVersion"] != "4" {
		reject(w, 400)
		return
	}
	s.enabled = body.Filter["enable"]
	reply(w, 200, map[string]any{"ret": "0"})
}
func (s *server) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("ipVersion") != "4" || q.Get("vsysName") != "PublicSystem" {
		reject(w, 400)
		return
	}
	key, inventory, field := "netaddrobjlist", s.groups, "searchValue"
	if r.URL.Path == policyPath {
		key, inventory, field = "securitypolicylist", s.policies, "name"
	}
	rows := matchingInventory(inventory, q.Get(field), key == "netaddrobjlist")
	reply(w, 200, map[string]any{"ret": "0", key: rows})
}
func (s *server) mutate(w http.ResponseWriter, r *http.Request) {
	var body map[string]map[string]any
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		reject(w, 400)
		return
	}
	key := "netaddrobjlist"
	rows := &s.groups
	if r.URL.Path == policyPath {
		key = "securitypolicylist"
		rows = &s.policies
	}
	item := body[key]
	if item["ipVersion"] != "4" || item["vsysName"] != "PublicSystem" {
		reject(w, 400)
		return
	}
	name, ok := item["name"].(string)
	if !ok || name == "" {
		reject(w, 400)
		return
	}
	target := name
	if r.Method == "PUT" {
		target, _ = item["oldName"].(string)
	}
	replacement := map[string]any{"name": name, "ip": item["ip"], "desc": item["desc"]}
	if key == "securitypolicylist" {
		source := item["sourceIpObjects"]
		if r.Method == "POST" {
			source = item["sourceIpGroups"]
		}
		replacement = map[string]any{"name": name, "enabled": item["enabled"], "action": item["action"], "sourceIpObjects": source}
	}
	index := slices.IndexFunc(*rows, func(row map[string]any) bool { return row["name"] == target })
	if r.Method == "POST" && index >= 0 {
		reject(w, 409)
		return
	}
	if r.Method == "PUT" && index < 0 {
		reject(w, 404)
		return
	}
	switch r.Method {
	case "POST":
		*rows = append(*rows, replacement)
	case "PUT":
		(*rows)[index] = replacement
	case "DELETE":
		if index >= 0 {
			*rows = slices.Delete(*rows, index, index+1)
		}
	}
	reply(w, 200, map[string]any{"ret": "0"})
}

func matchingInventory(inventory []map[string]any, name string, substring bool) []any {
	rows := []any{}
	for _, row := range inventory {
		item, _ := row["name"].(string)
		if item == name || (substring && strings.Contains(item, name)) {
			rows = append(rows, row)
		}
	}
	return rows
}
