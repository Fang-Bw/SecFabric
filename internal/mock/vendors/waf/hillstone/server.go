// Package hillstone provides independently authored local WAF protocol fixtures.
package hillstone

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
)

type server struct {
	mu                               sync.Mutex
	credential, token, php, username string
	sites                            []map[string]any
	policy, accessPolicy             []map[string]any
	next                             int
	active                           bool
}

// New creates isolated device state using only reserved, neutral sample data.
func New(seed int64, credential string) http.Handler {
	return &server{credential: credential, token: fmt.Sprintf("fake-hillstone-waf-%d", seed), php: fmt.Sprintf("fake-hillstone-php-%d", seed), username: "demo", next: 19,
		sites:  []map[string]any{{"id": "site-17", "name": "documentation-site"}, {"id": "site-18", "name": "inventory-site"}},
		policy: []map[string]any{{"policy": "standard-policy"}, {"policy": "inventory-policy"}}, accessPolicy: []map[string]any{{"policy": "standard-access-policy"}, {"policy": "inventory-access-policy"}}}
}

func send(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
func reject(w http.ResponseWriter, code int) {
	send(w, code, map[string]any{"success": false, "exception": map[string]any{"code": "fixture-rejected"}})
}
func records(w http.ResponseWriter, data any, total int) {
	send(w, 200, map[string]any{"success": true, "result": data, "total": total})
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	resource := strings.TrimPrefix(r.URL.Path, "/rest/api/")
	if !strings.HasPrefix(r.URL.Path, "/rest/api/") || !slices.Contains([]string{"login", "website", "wafpolicy", "wafacpolicy", "blocklist", "allowlist", "exceptionlist", "sysinfo", "vsys", "websecuritylog"}, resource) {
		reject(w, 404)
		return
	}
	if resource == "login" && r.Method == "POST" {
		s.login(w, r)
		return
	}
	if !s.authorized(r) {
		reject(w, 401)
		return
	}
	if r.URL.RawQuery != "" {
		reject(w, 400)
		return
	}
	switch resource {
	case "login":
		s.session(w, r)
	case "website":
		s.website(w, r)
	case "wafpolicy":
		s.policies(w, r, &s.policy)
	case "wafacpolicy":
		s.policies(w, r, &s.accessPolicy)
	default:
		s.read(w, r, resource)
	}
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var body map[string]string
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		reject(w, 400)
		return
	}
	if !s.validLogin(body) {
		reject(w, 401)
		return
	}
	s.active = true
	w.Header().Set("Set-Cookie", "PHPSESSID="+s.php+"; Path=/; HttpOnly")
	records(w, []map[string]any{{"token": s.token, "username": s.username, "role": "admin", "vsysId": "0", "fromrootvsys": "true"}}, 0)
}
func (s *server) validLogin(body map[string]string) bool {
	if body["api_token"] != "" {
		return len(body) == 1 && body["api_token"] == s.credential
	}
	user, ue := base64.StdEncoding.DecodeString(body["username"])
	password, pe := base64.StdEncoding.DecodeString(body["password"])
	if ue != nil || pe != nil || string(password) != s.credential || len(user) == 0 || len(body) != 3 || body["lang"] != "zh_CN" {
		return false
	}
	s.username = string(user)
	return true
}
func (s *server) authorized(r *http.Request) bool {
	if !s.active || r.Header.Get("Content-Type") != "application/json" {
		return false
	}
	values := map[string]string{"Token": s.token, "Username": s.username, "Role": "admin", "VsysId": "0", "Fromrootvsys": "true"}
	for suffix, value := range values {
		if r.Header.Get("X-Auth-"+suffix) != value {
			return false
		}
	}
	cookies := map[string]string{"PHPSESSID": s.php, "token": s.token, "username": s.username, "role": "admin", "vsysId": "0", "fromrootvsys": "true"}
	for name, value := range cookies {
		cookie, err := r.Cookie(name)
		if err != nil || cookie.Value != encodeCookie(value) {
			return false
		}
	}
	return true
}
func encodeCookie(value string) string {
	return strings.NewReplacer("+", "%20", "%21", "!", "%27", "'", "%28", "(", "%29", ")", "%2A", "*").Replace(url.QueryEscape(value))
}
func (s *server) session(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		records(w, []any{}, 0)
		return
	}
	if r.Method != "DELETE" {
		reject(w, 405)
		return
	}
	var body map[string]string
	if json.NewDecoder(r.Body).Decode(&body) != nil || body["username"] != s.username || !slices.Contains([]string{"http", "https"}, body["protocol"]) {
		reject(w, 400)
		return
	}
	s.active = false
	records(w, []any{}, 0)
}
func (s *server) website(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		records(w, s.sites, len(s.sites))
	case "POST":
		s.createSites(w, r)
	case "PUT", "DELETE":
		s.changeSite(w, r)
	default:
		reject(w, 405)
	}
}
func (s *server) createSites(w http.ResponseWriter, r *http.Request) {
	var input []map[string]any
	if json.NewDecoder(r.Body).Decode(&input) != nil || len(input) == 0 {
		reject(w, 400)
		return
	}
	for _, item := range input {
		if name, ok := item["name"].(string); !ok || name == "" {
			reject(w, 400)
			return
		}
	}
	for _, item := range input {
		item["id"] = fmt.Sprintf("site-%d", s.next)
		s.next++
		s.sites = append(s.sites, item)
	}
	records(w, input, 0)
}
func (s *server) changeSite(w http.ResponseWriter, r *http.Request) {
	var input map[string]any
	if json.NewDecoder(r.Body).Decode(&input) != nil || input["id"] == nil {
		reject(w, 400)
		return
	}
	index := slices.IndexFunc(s.sites, func(site map[string]any) bool { return site["id"] == input["id"] })
	if index < 0 {
		reject(w, 404)
		return
	}
	if r.Method == "DELETE" {
		s.sites = slices.Delete(s.sites, index, index+1)
	} else {
		for key, value := range input {
			s.sites[index][key] = value
		}
	}
	records(w, []any{}, 0)
}
func (s *server) policies(w http.ResponseWriter, r *http.Request, state *[]map[string]any) {
	if r.Method == "GET" {
		records(w, *state, len(*state))
		return
	}
	if r.Method != "PUT" {
		reject(w, 405)
		return
	}
	var input map[string]any
	if json.NewDecoder(r.Body).Decode(&input) != nil || len(input) == 0 {
		reject(w, 400)
		return
	}
	*state = []map[string]any{input}
	records(w, []any{}, 0)
}
func (s *server) read(w http.ResponseWriter, r *http.Request, resource string) {
	if r.Method != "GET" {
		reject(w, 405)
		return
	}
	data := []map[string]any{}
	switch resource {
	case "blocklist":
		data = []map[string]any{{"ip": "192.0.2.123"}}
	case "sysinfo":
		data = []map[string]any{{"model": "WAF-fixture"}}
	case "vsys":
		data = []map[string]any{{"id": "0", "name": "root"}, {"id": "1", "name": "inventory-vsys"}}
	case "websecuritylog":
		data = []map[string]any{{"id": "security-17"}, {"id": "security-18"}}
	}
	records(w, data, len(data))
}
