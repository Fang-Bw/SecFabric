// Package mockvendor independently models the pinned SecureSphere HTTP shapes.
package mockvendor

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

type server struct {
	mu       sync.Mutex
	password string
	objects  map[string]map[string]any
}

// New includes the configured demo group; customer groups and policies remain absent.
func New(_ int64, credential string) http.Handler {
	return &server{password: credential, objects: map[string]map[string]any{
		"conf/ipGroups/secfabric-managed": {"entries": []any{
			map[string]any{"type": "single", "ipAddressFrom": "198.51.100.241", "ipAddressTo": "198.51.100.241", "networkAddress": nil, "cidrMask": nil},
			map[string]any{"type": "single", "ipAddressFrom": "198.51.100.242", "ipAddressTo": "198.51.100.242", "networkAddress": nil, "cidrMask": nil},
		}},
	}}
}
func emit(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prefix := "/SecureSphere/api/v1/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		http.NotFound(w, r)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, prefix)
	if path == "auth/session" && r.Method == "POST" {
		u, p, ok := r.BasicAuth()
		if !ok || u != "demo" || p != s.password {
			emit(w, 401, map[string]any{})
			return
		}
		emit(w, 200, map[string]string{"session-id": "JSESSIONID=fake-b2-session"})
		return
	}
	if r.Header.Get("Cookie") != "JSESSIONID=fake-b2-session" {
		emit(w, 401, map[string]any{})
		return
	}
	if path == "administration/version" && r.Method == "GET" {
		emit(w, 200, map[string]string{"serverVersion": "13.6.90"})
		return
	}
	if path == "conf/sites" && r.Method == "GET" {
		emit(w, 200, map[string]any{"sites": []string{}})
		return
	}
	if strings.HasPrefix(path, "conf/serverGroups/") && r.Method == "GET" {
		emit(w, 200, map[string]any{"server-groups": []string{}})
		return
	}
	if strings.HasPrefix(path, "conf/webServices/") && r.Method == "GET" {
		emit(w, 200, map[string]any{"web-services": []string{}})
		return
	}
	if !strings.HasPrefix(path, "conf/ipGroups/") && !strings.HasPrefix(path, "conf/webServiceCustomPolicies/") {
		http.NotFound(w, r)
		return
	}
	s.object(w, r, path)
}
func (s *server) object(w http.ResponseWriter, r *http.Request, path string) {
	item, found := s.objects[path]
	if r.Method == "GET" {
		if !found {
			emit(w, 404, map[string]any{})
			return
		}
		emit(w, 200, item)
		return
	}
	var body map[string]any
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
		emit(w, 400, map[string]any{})
		return
	}
	if r.Method == "POST" {
		if found {
			emit(w, 409, map[string]any{})
			return
		}
		s.objects[path] = body
		emit(w, 200, map[string]any{})
		return
	}
	if r.Method != "PUT" {
		emit(w, 405, map[string]any{})
		return
	}
	if !found {
		emit(w, 404, map[string]any{})
		return
	}
	if strings.HasPrefix(path, "conf/ipGroups/") {
		s.members(item, body)
	} else {
		for k, v := range body {
			item[k] = v
		}
	}
	emit(w, 200, map[string]any{})
}
func (s *server) members(item, body map[string]any) {
	entries, _ := item["entries"].([]any)
	changes, _ := body["entries"].([]any)
	for _, change := range changes {
		v, ok := change.(map[string]any)
		if !ok {
			continue
		}
		ip := v["ipAddressFrom"]
		kept := []any{}
		for _, entry := range entries {
			old, _ := entry.(map[string]any)
			if old["ipAddressFrom"] != ip {
				kept = append(kept, entry)
			}
		}
		if v["operation"] == "add" {
			delete(v, "operation")
			kept = append(kept, v)
		}
		entries = kept
	}
	item["entries"] = entries
}
