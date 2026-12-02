package mockvendor

import (
	"encoding/json"
	"net/http"
	"net/netip"
	"sync"
)

type server struct {
	mu         sync.Mutex
	credential string
	session    bool
	targets    map[string]bool
}

func New(_ int64, credential string) http.Handler {
	return &server{credential: credential, targets: map[string]bool{}}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	var body map[string]any
	if r.Method == "POST" && json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
		w.WriteHeader(400)
		return
	}
	if r.Method == "POST" && r.URL.Path == "/v2.0/api/web_login/ddos" {
		if body["userpwd"] != s.credential || body["username"] == "" {
			w.WriteHeader(401)
			return
		}
		s.session = true
		_ = json.NewEncoder(w).Encode(map[string]any{"result": "0", "message": map[string]any{"token": "fake-b3-venus"}})
		return
	}
	if !s.session || r.Header.Get("Authorization") != "Bearer fake-b3-venus" {
		w.WriteHeader(401)
		return
	}
	result := "0"
	switch r.Method + " " + r.URL.Path {
	case "POST /v2.0/api/web_logout/ddos":
		s.session = false
	case "DELETE /v2.0/api/ip_bwlist/info":
		ip := r.URL.Query().Get("iplist")
		if !s.targets[ip] {
			result = "-391204"
		}
		delete(s.targets, ip)
	case "POST /v2.0/api/ip_bwlist/info":
		ips, ok := body["ipadd"].([]any)
		if !ok || len(ips) == 0 || body["listtype"] != "100" || body["ipdirection"] != float64(1) || body["ipstate"] != float64(100) {
			w.WriteHeader(400)
			return
		}
		for _, raw := range ips {
			ip, ok := raw.(string)
			if !ok {
				w.WriteHeader(400)
				return
			}
			if _, err := netip.ParseAddr(ip); err != nil {
				w.WriteHeader(400)
				return
			}
		}
		for _, raw := range ips {
			ip := raw.(string)
			if s.targets[ip] {
				result = "-391201"
			}
			s.targets[ip] = true
		}
	default:
		http.NotFound(w, r)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"result": result, "message": "fixture"})
}
