package mockvendor

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"net/netip"
	"sync"
)

type adsServer struct {
	mu         sync.Mutex
	credential string
	blocked    map[string]bool
}

// New has no preset targets. Its state changes only through authenticated calls.
func New(_ int64, credential string) http.Handler {
	return &adsServer{credential: credential, blocked: map[string]bool{}}
}

func (s *adsServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if subtle.ConstantTimeCompare([]byte(q.Get("auth_key")), []byte(s.credential)) != 1 {
		adsJSON(w, http.StatusUnauthorized, map[string]any{"error": "authentication required"})
		return
	}
	if r.Method != http.MethodGet || r.URL.Path != "/facade/unifiedInterface.php" {
		http.NotFound(w, r)
		return
	}
	ip, err := netip.ParseAddr(q.Get("ip"))
	if err != nil || !ip.Is4() || q.Get("target") != "blackList" {
		adsJSON(w, http.StatusOK, map[string]any{"error_code": 1001, "message": "invalid target"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch q.Get("action_type") {
	case "add":
		if s.blocked[ip.String()] {
			adsJSON(w, http.StatusOK, map[string]any{"content": map[string]any{"actionErrors": []string{"记录已在黑名单中"}}})
			return
		}
		s.blocked[ip.String()] = true
	case "delete":
		delete(s.blocked, ip.String())
	default:
		adsJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid action"})
		return
	}
	adsJSON(w, http.StatusOK, map[string]any{"success": true})
}

func adsJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
