package mock

import (
	qianxinweb "github.com/JimWen/secfabric/internal/mock/vendors/firewall/qianxin/secgate3600-http-x"
	"github.com/JimWen/secfabric/internal/mock/vendors/firewall/secgate"
	"github.com/JimWen/secfabric/internal/mock/vendors/waf/huaweicloud"
	"github.com/JimWen/secfabric/internal/mock/vendors/waf/safeline"
)

func init() {
	Register(Definition{ID: "firewall/qianxin-secgate3600-v3-6-6-0", Demo: vendorDemo(map[string]any{"interface_verified": true}, "password"), Auth: []string{"session cookie"}, Pagination: []string{"page_index/page_size"}, Capabilities: []string{"device.health", "blocklist.read", "network.policy.read", "network.block_ip", "network.unblock_ip"}, Datasets: []string{"config-blacklist", "config-policy"}}, vendor(secgate.New))
	Register(Definition{ID: "firewall/qianxin-secgate3600-web", Demo: b2Demo(), Auth: []string{"web session"}, Capabilities: []string{"device.health"}}, vendor(qianxinweb.New))
	Register(Definition{ID: "waf/chaitin-safeline-v1-0-0", Demo: vendorDemo(map[string]any{"block_group_id": "17", "block_group_enforced": true, "interface_verified": true}, "api_token"), Auth: []string{"apikey-header"}, Pagination: []string{"offset/count"}, Capabilities: []string{"device.health", "blocklist.read", "network.block_ip", "network.unblock_ip", "x-chaitin.waf.attack_log.read", "network.address_group.read", "network.address_group.add_member", "network.address_group.remove_member"}, Datasets: []string{"alert-attack-aggregate", "metric-attack", "config-detector", "config-address-group"}}, vendor(safeline.New))
	Register(Definition{ID: "waf/huaweicloud-waf", Demo: vendorDemo(map[string]any{"ak": "fake-mock-ak", "project_id": "fake-project", "policy_id": "fake-policy", "policy_enforced": true, "interface_verified": true}, "sk"), Auth: []string{"SDK-HMAC-SHA256"}, Pagination: []string{"page/pagesize"}, Capabilities: []string{"waf.site.read", "waf.rule.read", "blocklist.read", "allowlist.read", "network.block_ip", "network.unblock_ip"}, Datasets: []string{"config-site", "config-policy", "config-ip-rule"}}, vendor(huaweicloud.New))
}
