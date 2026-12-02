package mockvendor

import (
	"fmt"
	"net/http"
)

// NewInventory exposes two independently authored reverse-proxy sites.
func NewInventory(seed int64, credential string) http.Handler {
	s := New(seed, credential).(*server)
	for i := 1; i <= 2; i++ {
		s.sites[i] = map[string]any{
			"id": i, "name": fmt.Sprintf("m1-site-%d", i), "description": "synthetic inventory", "enable": 0,
			"http_type": "http", "ip": fmt.Sprintf("198.51.100.%d", 200+i), "port": 80,
			"server_name": []any{fmt.Sprintf("m1-%d.example.test", i)}, "net_mode": 0, "safe_mode": 0,
			"upstream": map[string]any{"http_type": "http", "load_balance_algo": "round_robin", "server_addr": []any{map[string]any{"ip": "192.0.2.200", "port": 8000, "weight": 0}}},
		}
	}
	s.next = 3
	return s
}
