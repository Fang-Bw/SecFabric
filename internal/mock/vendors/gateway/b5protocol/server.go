// Package b5protocol supplies independent wire simulators for the B5 gateway
// adapters. Profiles contain only synthetic responses and interface facts.
package b5protocol

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

type Route struct {
	Method   string          `json:"method"`
	Path     string          `json:"path"`
	Action   string          `json:"action"`
	Response json.RawMessage `json:"response"`
}
type Profile struct {
	Auth   string  `json:"auth"`
	Routes []Route `json:"routes"`
}
type server struct {
	profile    Profile
	credential string
	seed       int64
	mu         sync.Mutex
	rules      []map[string]any
}

// New never opens a listener; the mock host owns its lifecycle and fault modes.
func New(profile []byte, seed int64, credential string) http.Handler {
	s := &server{seed: seed, credential: credential}
	if err := json.Unmarshal(profile, &s.profile); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "invalid synthetic profile", 500) })
	}
	return s
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		write(w, 400, map[string]any{"error": "body limit exceeded"})
		return
	}
	if !authorized(s.profile.Auth, s.credential, r, body) {
		write(w, 401, map[string]any{"error": "authentication failed"})
		return
	}
	for _, route := range s.profile.Routes {
		if route.Method != r.Method || !matches(route.Path, r.URL.Path) || route.Action != "" && route.Action != r.Header.Get("X-TC-Action") {
			continue
		}
		s.respond(w, r, route, body)
		return
	}
	write(w, 404, map[string]any{"error": "unknown synthetic endpoint"})
}
func matches(pattern, path string) bool {
	parts := strings.Split(pattern, "/")
	actual := strings.Split(path, "/")
	if len(parts) != len(actual) {
		return false
	}
	for i, p := range parts {
		if p != "*" && p != actual[i] {
			return false
		}
		if p == "*" && actual[i] == "" {
			return false
		}
	}
	return true
}
func (s *server) respond(w http.ResponseWriter, r *http.Request, route Route, body []byte) {
	var result map[string]any
	if err := json.Unmarshal(route.Response, &result); err != nil {
		write(w, 500, map[string]any{"error": "invalid response profile"})
		return
	}
	if len(body) > 0 && !json.Valid(body) {
		write(w, 400, map[string]any{"error": "invalid JSON"})
		return
	}
	if s.profile.Auth == "ctyun" && strings.HasSuffix(r.URL.Path, "/accessControlInsert") {
		s.insertRule(w, body)
		return
	}
	paginate(result, r, body)
	write(w, 200, result)
}
func (s *server) insertRule(w http.ResponseWriter, body []byte) {
	var input struct {
		Domains []string         `json:"domains"`
		Rules   []map[string]any `json:"accessControlConfigs"`
	}
	if err := json.Unmarshal(body, &input); err != nil || len(input.Domains) == 0 || len(input.Rules) == 0 {
		write(w, 400, map[string]any{"error": "rule and domain required"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rules = append(s.rules, input.Rules...)
	write(w, 200, map[string]any{"code": "100000", "data": []any{map[string]any{"domain": input.Domains[0], "successIds": []int64{s.seed + int64(len(s.rules))}}}})
}
func paginate(value map[string]any, r *http.Request, body []byte) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	var payload struct {
		Offset int `json:"Offset"`
	}
	_ = json.Unmarshal(body, &payload)
	if offset == 0 {
		offset = payload.Offset
	}
	if offset == 0 && page <= 1 {
		return
	}
	clearLists(value)
}
func clearLists(value map[string]any) {
	for key, v := range value {
		if nested, ok := v.(map[string]any); ok {
			clearLists(nested)
			continue
		}
		if _, ok := v.([]any); ok && listField.MatchString(key) {
			value[key] = []any{}
		}
	}
}

var listField = regexp.MustCompile(`^(list|items|results|result|certificates|Certificates|zones|recordsets|noSupLinks)$`)

func write(w http.ResponseWriter, status int, value any) {
	var b bytes.Buffer
	if err := json.NewEncoder(&b).Encode(value); err != nil {
		http.Error(w, "synthetic response encoding failed", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", fmt.Sprint(b.Len()))
	w.WriteHeader(status)
	_, _ = w.Write(b.Bytes())
}
