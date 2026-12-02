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
	if r.URL.Path == "/api/v1/targets" {
		if r.URL.Query().Has("scrape_pool") {
			reject(w, 400)
			return
		}
		raw = filterTargets(raw, r.URL.Query().Get("scrapePool"))
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(raw)
}
func (s *server) authorized(r *http.Request) bool {
	return r.Header.Get("Authorization") == "Bearer "+s.credential
}

func filterTargets(raw json.RawMessage, pool string) json.RawMessage {
	if pool == "" {
		return raw
	}
	var payload struct {
		Status string `json:"status"`
		Data   struct {
			Active  []map[string]any `json:"activeTargets"`
			Dropped []any            `json:"droppedTargets"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		panic("invalid target fixture")
	}
	selected := []map[string]any{}
	for _, target := range payload.Data.Active {
		if target["scrapePool"] == pool {
			selected = append(selected, target)
		}
	}
	payload.Data.Active = selected
	result, err := json.Marshal(payload)
	if err != nil {
		panic("invalid target fixture")
	}
	return result
}
