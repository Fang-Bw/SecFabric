package mock

import (
	"net/http"

	"github.com/JimWen/secfabric/internal/mock/vendors/edr/huorong"
	"github.com/JimWen/secfabric/internal/mock/vendors/firewall/dptech"
	"github.com/JimWen/secfabric/internal/mock/vendors/firewall/hillstone"
	"github.com/JimWen/secfabric/internal/mock/vendors/firewall/onesig"
	"github.com/JimWen/secfabric/internal/mock/vendors/firewall/sangfor"
	"github.com/JimWen/secfabric/internal/mock/vendors/identity/atrust"
)

func vendor(build func(int64, string) http.Handler) func(Options) http.Handler {
	return func(o Options) http.Handler { return build(o.Seed, o.Credential) }
}
func sangforEntry(id string) registration {
	return registration{Definition: Definition{ID: id, Demo: vendorDemo(map[string]any{"block_group_uuid": "story-deny", "block_group_enforced": true, "interface_verified": true}, "password"), Auth: []string{"cookie-session"}, Pagination: []string{"_start/_length"},
		Capabilities: []string{"device.health", "blocklist.read", "network.block_ip", "network.unblock_ip", "allowlist.read", "network.address_group.read", "network.policy.read", "network.address_group.add_member", "network.address_group.remove_member", "network.session.block", "x-sangfor.block_time.read", "x-sangfor.policy_details.read"},
		Datasets:     []string{"config-blacklist", "config-address-group", "config-policy", "event-network-session"}}, build: vendor(sangfor.New)}
}

func nativeSangforEntry(version string) registration {
	capabilities := []string{}
	datasets := []string{}
	if version != "45" {
		capabilities = []string{"blocklist.read", "allowlist.read", "network.block_ip", "network.unblock_ip"}
		datasets = []string{"config-blacklist"}
	}
	if version == "95" {
		capabilities = append(capabilities, "network.address_group.read", "network.policy.read", "network.session.block")
		datasets = append(datasets, "config-address-group", "config-policy", "event-network-session")
	}
	return registration{Definition: Definition{ID: "firewall/sangfor-af-v8-0-" + version, Demo: managedFirewallDemo(), Auth: []string{"cookie-session"}, Pagination: []string{"_start/_length"}, Capabilities: capabilities, Datasets: datasets}, build: func(o Options) http.Handler { return sangfor.NewVersion(version, o.Seed, o.Credential) }}
}

func hillstoneEntry(version string) registration {
	capabilities := []string{}
	datasets := []string{}
	if version != "r4" {
		capabilities = []string{"blocklist.read", "network.address_group.read", "network.block_ip", "network.unblock_ip", "network.address_group.add_member", "network.address_group.remove_member"}
		datasets = []string{"config-address-group"}
	}
	return registration{Definition: Definition{ID: "firewall/hillstone-fw-v5-5-" + version, Demo: managedFirewallDemo(), Auth: []string{"cookie-session"}, Pagination: []string{"name-filtered query JSON"}, Capabilities: capabilities, Datasets: datasets}, build: func(o Options) http.Handler { return hillstone.New(version, o.Seed, o.Credential) }}
}

var vendorEntries = []registration{
	nativeSangforEntry("35r1"), nativeSangforEntry("45"), nativeSangforEntry("95"),
	{Definition: Definition{ID: "firewall/dptech-fw-v4-6-10", Demo: managedFirewallDemo(), Auth: []string{"basic"}, Pagination: []string{"name-filtered inventory"}, Capabilities: []string{"blocklist.read", "network.address_group.read", "network.policy.read", "network.block_ip", "network.unblock_ip", "network.address_group.add_member", "network.address_group.remove_member"}, Datasets: []string{"config-address-group", "config-policy", "config-packet-filter"}}, build: vendor(dptech.New)},
	hillstoneEntry("r4"), hillstoneEntry("r6"), hillstoneEntry("r10"),
	sangforEntry("firewall/sangfor-af-v8-0-85"), sangforEntry("firewall/sangfor-af-v8-0-48"),
	{Definition: Definition{ID: "edr/huorong-edr-v1-0", Demo: vendorDemo(map[string]any{"secret_id": "demo", "interface_verified": true}, "secret_key"), Auth: []string{"HRESS-HMAC-SHA1"}, Pagination: []string{"offset/limit (body)"}, Capabilities: []string{"host.isolate", "host.release", "endpoint.scan", "x-huorong.online_macs.read", "x-huorong.client_details.read"}, Datasets: []string{"asset-host", "asset-high-risk-host", "config-group", "metric-virus-events"}}, build: vendor(huorong.New)},
	{Definition: Definition{ID: "identity/sangfor-atrust", Demo: vendorDemo(map[string]any{"app_id": "fake-mock-api-id", "lang": "zh-CN", "interface_verified": true}, "app_secret"), Auth: []string{"HMAC-SHA256"}, Pagination: []string{"pageIndex/pageSize (body)"}, Capabilities: []string{"identity.session.kickout", "x-sangfor.user_details.read", "x-sangfor.group_details.read", "x-sangfor.role_details.read", "x-sangfor.resource_details.read", "x-sangfor.directory_details.read", "x-sangfor.device_details.read"}, Datasets: []string{"asset-account", "asset-online-account", "asset-host", "config-group", "config-role", "config-resource", "config-resource-group", "config-user-directory"}}, build: vendor(atrust.New)},
	{Definition: Definition{ID: "firewall/threatbook-onesig", Demo: vendorDemo(map[string]any{"api_key": "fake-mock-api-key", "interface_verified": true}, "password", "api_secret"), Auth: []string{"HMAC-SHA1 query", "cookie-session"}, Pagination: []string{"pageNo/pageSize (body)"}, Capabilities: []string{"blocklist.read", "network.block_ip", "network.unblock_ip", "x-threatbook.assets.read", "x-threatbook.asset_groups.read", "x-threatbook.global_blacklist.read", "x-threatbook.global_whitelist.read", "x-threatbook.http_blacklist.read"}, Datasets: []string{"config-inbound-blocklist"}}, build: vendor(onesig.New)},
}

func init() {
	for _, entry := range vendorEntries {
		Register(entry.Definition, entry.build)
	}
}
