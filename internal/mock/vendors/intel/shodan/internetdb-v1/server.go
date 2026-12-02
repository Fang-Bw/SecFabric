package mockvendor

import (
	"encoding/json"
	"net/http"
	"net/netip"
	"strings"
)

// New returns a current empty exposure record for the queried IP, never a seeded IOC.
func New(_ int64, _ string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target := strings.TrimPrefix(r.URL.Path, "/")
		ip, err := netip.ParseAddr(target)
		if r.Method != http.MethodGet || err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ip": ip.String(), "hostnames": []string{}, "ports": []int{}, "cpes": []string{}, "tags": []string{}, "vulns": []string{}})
	})
}
