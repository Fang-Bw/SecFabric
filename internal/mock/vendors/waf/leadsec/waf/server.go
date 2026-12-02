// Package mockvendor models the observed rule-administration wire fields.
package mockvendor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
)

type server struct {
	mu               sync.Mutex
	password, family string
	addresses        map[string]map[string]any
	rules            map[string]map[string]map[string]any
	priority         map[string]any
}

// New includes two synthetic rules in each Leadsec inventory.
func New(_ int64, credential string) http.Handler {
	s := Family("leadsec", credential).(*server)
	for _, kind := range []string{"blacklist", "whitelist"} {
		for i := 0; i < 2; i++ {
			name := fmt.Sprintf("synthetic-%s-%d", kind, i+1)
			address := fmt.Sprintf("198.51.100.%d", 241+i)
			if kind == "whitelist" {
				address = fmt.Sprintf("198.51.100.%d", 243+i)
			}
			s.addresses[name] = map[string]any{"name": name, "desc": "synthetic address object", "item": []any{map[string]any{"type": 0, "host": address, "net": "", "range1": "", "range2": ""}}}
			s.rules[kind][name] = map[string]any{"name": name, "if_in": "any", "src_addrobj": name, "dst_addrobj": "any", "dst_servobj": "any", "log": 1, "log_level": 4, "enable": 1, "week_day": "1,2,3,4,5,6,7", "day_enable_time": "00:00-23:59", "set_periodic": 0}
		}
	}
	return s
}

// Family selects the separate Qiming request shapes; no vendor code is reused.
func Family(family, password string) http.Handler {
	return &server{password: password, family: family, addresses: map[string]map[string]any{}, rules: map[string]map[string]map[string]any{"blacklist": {}, "whitelist": {}}, priority: map[string]any{"blacklist": 1, "whitelist": 1}}
}
func emit(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	code := 0
	if status != 200 {
		code = status
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "data": data})
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var body map[string]any
	if r.Method == "POST" {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
			emit(w, 400, nil)
			return
		}
	}
	if r.URL.Path == "/api/mgr/login" && r.Method == "POST" {
		s.login(w, body)
		return
	}
	cookie, err := r.Cookie("SID")
	if err != nil || cookie.Value != "fake-b2-sid" || r.Header.Get("Authorization") != "fake-b2-session" {
		emit(w, 401, nil)
		return
	}
	if r.URL.Path == "/login/logout" && r.Method == "POST" {
		emit(w, 200, map[string]any{})
		return
	}
	if r.URL.Path == "/addressobject/addAddrObj" && r.Method == "POST" {
		name, _ := body["name"].(string)
		if name == "" {
			emit(w, 400, nil)
			return
		}
		s.addresses[name] = body
		emit(w, 200, map[string]any{})
		return
	}
	if r.URL.Path == "/blacklist/add" && r.Method == "GET" {
		rows := orderedRows(s.addresses)
		emit(w, 200, map[string]any{"if_in": []string{"any"}, "servobj": []string{"any"}, "addr": map[string]any{"obj": rows}})
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	rules, ok := s.rules[parts[0]]
	if !ok {
		http.NotFound(w, r)
		return
	}
	if len(parts) == 1 && r.Method == "GET" {
		rows := orderedRows(rules)
		emit(w, 200, map[string]any{"enable": s.priority[parts[0]], "blacklist": rows})
		return
	}
	if len(parts) != 2 || r.Method != "POST" {
		emit(w, 405, nil)
		return
	}
	s.mutate(w, parts[0], parts[1], body)
}
func (s *server) login(w http.ResponseWriter, body map[string]any) {
	hash := sha256.Sum256([]byte(s.password))
	digest := hex.EncodeToString(hash[:])
	valid := body["username"] == "demo" && body["password"] == digest
	if s.family == "qiming" {
		valid = valid && body["name"] == "demo" && body["password_sha256"] == digest
	}
	if !valid {
		emit(w, 401, nil)
		return
	}
	w.Header().Set("Set-Cookie", "SID=fake-b2-sid; Path=/; HttpOnly")
	emit(w, 200, map[string]any{"authorization": "fake-b2-session"})
}
func (s *server) mutate(w http.ResponseWriter, kind, action string, body map[string]any) {
	rules := s.rules[kind]
	name, _ := body["name"].(string)
	if action == "setpriority" {
		s.priority[kind] = body["priority"]
		emit(w, 200, map[string]any{})
		return
	}
	if name == "" {
		emit(w, 400, nil)
		return
	}
	switch action {
	case "add_submit":
		if rules[name] != nil {
			emit(w, 409, nil)
			return
		}
		rules[name] = body
	case "edit_submit":
		if rules[name] == nil {
			emit(w, 404, nil)
			return
		}
		rules[name] = body
	case "delete":
		if rules[name] == nil {
			emit(w, 404, nil)
			return
		}
		delete(rules, name)
	case "enableItem":
		if rules[name] == nil {
			emit(w, 404, nil)
			return
		}
		rules[name]["enable"] = body["enable"]
	default:
		emit(w, 404, nil)
		return
	}
	emit(w, 200, map[string]any{})
}

func orderedRows(objects map[string]map[string]any) []any {
	names := make([]string, 0, len(objects))
	for name := range objects {
		names = append(names, name)
	}
	slices.Sort(names)
	rows := make([]any, 0, len(names))
	for _, name := range names {
		rows = append(rows, objects[name])
	}
	return rows
}
