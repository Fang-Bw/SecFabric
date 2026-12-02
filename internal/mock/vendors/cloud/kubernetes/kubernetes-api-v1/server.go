// Package mockvendor provides independently authored, bounded protocol fixtures.
package mockvendor

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

//go:embed responses.json
var responses []byte

type server struct {
	credential string
	seed       int64
	routes     map[string]json.RawMessage
}

// New returns an isolated simulator. It never starts a listener.
func New(seed int64, credential string) http.Handler {
	routes := map[string]json.RawMessage{}
	if err := json.Unmarshal(responses, &routes); err != nil {
		panic("invalid embedded fixture")
	}
	return &server{credential: credential, seed: seed, routes: routes}
}
func reject(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"error":"fixture request rejected"}`))
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	if !s.authorized(r) {
		reject(w, 401)
		return
	}
	raw, ok := s.routes[r.Method+" "+r.URL.Path]
	if !ok {
		reject(w, 404)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/log") {
		var value string
		if json.Unmarshal(raw, &value) != nil {
			reject(w, 500)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(value))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if strings.HasSuffix(r.URL.Path, "/pods") || strings.HasSuffix(r.URL.Path, "/services") || strings.HasSuffix(r.URL.Path, "/deployments") || strings.HasSuffix(r.URL.Path, "/namespaces") || strings.HasSuffix(r.URL.Path, "/nodes") {
		s.page(w, r, raw)
		return
	}
	_, _ = w.Write(raw)
}
func (s *server) authorized(r *http.Request) bool {
	return r.Header.Get("Authorization") == "Bearer "+s.credential
}
func (s *server) page(w http.ResponseWriter, r *http.Request, raw json.RawMessage) {
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil {
		reject(w, 500)
		return
	}
	items, ok := body["items"].([]any)
	if !ok {
		reject(w, 500)
		return
	}
	if value := r.URL.Query().Get("labelSelector"); value != "" && value != "app=sample" {
		items = []any{}
	}
	if value := r.URL.Query().Get("fieldSelector"); value != "" && value != "metadata.name=sample" {
		items = []any{}
	}
	size := 1000
	if value := r.URL.Query().Get("limit"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 {
			reject(w, 400)
			return
		}
		size = n
	}
	start := 0
	if value := r.URL.Query().Get("continue"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 0 || n > len(items) {
			reject(w, 400)
			return
		}
		start = n
	}
	end := min(start+size, len(items))
	body["items"] = items[start:end]
	next := ""
	if end < len(items) {
		next = strconv.Itoa(end)
	}
	body["metadata"] = map[string]any{"resourceVersion": fmt.Sprint(s.seed), "continue": next}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		return
	}
}
