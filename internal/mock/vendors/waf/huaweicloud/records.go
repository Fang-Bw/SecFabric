package huaweicloud

import (
	"fmt"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
)

func (s *server) sites() []map[string]any {
	rows := []map[string]any{}
	hosts := datasources.World(s.seed)
	for i, h := range hosts {
		id := fmt.Sprintf("fake-site-%02d", i)
		if i == len(hosts)-1 {
			// Keep the existing story sites and make the package's named sample real.
			id = "fake-site"
		}
		rows = append(rows, map[string]any{"id": id, "hostname": h.Name + ".example", "policyid": "fake-policy", "access_code": fmt.Sprintf("fake-access-%02d", i), "protect_status": "OPEN", "timestamp": int64(1791331200000)})
	}
	return rows
}
func (s *server) seedRules() []map[string]any {
	rows := []map[string]any{}
	for i, h := range datasources.World(s.seed) {
		rows = append(rows, rule(fmt.Sprintf("fake-rule-%02d", i), h.IP, 0))
	}
	return rows
}
func rule(id, ip string, white int) map[string]any {
	return map[string]any{"id": id, "name": id, "addr": ip, "white": white, "description": "Shared synthetic story", "timestamp": int64(1791331200000)}
}
