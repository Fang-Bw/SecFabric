// Package mockvendor models the native Riversec HTTP API independently.
package mockvendor

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type server struct {
	mu                            sync.Mutex
	credential                    string
	blacklist                     []string
	blacklistStatus, editorStatus string
	sites, apis                   map[string]map[string]any
	rules, resources              map[string]any
	ignoredAPIs                   map[string]bool
	nextSite, nextAPI, rollbacks  int
}

// New creates an empty independent device, with no preloaded rules or sites.
func New(_ int64, credential string) http.Handler {
	return &server{credential: credential, blacklist: []string{}, blacklistStatus: "off", editorStatus: "off", sites: map[string]map[string]any{}, apis: map[string]map[string]any{}, rules: map[string]any{}, resources: map[string]any{}, ignoredAPIs: map[string]bool{}, nextSite: 1, nextAPI: 1}
}
func respond(w http.ResponseWriter, code int, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["err_no"] = code
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}
func escape(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(url.QueryEscape(s), "+", "%20"), "~", "%7E")
}
func verify(r *http.Request, body []byte, key string) bool {
	q := r.URL.Query()
	signature := q.Get("signature")
	timestamp, nonce, identity := q.Get("timestamp"), q.Get("nonce"), q.Get("tokenid")
	if _, err := strconv.ParseInt(timestamp, 10, 64); err != nil || nonce == "" || identity != "fake-river-id" {
		return false
	}
	for _, name := range []string{"signature", "timestamp", "nonce", "tokenid"} {
		if len(q[name]) != 1 {
			return false
		}
		q.Del(name)
	}
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		if len(q[k]) != 1 {
			return false
		}
		parts = append(parts, escape(k)+"="+escape(q.Get(k)))
	}
	if r.Method == "GET" || r.Method == "DELETE" {
		body = nil
	}
	digest := md5.Sum(body)
	canonical := strings.Join([]string{r.Method, r.URL.EscapedPath(), strings.Join(parts, "&"), timestamp, nonce, identity, hex.EncodeToString(digest[:])}, "\n")
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write([]byte(canonical))
	return hmac.Equal([]byte(signature), []byte(hex.EncodeToString(mac.Sum(nil))))
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 11<<20))
	if err != nil {
		respond(w, 4, nil)
		return
	}
	if !verify(r, body, s.credential) {
		w.WriteHeader(401)
		respond(w, 2, nil)
		return
	}
	b := map[string]any{}
	if len(body) > 0 && json.Unmarshal(body, &b) != nil {
		respond(w, 4, nil)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case r.URL.Path == "/api/v1/ip_black_list" || r.URL.Path == "/api/v1/ip_black_list/switch":
		s.blacklistRoute(w, r, b)
	case r.URL.Path == "/api/v1/protected_sites" || strings.HasPrefix(r.URL.Path, "/api/v1/protected_sites/") || r.URL.Path == "/api/v1/batch_protected_sites":
		s.siteRoute(w, r, b)
	case strings.HasPrefix(r.URL.Path, "/api/v1/abd/"):
		s.apiRoute(w, r, b)
	default:
		s.controlRoute(w, r, b)
	}
}
func badRoute(w http.ResponseWriter)        { w.WriteHeader(404); respond(w, 4, nil) }
func str(b map[string]any, k string) string { x, _ := b[k].(string); return x }
func onoff(v string) bool                   { return v == "on" || v == "off" }
func (s *server) blacklistRoute(w http.ResponseWriter, r *http.Request, b map[string]any) {
	if strings.HasSuffix(r.URL.Path, "/switch") {
		s.switchRoute(w, r, b, "value", &s.blacklistStatus)
		return
	}
	switch r.Method {
	case "GET":
		respond(w, 0, map[string]any{"items": append([]string{}, s.blacklist...)})
	case "DELETE":
		s.blacklist = []string{}
		respond(w, 0, nil)
	case "PUT", "POST":
		s.writeBlacklist(w, r, b)
	default:
		badRoute(w)
	}
}
func (s *server) writeBlacklist(w http.ResponseWriter, r *http.Request, b map[string]any) {
	values, ok := b["items"].([]any)
	if !ok || len(values) == 0 {
		respond(w, 4, nil)
		return
	}
	items := make([]string, len(values))
	for i, x := range values {
		v, ok := x.(string)
		if !ok || v == "" {
			respond(w, 4, nil)
			return
		}
		items[i] = v
	}
	if r.Method == "POST" {
		s.blacklist = items
		respond(w, 0, nil)
		return
	}
	seen := map[string]bool{}
	for _, v := range s.blacklist {
		seen[v] = true
	}
	added := 0
	for _, v := range items {
		if !seen[v] {
			s.blacklist = append(s.blacklist, v)
			seen[v] = true
			added++
		}
	}
	respond(w, 0, map[string]any{"added_number": added, "total_number": len(s.blacklist), "invalid_ip": []string{}})
}
func (s *server) switchRoute(w http.ResponseWriter, r *http.Request, b map[string]any, key string, state *string) {
	if r.Method == "GET" {
		respond(w, 0, map[string]any{key: *state})
		return
	}
	if r.Method != "POST" {
		badRoute(w)
		return
	}
	value := str(b, key)
	if !onoff(value) {
		respond(w, 4, nil)
		return
	}
	*state = value
	respond(w, 0, nil)
}
func rows(m map[string]map[string]any) []any {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := []any{}
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out
}
func merge(dst, src map[string]any) {
	for k, v := range src {
		dst[k] = v
	}
}
func (s *server) siteRoute(w http.ResponseWriter, r *http.Request, b map[string]any) {
	if r.URL.Path == "/api/v1/batch_protected_sites" {
		s.batchSites(w, r, b)
		return
	}
	if r.URL.Path == "/api/v1/protected_sites" {
		s.siteCollection(w, r, b)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/protected_sites/")
	site, ok := s.sites[id]
	if !ok {
		respond(w, 4, nil)
		return
	}
	switch r.Method {
	case "GET":
		copy := map[string]any{}
		merge(copy, site)
		respond(w, 0, copy)
	case "PUT":
		if len(b) == 0 {
			respond(w, 4, nil)
			return
		}
		merge(site, b)
		respond(w, 0, nil)
	case "DELETE":
		delete(s.sites, id)
		respond(w, 0, nil)
	default:
		badRoute(w)
	}
}
func (s *server) siteCollection(w http.ResponseWriter, r *http.Request, b map[string]any) {
	if r.Method == "GET" {
		respond(w, 0, map[string]any{"sites": rows(s.sites)})
		return
	}
	if r.Method != "POST" {
		badRoute(w)
		return
	}
	if str(b, "site") == "" || b["upstream"] == nil {
		respond(w, 4, nil)
		return
	}
	for _, site := range s.sites {
		if site["site"] == b["site"] && site["port"] == b["port"] && site["protocol"] == b["protocol"] {
			respond(w, 4, nil)
			return
		}
	}
	id := "site-" + strconv.Itoa(s.nextSite)
	s.nextSite++
	b["id"] = id
	s.sites[id] = b
	respond(w, 0, map[string]any{"id": id})
}
func (s *server) batchSites(w http.ResponseWriter, r *http.Request, b map[string]any) {
	if r.Method != "PUT" {
		badRoute(w)
		return
	}
	ids, ok := b["site_list"].([]any)
	patch, pok := b["config"].(map[string]any)
	if !ok || !pok || len(ids) == 0 || len(patch) == 0 {
		respond(w, 4, nil)
		return
	}
	for _, id := range ids {
		v, ok := id.(string)
		if !ok || s.sites[v] == nil {
			respond(w, 4, nil)
			return
		}
	}
	for _, id := range ids {
		merge(s.sites[id.(string)], patch)
	}
	respond(w, 0, nil)
}
func (s *server) apiRoute(w http.ResponseWriter, r *http.Request, b map[string]any) {
	switch r.Method + " " + r.URL.Path {
	case "GET /api/v1/abd/api":
		respond(w, 0, map[string]any{"api_list": rows(s.apis)})
	case "POST /api/v1/abd/api":
		s.addAPI(w, b)
	case "DELETE /api/v1/abd/api":
		id := r.URL.Query().Get("api_id")
		if s.apis[id] == nil {
			respond(w, 4, nil)
			return
		}
		delete(s.apis, id)
		delete(s.ignoredAPIs, id)
		respond(w, 0, nil)
	case "PUT /api/v1/abd/ignore_api":
		api := s.apis[str(b, "api_id")]
		if api == nil {
			respond(w, 4, nil)
			return
		}
		s.ignoredAPIs[str(b, "api_id")] = true
		respond(w, 0, nil)
	case "POST /api/v1/abd/api_online":
		api := s.apis[str(b, "id")]
		status := str(b, "status")
		if api == nil || !onoff(status) {
			respond(w, 4, nil)
			return
		}
		api["online_status"] = status == "on"
		respond(w, 0, nil)
	default:
		badRoute(w)
	}
}
func (s *server) addAPI(w http.ResponseWriter, b map[string]any) {
	if str(b, "api_name") == "" || str(b, "host") == "" || str(b, "api_endpoint") == "" {
		respond(w, 4, nil)
		return
	}
	id := "api-" + strconv.Itoa(s.nextAPI)
	s.nextAPI++
	b["id"] = id
	b["path"] = b["api_endpoint"]
	b["online_status"] = true
	s.apis[id] = b
	respond(w, 0, nil)
}
func (s *server) controlRoute(w http.ResponseWriter, r *http.Request, b map[string]any) {
	switch r.Method + " " + r.URL.Path {
	case "GET /api/v1/rcm/sso_token":
		if r.URL.Query().Get("username") == "" {
			respond(w, 4, nil)
			return
		}
		respond(w, 0, map[string]any{"url": "https://example.invalid/?token=fake-issued-sensitive"})
	case "GET /api/v1/rcm/cluster_info":
		respond(w, 0, map[string]any{"nodes": map[string]any{}, "cluster_name": "independent-mock"})
	case "GET /api/v1/rcm/rollback":
		s.rollbacks++
		respond(w, 0, nil)
	case "GET /api/v1/ubbv2/manual_rule/switch", "POST /api/v1/ubbv2/manual_rule/switch":
		s.switchRoute(w, r, b, "status", &s.editorStatus)
	case "POST /api/v1/ubbv2/manual_rule/web", "POST /api/v1/ubbv2/manual_rule/app":
		if str(b, "manual_rule") == "" {
			respond(w, 4, nil)
			return
		}
		s.rules[r.URL.Path] = b["manual_rule"]
		respond(w, 0, nil)
	case "GET /api/v1/ubbv2/rule/switch":
		s.ruleStatus(w, r, b)
	case "POST /api/v1/ubbv2/rule/switch":
		s.ruleStatus(w, r, b)
	case "POST /api/v1/ubbv2/resource_file":
		if str(b, "file_name") == "" || str(b, "file_content") == "" {
			respond(w, 4, nil)
			return
		}
		s.resources[str(b, "type")+":"+str(b, "file_name")] = b
		respond(w, 0, nil)
	default:
		badRoute(w)
	}
}
func (s *server) ruleStatus(w http.ResponseWriter, r *http.Request, b map[string]any) {
	if r.Method == "GET" {
		v, ok := s.rules[r.URL.Query().Get("id")]
		if !ok {
			respond(w, 4, nil)
			return
		}
		respond(w, 0, map[string]any{"status": v})
		return
	}
	if str(b, "id") == "" || !onoff(str(b, "status")) {
		respond(w, 4, nil)
		return
	}
	s.rules[str(b, "id")] = b["status"]
	respond(w, 0, nil)
}
