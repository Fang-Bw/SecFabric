// Package huorong simulates HRESS authenticated endpoint inventory and statistics.
package huorong

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
)

type server struct {
	mu         sync.Mutex
	tasks      []map[string]any
	seed       int64
	credential string
}

// New uses demo as the HRESS access-key ID and credential as the signing key.
func New(seed int64, credential string) http.Handler {
	return &server{seed: seed, credential: credential}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		fail(w, 400, 2, "body too large")
		return
	}
	if !s.authorized(r, body) {
		fail(w, 401, 1, "authentication failed")
		return
	}
	if r.Method != http.MethodPost || len(r.URL.Query()) > 0 {
		fail(w, 200, 2, "POST body parameters required")
		return
	}
	var input map[string]any
	if json.Unmarshal(body, &input) != nil {
		fail(w, 200, 2, "invalid JSON")
		return
	}
	if r.URL.Path == "/api/task/_create" {
		s.mu.Lock()
		s.tasks = append(s.tasks, input)
		s.mu.Unlock()
		send(w, 200, map[string]any{"errno": 0, "errmsg": "", "data": map[string]any{}})
		return
	}
	if r.URL.Path == "/api/group/_list" {
		send(w, 200, map[string]any{"errno": 0, "errmsg": "", "data": map[string]any{"list": []any{map[string]any{"group_id": 1, "parent_group": 0, "group_name": "Shared demonstration hosts"}}}})
		return
	}
	limit, ok := integer(input, "limit", 200)
	offset, valid := integer(input, "offset", 0)
	if !ok || !valid || limit < 1 || limit > 1000 || offset < 0 {
		fail(w, 200, 2, "invalid pagination")
		return
	}
	rows, ok := s.records(r.URL.Path, input)
	if !ok {
		fail(w, 200, 2, "unknown endpoint or invalid time window")
		return
	}
	start := min(offset, len(rows))
	end := min(start+limit, len(rows))
	data := map[string]any{"list": rows[start:end], "total": len(rows)}
	if r.URL.Path == "/api/clnts/_leak" {
		delete(data, "total")
		data["all_client"] = len(rows)
		data["risk_client"] = len(rows)
	}
	send(w, 200, map[string]any{"errno": 0, "errmsg": "", "data": data})
}
func (s *server) authorized(r *http.Request, body []byte) bool {
	parts := strings.Split(strings.TrimPrefix(r.Header.Get("Authorization"), "HRESS"), ":")
	if len(parts) != 3 || parts[0] != "demo" || !strings.HasPrefix(r.Header.Get("Authorization"), "HRESS") {
		return false
	}
	expires, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || expires < time.Now().Unix() {
		return false
	}
	digest := md5.Sum(body)
	contentMD5 := base64.StdEncoding.EncodeToString(digest[:])
	if r.Header.Get("Content-MD5") != contentMD5 {
		return false
	}
	text := strings.Join([]string{parts[0], parts[1], r.Method, contentMD5, strings.TrimPrefix(r.URL.Path, "/")}, "\n")
	mac := hmac.New(sha1.New, []byte(s.credential))
	_, _ = mac.Write([]byte(text))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	signature, err := url.QueryUnescape(parts[2])
	return err == nil && hmac.Equal([]byte(signature), []byte(expected))
}
func (s *server) records(path string, input map[string]any) ([]map[string]any, bool) {
	if path != "/api/clnts/_online" && path != "/api/clnts/_info2" && path != "/api/clnts/_list" && path != "/api/clnts/_leak" && path != "/api/clnts/_virus_events" {
		return nil, false
	}
	if path == "/api/clnts/_virus_events" {
		begin, ok := integer(input, "begin_time", 0)
		end, valid := integer(input, "end_time", 4102444800)
		if !ok || !valid || begin < 0 || end <= begin {
			return nil, false
		}
	}
	rows := []map[string]any{}
	for i, h := range datasources.World(s.seed) {
		if path == "/api/clnts/_info2" && !clientSelected(input, fmt.Sprintf("endpoint-%03d", i)) {
			continue
		}
		rows = append(rows, record(path, i, h))
	}
	return rows, true
}
func record(path string, i int, h datasources.Host) map[string]any {
	id := fmt.Sprintf("endpoint-%03d", i)
	mac := fmt.Sprintf("02:00:00:20:%02x:%02x", i/256, i%256)
	if path == "/api/clnts/_leak" {
		return map[string]any{"cid": id, "hostname": h.Name, "client_name": h.Name, "group_name": "Shared demonstration hosts", "group_id": 1, "ip_addr": h.IP, "call_ip": h.IP, "mac": mac, "osver": h.OS, "os_type": h.OS, "prodver": "2.0.19.3", "virdb": 20261007, "stat": 2}
	}
	if path == "/api/clnts/_online" {
		return map[string]any{"mac": mac}
	}
	base := map[string]any{"client_id": id, "local_ip": h.IP, "connect_ip": h.IP, "mac": mac, "client_name": h.Name, "computer_name": h.Name, "group_id": 1}
	if path == "/api/clnts/_virus_events" {
		base["count"] = 4 + i%3
		base["result"] = map[string]any{"success": 3 + i%3, "fail": 1, "ignored": 0, "trusted": 0}
		return base
	}
	base["id"] = i + 1
	base["os_version"] = h.OS
	base["version"] = "2.0.19.3"
	base["definitions"] = "2026-10-07"
	base["is_online"] = true
	return base
}
func integer(m map[string]any, key string, fallback int) (int, bool) {
	raw, ok := m[key]
	if !ok {
		return fallback, true
	}
	value, ok := raw.(float64)
	if !ok || value != float64(int(value)) {
		return 0, false
	}
	return int(value), true
}
func fail(w http.ResponseWriter, status, code int, message string) {
	send(w, status, map[string]any{"errno": code, "errmsg": message})
}
func send(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func clientSelected(input map[string]any, id string) bool {
	values, _ := input["clients"].([]any)
	for _, value := range values {
		if value == id {
			return true
		}
	}
	return false
}
