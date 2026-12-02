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
	if !s.validRequest(r) {
		reject(w, 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(raw)
}
func (s *server) authorized(r *http.Request) bool {
	username, password, ok := r.BasicAuth()
	return ok && username == "demo" && password == s.credential
}
func (s *server) validRequest(r *http.Request) bool {
	if r.Method == "POST" {
		return s.validSearch(r)
	}
	return true
}
func (s *server) validSearch(r *http.Request) bool {
	var b struct {
		Query struct {
			SQL   string `json:"sql"`
			Mode  string `json:"sql_mode"`
			Start int64  `json:"start_time"`
			End   int64  `json:"end_time"`
		} `json:"query"`
		Size int `json:"size"`
		From int `json:"from"`
	}
	if json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&b) != nil {
		return false
	}
	return b.Query.Mode == "full" && b.Query.SQL != "" && b.Query.Start <= b.Query.End && b.Size > 0 && b.Size <= 10000 && b.From >= 0
}
