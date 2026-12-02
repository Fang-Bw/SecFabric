package mockvendor

import (
	"crypto/hmac"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/JimWen/secfabric/internal/mock/vendors/intel/threatbook/fixture"
)

// New serves independently authored protocol fixtures; callers own its listener.
func New(seed int64, credential string) http.Handler {
	base := fixture.New("ngtip-v5", seed, credential)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/tip_api/v5/vuln" {
			serveVulnerabilities(w, r, credential)
			return
		}
		base.ServeHTTP(w, r)
	})
}

// The mock models only the evidenced identifier field and one synthetic record.
// Empty exact matches must stay empty when a dataset pushes its filter upstream.
func serveVulnerabilities(w http.ResponseWriter, r *http.Request, credential string) {
	w.Header().Set("Content-Type", "application/json")
	q := r.URL.Query()
	if credential == "" || len(q["apikey"]) != 1 || !hmac.Equal([]byte(q.Get("apikey")), []byte(credential)) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{"response_code": 1003})
		return
	}
	const fixtureID = "CVE-2026-12345"
	items := []any{}
	filter := q.Get("vuln_id")
	if filter == "" || slices.Contains(strings.Split(filter, ","), fixtureID) {
		items = append(items, map[string]any{"basic_info": map[string]any{"vuln_id": fixtureID}})
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"response_code": 0, "data": map[string]any{"total_records": len(items), "items": items}})
}
