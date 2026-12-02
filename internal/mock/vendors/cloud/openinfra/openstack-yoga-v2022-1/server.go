// Package mockvendor provides independently authored, bounded protocol fixtures.
package mockvendor

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"sync"
)

//go:embed responses.json
var responses []byte

type server struct {
	credential    string
	seed          int64
	routes        map[string]json.RawMessage
	mu            sync.Mutex
	authenticated bool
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
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method == "POST" && r.URL.Path == "/v3/auth/tokens" {
		s.login(w, r)
		return
	}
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
	return s.authenticated && r.Header.Get("X-Auth-Token") == "fake-observe-session"
}

type domain struct {
	Name string `json:"name"`
}
type user struct {
	Name     string `json:"name"`
	Password string `json:"password"`
	Domain   domain `json:"domain"`
}
type passwordIdentity struct {
	User user `json:"user"`
}
type identity struct {
	Methods  []string         `json:"methods"`
	Password passwordIdentity `json:"password"`
}
type project struct {
	Name   string `json:"name"`
	Domain domain `json:"domain"`
}
type scope struct {
	Project project `json:"project"`
}
type auth struct {
	Identity identity `json:"identity"`
	Scope    scope    `json:"scope"`
}
type tokenRequest struct {
	Auth auth `json:"auth"`
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var b tokenRequest
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&b) != nil {
		reject(w, 400)
		return
	}
	identity := b.Auth.Identity
	project := b.Auth.Scope.Project
	if len(identity.Methods) != 1 || identity.Methods[0] != "password" || identity.Password.User.Name != "demo" || identity.Password.User.Password != s.credential || identity.Password.User.Domain.Name != "Default" || project.Name != "lab" || project.Domain.Name != "Default" {
		reject(w, 401)
		return
	}
	s.authenticated = true
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Subject-Token", "fake-observe-session")
	w.WriteHeader(201)
	_, _ = w.Write([]byte(`{"token":{"project":{"id":"project-71"},"catalog":[]}}`))
}
