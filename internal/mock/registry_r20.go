package mock

import "github.com/JimWen/secfabric/internal/mock/vendors/loadbalancer/f5"

func init() {
	Register(Definition{
		ID:           "loadbalancer/f5-bigip-ltm-gtm",
		Demo:         vendorDemo(map[string]any{}, "password"),
		Auth:         []string{"X-F5-Auth-Token session"},
		Pagination:   []string{"complete collection; nested nextLink rejected"},
		Capabilities: []string{"device.health", "lb.virtual_server.read", "lb.gslb.read", "network.nat.read"},
		Datasets:     []string{"config-load-balancer", "config-gslb", "config-nat"},
	}, vendor(f5.New))
}
