// Package mockvendor implements independent fixtures from Venus IPS protocol facts.
package mockvendor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type server struct {
	mu         sync.Mutex
	seed       int64
	credential string
	token      string
	next       int
	block      []map[string]any
	white      []map[string]any
	config     map[string]any
}

func New(seed int64, credential string) http.Handler {
	return &server{seed: seed, credential: credential, block: []map[string]any{}, white: []map[string]any{}, config: map[string]any{}}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var body any
	if r.Body != nil && r.ContentLength != 0 {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
			reply(w, 400, nil)
			return
		}
	}
	if r.URL.Path == "/api/v3/login" && r.Method == "POST" {
		s.login(w, body)
		return
	}
	if s.token == "" || r.Header.Get("Authorization") != "Bearer "+s.token || r.Header.Get("Device-Type") != "SOC" {
		reply(w, 401, nil)
		return
	}
	if !routes[r.Method+" "+r.URL.Path] {
		reply(w, 404, nil)
		return
	}
	if r.URL.Path == "/api/v3/block_policy" {
		s.policy(w, r.Method, body, &s.block)
		return
	}
	if r.URL.Path == "/api/v3/white_policy" {
		s.policy(w, r.Method, body, &s.white)
		return
	}
	if r.URL.Path == "/api/v3/block_policy/batch" {
		s.batch(w, body)
		return
	}
	if r.Method != http.MethodGet {
		s.config[r.URL.Path] = body
		reply(w, 0, body)
		return
	}
	switch r.URL.Path {
	case "/api/v3/license":
		reply(w, 0, map[string]any{"license_list": []any{map[string]any{"name": "fixture-feature", "enable": 2}}})
	case "/api/v3/software_status":
		reply(w, 0, map[string]any{"version": "V6079", "status": 1})
	case "/api/v3/sys_resource_info":
		reply(w, 0, []any{map[string]any{"device_type": 1, "cpu_usage": "21"}})
	default:
		value := s.config[r.URL.Path]
		if value == nil {
			value = map[string]any{}
		}
		reply(w, 0, value)
	}
}

func (s *server) login(w http.ResponseWriter, body any) {
	object, ok := body.(map[string]any)
	hash := sha256.Sum256([]byte(s.credential))
	if !ok || object["username"] != "demo" || object["password"] != hex.EncodeToString(hash[:]) {
		reply(w, 401, nil)
		return
	}
	s.token = fmt.Sprintf("fake-ips-session-%d", s.seed)
	reply(w, 0, map[string]any{"authorization": s.token})
}

func (s *server) policy(w http.ResponseWriter, method string, body any, rows *[]map[string]any) {
	if method == http.MethodGet {
		key := "block_policy"
		if rows == &s.white {
			key = "white_policy"
		}
		reply(w, 0, map[string]any{key: *rows})
		return
	}
	object, ok := body.(map[string]any)
	if !ok {
		reply(w, 400, nil)
		return
	}
	if method == http.MethodDelete {
		s.remove(w, object, rows)
		return
	}
	if method != http.MethodPost {
		reply(w, 405, nil)
		return
	}
	s.next++
	object["id"] = fmt.Sprintf("fake-policy-%d", s.next)
	*rows = append(*rows, object)
	reply(w, 0, map[string]any{"id": object["id"]})
}
func (s *server) remove(w http.ResponseWriter, body map[string]any, rows *[]map[string]any) {
	id, ok := body["id"].(string)
	if !ok || id == "" {
		reply(w, 400, nil)
		return
	}
	for i, row := range *rows {
		if row["id"] == id {
			*rows = append((*rows)[:i], (*rows)[i+1:]...)
			reply(w, 0, map[string]any{})
			return
		}
	}
	reply(w, 404, nil)
}
func (s *server) batch(w http.ResponseWriter, body any) {
	items, ok := body.([]any)
	if !ok {
		reply(w, 400, nil)
		return
	}
	for _, item := range items {
		if _, ok := item.(map[string]any); !ok {
			reply(w, 400, nil)
			return
		}
	}
	ids := []string{}
	for _, item := range items {
		row := item.(map[string]any)
		s.next++
		id := fmt.Sprintf("fake-policy-%d", s.next)
		row["id"] = id
		s.block = append(s.block, row)
		ids = append(ids, id)
	}
	reply(w, 0, map[string]any{"ids": ids})
}
func reply(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	if code != 0 {
		w.WriteHeader(code)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "data": data})
}
