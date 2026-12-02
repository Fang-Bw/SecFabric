// Package mockvendor implements Dongjian token authentication and representative
// read routes. Payload fields are synthetic, not normalized field evidence.
package mockvendor

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

func New(seed int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if credential == "" || r.Header.Get("token") != credential {
			protocol.Error(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if r.Method != http.MethodGet {
			protocol.Error(w, http.StatusNotFound, "unsupported mock route")
			return
		}
		resource := ""
		switch r.URL.Path {
		case "/api/v2/project/":
			resource = "project"
		case "/api/v2/template/":
			resource = "template"
		default:
			protocol.Error(w, http.StatusNotFound, "unsupported mock route")
			return
		}
		rows := []any{
			map[string]any{"id": fmt.Sprintf("synthetic-%s-%d-1", resource, seed), "name": "synthetic-" + resource + "-one"},
			map[string]any{"id": fmt.Sprintf("synthetic-%s-%d-2", resource, seed), "name": "synthetic-" + resource + "-two"},
		}
		page := protocol.Paginate(len(rows), r.URL.Query(), "offset/limit")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": rows[page.Start:page.End], "total": len(rows)})
	})
}
