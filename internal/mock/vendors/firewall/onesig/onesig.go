// Package onesig simulates the signed OneSIG inbound blacklist API. The
// implementation and deterministic records are independently authored.
package onesig

import (
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
)

const APIKey = "fake-mock-api-key"

type simulator struct {
	sessionActive bool
	privateKey    *rsa.PrivateKey
	mu            sync.Mutex
	nextID        int
	credential    string
	rows          []map[string]any
}

func New(seed int64, credential string) http.Handler {
	world := datasources.World(seed)
	rows := make([]map[string]any, 0, len(world))
	for i, h := range world {
		rows = append(rows, entry(i+1, h.IP))
	}
	return &simulator{credential: credential, rows: rows}
}
func entry(i int, ip string) map[string]any {
	return map[string]any{"id": "sf-block-" + strconv.Itoa(i+10), "object": ip, "objectType": "ip", "lifeCycle": 3600, "state": "enabled", "comments": "demo-story", "threatName": "c2"}
}
func (s *simulator) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.healthSession(w, r) {
		return
	}
	if !s.authenticated(r) {
		respond(w, 401, 401, "invalid signature", nil)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v3/") {
		s.policyRead(w, r)
		return
	}
	if r.URL.Path == "/v3/blacklist/inbound" {
		s.change(w, r)
		return
	}
	if r.Method != http.MethodPost || r.URL.Path != "/v3/blacklist/inbound/list" {
		respond(w, 404, 404, "unknown endpoint", nil)
		return
	}
	var input struct {
		PageNo     int    `json:"pageNo"`
		PageSize   int    `json:"pageSize"`
		Search     string `json:"search"`
		ObjectType string `json:"objectType"`
		State      string `json:"state"`
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := decoder.Decode(&input); err != nil {
		respond(w, 400, 400, "invalid JSON", nil)
		return
	}
	if input.Search == "bizfail" {
		respond(w, 200, 1001, "business failed", nil)
		return
	}
	if input.PageNo == 0 {
		input.PageNo = 1
	}
	if input.PageSize == 0 {
		input.PageSize = 20
	}
	if input.PageNo < 1 || input.PageSize < 1 || input.PageSize > 200 {
		respond(w, 400, 400, "invalid pagination", nil)
		return
	}
	rows := s.filtered(input.Search, input.ObjectType, input.State)
	start := len(rows)
	if input.PageNo <= len(rows)/input.PageSize+1 {
		start = min((input.PageNo-1)*input.PageSize, len(rows))
	}
	selected := rows[start:min(start+input.PageSize, len(rows))]
	respond(w, 200, 0, "ok", map[string]any{"list": selected, "total": len(rows), "pageNo": input.PageNo, "pageSize": input.PageSize})
}
func (s *simulator) authenticated(r *http.Request) bool {
	q := r.URL.Query()
	if s.credential == "" || q.Get("apikey") != APIKey || q.Get("timestamp") == "" {
		return false
	}
	mac := hmac.New(sha1.New, []byte(s.credential))
	_, _ = mac.Write([]byte(APIKey + q.Get("timestamp")))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(q.Get("sign")))
}
func (s *simulator) filtered(search, kind, state string) []map[string]any {
	rows := []map[string]any{}
	for _, row := range s.rows {
		if kind != "" && row["objectType"] != kind {
			continue
		}
		if state != "" && row["state"] != state {
			continue
		}
		if search == "" || strings.Contains(row["object"].(string), search) {
			rows = append(rows, row)
		}
	}
	return rows
}
func respond(w http.ResponseWriter, status, code int, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"responseCode": code, "verboseMsg": message, "data": data})
}
