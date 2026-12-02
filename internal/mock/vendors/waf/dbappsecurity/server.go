package dbappsecurity

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type server struct {
	mu             sync.Mutex
	password       string
	key            *rsa.PrivateKey
	blocks, allows []map[string]any
	next           int64
}

// New provides independently authored, stateful Mingyu protocol fixtures.
func New(seed int64, credential string) http.Handler {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic("mock public key generation failed")
	}
	return &server{password: credential, key: key, blocks: []map[string]any{}, allows: []map[string]any{}, next: seed + 100}
}
func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	code := "SUCCESS"
	if status >= 400 {
		code = "FAILURE"
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "data": data})
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.auth(w, r) {
		return
	}
	if r.Header.Get("Authorization") != "Bearer fake-r13b-token" {
		reply(w, 401, map[string]any{})
		return
	}
	for _, route := range []struct {
		path string
		rows *[]map[string]any
	}{{"/api/v1/security/basic_rules/", &s.blocks}, {"/api/v1/security/control_rules/", &s.allows}} {
		if strings.HasPrefix(r.URL.Path, route.path) {
			s.rules(w, r, route.path, route.rows)
			return
		}
	}
	if r.URL.Path == "/api/v1/website/site/" && r.Method == http.MethodGet {
		s.list(w, r, []map[string]any{{"_pk": "site-17", "name": "sample-site", "type": "reverse", "enable": true}})
		return
	}
	reply(w, 404, map[string]any{})
}
func (s *server) auth(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path == "/api/v2/system/auth/public_key/" && r.Method == http.MethodGet {
		der, err := x509.MarshalPKIXPublicKey(&s.key.PublicKey)
		if err != nil {
			reply(w, 500, nil)
			return true
		}
		reply(w, 200, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})))
		return true
	}
	if r.URL.Path != "/api/v2/system/user/login/" || r.Method != http.MethodPost {
		return false
	}
	var body struct{ Username, Password string }
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		reply(w, 400, nil)
		return true
	}
	encrypted, err := base64.StdEncoding.DecodeString(body.Password)
	if err != nil {
		reply(w, 401, nil)
		return true
	}
	plaintext, err := rsa.DecryptPKCS1v15(rand.Reader, s.key, encrypted)
	if err != nil || body.Username == "" || string(plaintext) != s.password {
		reply(w, 401, nil)
		return true
	}
	reply(w, 200, map[string]any{"token": "fake-r13b-token"})
	return true
}
func (s *server) list(w http.ResponseWriter, r *http.Request, rows []map[string]any) {
	filtered := []map[string]any{}
	for _, row := range rows {
		name, _ := row["name"].(string)
		if strings.Contains(name, r.URL.Query().Get("name")) {
			filtered = append(filtered, row)
		}
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if size < 1 {
		size = 50
	}
	start := min((page-1)*size, len(filtered))
	end := min(start+size, len(filtered))
	reply(w, 200, map[string]any{"count": len(filtered), "page": page, "per_page": size, "result": filtered[start:end]})
}
func (s *server) rules(w http.ResponseWriter, r *http.Request, path string, rows *[]map[string]any) {
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, path), "/")
	if id == "" && r.Method == http.MethodGet {
		s.list(w, r, *rows)
		return
	}
	if id == "" && r.Method == http.MethodPost {
		var row map[string]any
		if json.NewDecoder(r.Body).Decode(&row) != nil || row["name"] == nil {
			reply(w, 400, nil)
			return
		}
		s.next++
		row["_pk"] = fmt.Sprintf("rule-%d", s.next)
		*rows = append(*rows, row)
		reply(w, 200, row)
		return
	}
	index := slices.IndexFunc(*rows, func(row map[string]any) bool { return row["_pk"] == id })
	if index < 0 {
		reply(w, 404, nil)
		return
	}
	switch r.Method {
	case http.MethodDelete:
		*rows = slices.Delete(*rows, index, index+1)
		reply(w, 200, map[string]any{})
	case http.MethodPut:
		var row map[string]any
		if json.NewDecoder(r.Body).Decode(&row) != nil {
			reply(w, 400, nil)
			return
		}
		row["_pk"] = id
		(*rows)[index] = row
		reply(w, 200, row)
	default:
		reply(w, 405, nil)
	}
}
