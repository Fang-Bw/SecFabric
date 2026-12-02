package mockvendor

import (
	"encoding/json"
	"net/http"
	"net/netip"
	"strings"
)

// New answers only the requested indicator and does not prepopulate story IOCs.
func New(_ int64, _ string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if r.Method != http.MethodGet || len(parts) != 4 || parts[0] != "indicators" {
			http.NotFound(w, r)
			return
		}
		kind, indicator, section := parts[1], parts[2], parts[3]
		if kind != "IPv4" && kind != "domain" {
			http.NotFound(w, r)
			return
		}
		if kind == "IPv4" {
			ip, err := netip.ParseAddr(indicator)
			if err != nil || !ip.Is4() {
				http.Error(w, "invalid IPv4", 400)
				return
			}
		}
		if indicator == "" || len(indicator) > 253 {
			http.Error(w, "invalid indicator", 400)
			return
		}
		var body map[string]any
		switch section {
		case "general":
			body = map[string]any{"indicator": indicator}
			if kind == "IPv4" {
				body["reputation"] = 0
				body["asn"] = "AS64500"
				body["country_name"] = "Example"
				body["country_code"] = "ZZ"
				body["latitude"] = 0
				body["longitude"] = 0
			}
		case "malware":
			body = map[string]any{"count": 0, "data": []any{}}
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	})
}
