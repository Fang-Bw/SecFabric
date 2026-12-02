package mock

import "github.com/JimWen/secfabric/internal/mock/vendors/waf/huaweicloud"

func init() {
	Register(Definition{
		ID:   "waf/huaweicloud-waf-inventory",
		Auth: []string{"SDK-HMAC-SHA256"}, Pagination: []string{"page/pagesize"},
		Capabilities: []string{"waf.site.read", "waf.rule.read", "blocklist.read", "allowlist.read", "network.block_ip", "network.unblock_ip"},
		Datasets:     []string{"config-site", "config-policy", "config-ip-rule"},
	}, vendor(huaweicloud.NewInventory))
}
