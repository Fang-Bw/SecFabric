package nsfocus

import (
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"
	"sync"
)

type server struct {
	mu       sync.Mutex
	password string
	rows     []map[string]any
	next     int64
}

// New models the observed v3 ACL protocol without pre-populated deny targets.
func New(seed int64, credential string) http.Handler {
	return &server{password: credential, rows: []map[string]any{}, next: seed + 100}
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func md5sum(v string) string { d := md5.Sum([]byte(v)); return hex.EncodeToString(d[:]) }
func signed(r *http.Request, body []byte) bool {
	if r.Header.Get("Authorization") != "Bearer fake-r13b-token" || r.Header.Get("Nonce") == "" || r.Header.Get("Timestamp") == "" {
		return false
	}
	hashBody := ""
	if len(body) > 0 {
		hashBody = md5sum(string(body))
	}
	values := []string{"fake-r13b-token", "fake-r13b-signing-key", r.Header.Get("Nonce"), r.Header.Get("Timestamp"), md5sum(strings.TrimPrefix(r.URL.Path, "/rest/v3")), "", hashBody}
	sort.Strings(values)
	digest := sha1.Sum([]byte(strings.Join(values, "")))
	return r.URL.RawQuery == "" && r.Header.Get("Signature") == hex.EncodeToString(digest[:])
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		reply(w, 400, nil)
		return
	}
	if r.URL.Path == "/rest/v3/token" && r.Method == http.MethodPost {
		var input struct {
			AccountID string `json:"accountId"`
			Password  string `json:"pwd"`
		}
		if json.Unmarshal(body, &input) != nil || input.AccountID == "" || input.Password != s.password {
			reply(w, 401, map[string]any{"result": "authentication failed"})
			return
		}
		reply(w, 200, map[string]any{"token": "fake-r13b-token", "seceret_key": "fake-r13b-signing-key"})
		return
	}
	if !signed(r, body) {
		reply(w, 401, map[string]any{"result": "signature rejected"})
		return
	}
	if r.URL.Path == "/rest/v3/l4acl" {
		s.collection(w, r, body)
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/rest/v3/l4acl/") {
		reply(w, 404, nil)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/rest/v3/l4acl/")
	index := slices.IndexFunc(s.rows, func(row map[string]any) bool { return row["id"] == id })
	if index < 0 {
		reply(w, 404, map[string]any{"result": "missing policy"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		reply(w, 200, s.rows[index])
	case http.MethodDelete:
		s.rows = slices.Delete(s.rows, index, index+1)
		reply(w, 200, map[string]any{"result": "deleted successfully"})
	default:
		reply(w, 405, nil)
	}
}
func (s *server) collection(w http.ResponseWriter, r *http.Request, body []byte) {
	if r.Method == http.MethodGet {
		reply(w, 200, s.rows)
		return
	}
	if r.Method != http.MethodPost {
		reply(w, 405, nil)
		return
	}
	var rows []map[string]any
	if json.Unmarshal(body, &rows) != nil || len(rows) != 1 || rows[0]["name"] == nil || rows[0]["index"] == nil {
		reply(w, 400, nil)
		return
	}
	row := rows[0]
	if slices.ContainsFunc(s.rows, func(old map[string]any) bool { return old["index"] == row["index"] }) {
		reply(w, 409, map[string]any{"result": "index conflict"})
		return
	}
	s.next++
	row["id"] = fmt.Sprintf("policy-%d", s.next)
	s.rows = append(s.rows, row)
	reply(w, 200, map[string]any{"result": []any{map[string]any{"id": row["id"], "name": row["name"], "multi_result": "created successfully"}}})
}
