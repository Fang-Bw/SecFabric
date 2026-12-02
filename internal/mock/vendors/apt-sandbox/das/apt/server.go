// Package mockvendor supplies a deterministic, independently authored DAS inventory.
package mockvendor

import (
	"encoding/json"
	"net/http"
)

func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("apikey") != credential {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":401}`))
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/openapi/asset/list" {
			http.NotFound(w, r)
			return
		}
		var q struct {
			Offset, Limit int
			IP            string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&q) != nil || q.Offset < 0 || q.Limit <= 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		rows := []map[string]any{}
		total := 0
		if q.IP == "" || q.IP == "192.0.2.61" {
			total = 1
			if q.Offset == 0 {
				rows = append(rows, map[string]any{"ip": "192.0.2.61", "mac": "02:00:00:00:00:61", "firstFoundTime": "2025-01-02 00:00:00", "lastFoundTime": "2026-01-01 00:00:00"})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "total": total, "data": rows})
	})
}
