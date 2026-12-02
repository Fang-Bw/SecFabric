package mockvendor

import (
	"encoding/json"
	"fmt"
	sangformock "github.com/JimWen/secfabric/internal/mock/vendors/ndr/sangfor"
	"net/http"
	"strconv"
	"strings"
)

// New serves independently authored, deterministic protocol data on the caller's listener.
func New(seed int64, credential string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/xdr/v1/incidents/list", respond("{\"code\":\"Success\",\"data\":{\"total\":1,\"page\":1,\"pageSize\":20,\"item\":[{\"id\":\"fixture-record\"}]}}", seed))
	mux.HandleFunc("POST /api/xdr/v1/alerts/list", respond("{\"code\":\"Success\",\"data\":{\"total\":1,\"page\":1,\"pageSize\":20,\"item\":[{\"id\":\"fixture-record\"}]}}", seed))
	mux.HandleFunc("POST /api/xdr/v1/assets/list", respond("{\"code\":\"Success\",\"data\":{\"total\":1,\"page\":1,\"pageSize\":20,\"item\":[{\"id\":\"fixture-record\"}]}}", seed))
	mux.HandleFunc("POST /api/xdr/v1/riskassets/list", respond("{\"code\":\"Success\",\"data\":{\"total\":1,\"page\":1,\"pageSize\":20,\"item\":[{\"id\":\"fixture-record\"}]}}", seed))
	mux.HandleFunc("POST /api/xdr/v1/vuls/risk/list", respond("{\"code\":\"Success\",\"data\":{\"total\":1,\"page\":1,\"pageSize\":20,\"item\":[{\"id\":\"fixture-record\"}]}}", seed))
	mux.HandleFunc("GET /api/xdr/v1/alerts/{uuid}/proof", respond("{\"code\":\"Success\",\"data\":{\"proofType\":\"network\",\"sourceIp\":\"192.0.2.72\"}}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incidents/{uuid}/proof", respond("{\"code\":\"Success\",\"data\":{\"proofType\":\"network\",\"sourceIp\":\"192.0.2.72\"}}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incidents/{uuid}/entities/process", respond("{\"code\":\"Success\",\"data\":{\"items\":[]}}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incidents/{uuid}/entities/file", respond("{\"code\":\"Success\",\"data\":{\"items\":[]}}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incidents/{uuid}/entities/host", respond("{\"code\":\"Success\",\"data\":{\"items\":[]}}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incidents/{uuid}/entities/ip", respond("{\"code\":\"Success\",\"data\":{\"items\":[]}}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incidents/{uuid}/entities/innerip", respond("{\"code\":\"Success\",\"data\":{\"items\":[]}}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incidents/{uuid}/entities/dns", respond("{\"code\":\"Success\",\"data\":{\"items\":[]}}", seed))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := sangformock.VerifyXDR(r, credential, true); !ok {
			http.Error(w, "authentication failed", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func respond(fixture string, seed int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Fixture identities are seed-derived and do not reserve integration-story targets.
		payload := fixture
		ip := fmt.Sprintf("192.0.2.%d", 1+(uint64(seed)%200))
		for _, old := range []string{"192.0.2.41", "192.0.2.72", "198.51.100.8"} {
			payload = strings.ReplaceAll(payload, old, ip)
		}
		var body map[string]any
		if err := json.Unmarshal([]byte(payload), &body); err != nil {
			http.Error(w, "invalid fixture", 500)
			return
		}
		if page, _ := strconv.Atoi(r.URL.Query().Get("page")); page > 1 {
			if _, ok := body["items"]; ok {
				body["items"] = []any{}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}
}
