// Package atrust implements deterministic aTrust inventory responses using
// independently authored data and observed API request/response facts.
package atrust

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
)

const APIID = "fake-mock-api-id"

type simulator struct {
	mu         sync.Mutex
	kicked     map[string]bool
	credential string
	world      []datasources.Host
}

// New uses APIID as the public key identifier and credential as the HMAC secret.
func New(seed int64, credential string) http.Handler {
	return &simulator{credential: credential, world: datasources.World(seed), kicked: map[string]bool{}}
}

func (s *simulator) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		respond(w, 400, "BAD", "invalid request", nil)
		return
	}
	if !s.authenticated(r, body) {
		respond(w, 403, "DENIED", "invalid signature", nil)
		return
	}
	if r.URL.Query().Get("testMode") == "unavailable" {
		respond(w, 503, "ERROR", "unavailable", nil)
		return
	}
	if r.URL.Query().Get("testMode") == "denied" {
		respond(w, 403, "DENIED", "access denied", nil)
		return
	}
	// Existing package health probe: authenticated read, no firmware assertion.
	if r.Method == http.MethodGet && r.URL.Path == "/api/v1/authServer/queryAll" {
		respond(w, 200, 0, "ok", []any{})
		return
	}
	data := map[string]any{}
	if len(body) > 0 && json.Unmarshal(body, &data) != nil {
		respond(w, 400, "BAD", "invalid JSON", nil)
		return
	}
	if r.Method == "POST" && r.URL.Path == "/api/v1/monitor/kickoutUsers" {
		ids, ok := data["idList"].([]any)
		if !ok || len(ids) == 0 {
			respond(w, 400, "BAD", "account required", nil)
			return
		}
		for _, id := range ids {
			value, ok := id.(string)
			if !ok {
				respond(w, 400, "BAD", "invalid account", nil)
				return
			}
			s.kicked[value] = true
		}
		respond(w, 200, 0, "ok", map[string]any{})
		return
	}
	if scopedIdentity(r.URL.Path) && r.Method == "POST" {
		domain, ok := data["directoryDomain"].(string)
		if !ok || domain == "" {
			respond(w, 400, "BAD", "directoryDomain required", nil)
			return
		}
	}
	if s.details(w, r) {
		return
	}
	rows, shape, ok := s.inventory(r.Method, r.URL.Path)
	if !ok {
		respond(w, 404, "NOT_FOUND", "unknown endpoint", nil)
		return
	}
	page, size := number(r.URL.Query().Get("pageIndex"), 1), number(r.URL.Query().Get("pageSize"), 100)
	if r.Method == http.MethodPost {
		page = intNumber(data["pageIndex"], 1)
		size = intNumber(data["pageSize"], 100)
	}
	if page < 1 || size < 1 || size > 1000 {
		respond(w, 400, "BAD", "invalid pagination", nil)
		return
	}
	if scopedIdentity(r.URL.Path) {
		rows = scopedRows(rows, data["directoryDomain"].(string))
	}
	if r.URL.Path == "/api/v1/userDirectory/queryAll" && r.URL.Query().Get("isPage") != "1" {
		page, size = 1, max(1, len(rows))
	}
	selected := pageRows(rows, page, size)
	var result any
	switch shape {
	case "online":
		result = map[string]any{"data": selected, "count": len(rows), "pageIndex": page}
	case "groups":
		result = map[string]any{"resourceGroup": selected}
	case "directories":
		result = map[string]any{"data": selected, "count": len(rows), "pageIndex": page, "pageSize": size, "pageCount": (len(rows) + size - 1) / size}
	default:
		result = map[string]any{"data": selected}
	}
	respond(w, 200, 0, "ok", result)
}
func (s *simulator) authenticated(r *http.Request, body []byte) bool {
	if s.credential == "" || r.Header.Get("X-Ca-Key") != APIID || r.Header.Get("X-Ca-TimeStamp") == "" || r.Header.Get("X-Ca-Nonce") == "" {
		return false
	}
	query := r.URL.Query()
	keys := make([]string, 0, len(query))
	for k := range query {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	values := []string{}
	for _, k := range keys {
		for _, v := range query[k] {
			values = append(values, k+"="+v)
		}
	}
	parts := []string{}
	if len(values) > 0 {
		parts = append(parts, strings.Join(values, "&"))
	}
	if len(body) > 0 {
		parts = append(parts, string(body))
	}
	message := r.URL.Path
	if len(parts) > 0 {
		message += "?" + strings.Join(parts, "&")
	}
	key := "appId=" + APIID + "&appSecret=" + s.credential + "&timestamp=" + r.Header.Get("X-Ca-TimeStamp") + "&nonce=" + r.Header.Get("X-Ca-Nonce")
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write([]byte(message))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(r.Header.Get("X-Ca-Sign")))
}
func (s *simulator) inventory(method, path string) ([]map[string]any, string, bool) {
	switch method + " " + path {
	case "POST /api/v3/user/queryAll":
		return s.accounts(), "list", true
	case "GET /api/v1/monitor/getUserStatus":
		rows := []map[string]any{}
		for _, row := range s.sessions() {
			if !s.kicked[row["id"].(string)] {
				rows = append(rows, row)
			}
		}
		return rows, "online", true
	case "POST /api/v1/device/queryAll":
		return s.devices(), "list", true
	case "POST /api/v3/group/queryAll":
		return []map[string]any{{"id": "sf-group-10", "name": "operations", "fullPath": "/operations", "externalId": "sf-org-10"}}, "list", true
	case "POST /api/v3/role/queryAll":
		return []map[string]any{{"id": "sf-role-10", "name": "reader", "externalId": "sf-role-external-10"}}, "list", true
	case "GET /api/v3/resource/queryAll":
		return []map[string]any{{"id": "sf-app-10", "name": s.world[0].Name, "groupName": "internal"}}, "list", true
	case "GET /api/v3/resourceGroup/queryAll":
		return []map[string]any{{"id": "sf-app-group-10", "name": "internal"}}, "groups", true
	case "GET /api/v1/userDirectory/queryAll":
		return []map[string]any{{"id": "sf-directory-10", "name": "local", "type": "local", "domain": "local"}, {"id": "sf-directory-11", "name": "external", "type": "ldap", "domain": "fake-corporate"}}, "directories", true
	default:
		return nil, "", false
	}
}
func (s *simulator) accounts() []map[string]any {
	rows := make([]map[string]any, len(s.world))
	for i, h := range s.world {
		n := strconv.Itoa(i + 10)
		rows[i] = map[string]any{"id": "sf-user-" + n, "name": h.Account, "externalId": "sf-account-" + n, "directoryDomain": "local"}
	}
	return rows
}
func (s *simulator) devices() []map[string]any {
	rows := make([]map[string]any, len(s.world))
	for i, h := range s.world {
		n := strconv.Itoa(i + 10)
		rows[i] = map[string]any{"deviceName": h.Name, "externalId": "sf-host-" + n, "os": "Linux", "onlineStatus": i % 2}
	}
	return rows
}
func pageRows(rows []map[string]any, page, size int) []map[string]any {
	if page > len(rows)/size+1 {
		return []map[string]any{}
	}
	start := min((page-1)*size, len(rows))
	end := min(start+size, len(rows))
	return rows[start:end]
}
func number(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return -1
	}
	return n
}
func intNumber(raw any, fallback int) int {
	if raw == nil {
		return fallback
	}
	if n, ok := raw.(float64); ok && n == float64(int(n)) {
		return int(n)
	}
	return -1
}
func respond(w http.ResponseWriter, status int, code any, message string, data any) {
	w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "msg": message, "data": data, "traceId": "sf-mock-trace"})
}

func scopedIdentity(path string) bool {
	switch path {
	case "/api/v3/user/queryAll", "/api/v3/group/queryAll", "/api/v3/role/queryAll", "/api/v3/user/queryById", "/api/v3/group/queryById", "/api/v3/role/queryById":
		return true
	}
	return false
}
func scopedRows(rows []map[string]any, domain string) []map[string]any {
	if domain == "local" {
		return rows
	}
	for _, row := range rows {
		row["id"] = domain + ":" + row["id"].(string)
	}
	return rows
}
func (s *simulator) sessions() []map[string]any {
	rows := s.accounts()
	for i, row := range rows {
		row["userId"] = row["id"]
		row["id"] = "sf-session-" + strconv.Itoa(i+10)
		row["domain"] = "local"
		delete(row, "directoryDomain")
		delete(row, "externalId")
	}
	return rows
}
func (s *simulator) details(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != "GET" {
		return false
	}
	query := r.URL.Query()
	if r.URL.Path == "/api/v1/device/query" {
		if query.Get("externalId") == "" || query.Has("mac") || query.Has("id") {
			respond(w, 400, "BAD", "externalId required", nil)
			return true
		}
		respond(w, 200, 0, "ok", map[string]any{"externalId": query.Get("externalId")})
		return true
	}
	switch r.URL.Path {
	case "/api/v3/user/queryById", "/api/v3/group/queryById", "/api/v3/role/queryById", "/api/v3/resource/queryById", "/api/v1/userDirectory/query":
		if query.Get("id") == "" || (scopedIdentity(r.URL.Path) && query.Get("directoryDomain") == "") {
			respond(w, 400, "BAD", "id and directoryDomain required", nil)
			return true
		}
		respond(w, 200, 0, "ok", map[string]any{"id": query.Get("id")})
		return true
	}
	return false
}
