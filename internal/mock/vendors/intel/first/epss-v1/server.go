package mockvendor

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// New scores only caller-supplied CVE identifiers; there is no seeded IOC list.
func New(seed int64, _ string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/data/v1/epss" {
			http.NotFound(w, r)
			return
		}
		ids := strings.Split(r.URL.Query().Get("cve"), ",")
		limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
		if err != nil || limit != len(ids) || ids[0] == "" {
			http.Error(w, "invalid query", 400)
			return
		}
		rows := []any{}
		for _, id := range ids {
			rows = append(rows, map[string]any{"cve": id, "epss": strconv.FormatFloat(float64((seed%80+80)%80+1)/100, 'f', 2, 64), "percentile": "0.84", "date": "2026-10-06"})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "OK", "total": len(rows), "data": rows})
	})
}
