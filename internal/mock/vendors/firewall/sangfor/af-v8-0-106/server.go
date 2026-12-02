// Package af106 provides a separate AF 8.0.106 session and raw-read fixture.
package af106

import (
	"encoding/json"
	"net/http"
	"strings"
)

// New returns an independent fixture; it makes no response-field or mutation claim.
func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "/api/v1/namespaces/public/"
		if r.URL.Path == prefix+"login" && r.Method == http.MethodPost {
			var in struct {
				Name     string `json:"name"`
				Password string `json:"password"`
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil || in.Name == "" || in.Password != credential {
				http.Error(w, "authentication failed", 401)
				return
			}
			reply(w, map[string]any{"loginResult": map[string]any{"token": credential}})
			return
		}
		cookie, err := r.Cookie("token")
		if err != nil || cookie.Value != credential {
			http.Error(w, "authentication failed", 401)
			return
		}
		if !strings.HasPrefix(r.URL.Path, prefix) || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		switch strings.TrimPrefix(r.URL.Path, prefix) {
		case "systemversion", "alarm/events", "alarm/notifications", "alarm/messages", "topnconfig", "interfaces", "interfaces/status", "keepalive":
			reply(w, map[string]any{"fixture": true})
		default:
			http.NotFound(w, r)
		}
	})
}
func reply(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": data})
}
