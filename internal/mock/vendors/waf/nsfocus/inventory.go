package nsfocus

import (
	"fmt"
	"net/http"
	"strconv"
)

// NewInventory supplies two exact managed host policies, outside story targets.
func NewInventory(seed int64, credential string) http.Handler {
	s := New(seed, credential).(*server)
	for i := 1; i <= 2; i++ {
		ip := fmt.Sprintf("198.51.100.%d", 200+i)
		s.rows = append(s.rows, map[string]any{
			"id": fmt.Sprintf("m1-policy-%d", i), "name": "secfabric-" + ip, "index": strconv.Itoa(i),
			"protocol": "0", "alarm": "1", "action": "2", "enabled": "true",
			"iptables": []any{map[string]any{
				"src":    map[string]any{"iplist": []any{map[string]any{"ip": ip, "mask": "255.255.255.255"}}, "port1": "0", "port2": "0", "typeid": "0"},
				"dst":    map[string]any{"iplist": []any{map[string]any{"ip": "0.0.0.0", "mask": "0.0.0.0"}}, "port1": "0", "port2": "0", "typeid": "0"},
				"mulsrc": "false", "id": "0",
			}},
		})
	}
	return s
}
