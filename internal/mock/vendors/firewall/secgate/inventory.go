package secgate

import "net/http"

// NewInventory adds a removable managed entry alongside the neutral baseline.
func NewInventory(seed int64, credential string) http.Handler {
	s := New(seed, credential).(*server)
	s.rows = append(s.rows, map[string]any{"ip_start": "198.51.100.201", "ip_end": "198.51.100.201", "enable": "enable", "desc": "secfabric", "schedule": "always"})
	return s
}
