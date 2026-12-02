// Package mockvendor implements 360 WAF session authentication and representative
// reads. Synthetic payload fields do not establish normalized dataset mappings.
package mockvendor

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

func New(seed int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/rest/api/login" && r.Method == http.MethodPost {
			login(w, r, credential)
			return
		}
		if !authorized(r, credential) {
			protocol.Error(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if r.Method != http.MethodGet || (r.URL.Path != "/rest/api/ad" && r.URL.Path != "/rest/api/website") {
			protocol.Error(w, http.StatusNotFound, "unsupported mock route")
			return
		}
		var query map[string]any
		if json.Unmarshal([]byte(r.URL.Query().Get("query")), &query) != nil || query == nil {
			protocol.Error(w, http.StatusBadRequest, "query must be a JSON object")
			return
		}
		resource := "ad"
		if r.URL.Path == "/rest/api/website" {
			resource = "website"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": []any{
			map[string]any{"id": fmt.Sprintf("synthetic-%s-%d-1", resource, seed), "name": "synthetic-" + resource + "-one"},
			map[string]any{"id": fmt.Sprintf("synthetic-%s-%d-2", resource, seed), "name": "synthetic-" + resource + "-two"},
		}})
	})
}

func authorized(r *http.Request, credential string) bool {
	if credential == "" {
		return false
	}
	for name, value := range map[string]string{"username": "fake-m2-user", "token": protocol.Token(credential), "fromrootvsys": "1", "role": "admin", "vsysId": "0"} {
		c, err := r.Cookie(name)
		if err != nil || c.Value != value {
			return false
		}
	}
	return true
}

func login(w http.ResponseWriter, r *http.Request, credential string) {
	var body struct{ Username, Password, Lang string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body) != nil || credential == "" || body.Username != base64.StdEncoding.EncodeToString([]byte("fake-m2-user")) || body.Password != base64.StdEncoding.EncodeToString([]byte(credential)) || body.Lang != "zh_CN" {
		protocol.Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": []any{map[string]any{"token": protocol.Token(credential), "fromrootvsys": 1, "role": "admin", "vsysId": 0}}})
}
