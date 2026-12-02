// Package mockvendor implements 360 Firewall login and representative object reads.
// The object payloads are explicitly synthetic and do not establish field mappings.
package mockvendor

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

func New(seed int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/login" && r.Method == http.MethodPost {
			login(w, r, credential)
			return
		}
		if credential == "" || r.Header.Get("Authorization") != protocol.Token(credential) {
			protocol.Error(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if r.Method != http.MethodGet || (r.URL.Path != "/addressgroup" && r.URL.Path != "/addressobj") {
			protocol.Error(w, http.StatusNotFound, "unsupported mock route")
			return
		}
		resource := r.URL.Path[1:]
		_ = json.NewEncoder(w).Encode(map[string]any{"result": true, "data": []any{
			map[string]any{"id": fmt.Sprintf("synthetic-%s-%d-1", resource, seed), "name": "synthetic-" + resource + "-one"},
			map[string]any{"id": fmt.Sprintf("synthetic-%s-%d-2", resource, seed), "name": "synthetic-" + resource + "-two"},
		}})
	})
}

func login(w http.ResponseWriter, r *http.Request, credential string) {
	var body struct {
		User     string `json:"user"`
		Password string `json:"pwd"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body) != nil || credential == "" || body.User != "fake-m2-user" || body.Password != credential {
		protocol.Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"result": true, "authorization": protocol.Token(credential)})
}
