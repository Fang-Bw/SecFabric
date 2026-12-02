// Package mockvendor provides independently authored, bounded protocol fixtures.
package mockvendor

import (
	_ "embed"
	"encoding/json"
	"net/http"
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
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(raw)
}
func (s *server) authorized(r *http.Request) bool {
	return r.Header.Get("Authorization") == "Bearer "+s.credential
}
