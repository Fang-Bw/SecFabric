package mock

import (
	"net/http"
	"slices"

	"github.com/JimWen/secfabric/internal/mock/vendors/firewall/sangfor"
	"github.com/JimWen/secfabric/internal/mock/vendors/firewall/secgate"
	nips "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/nsfocus/nips-v5-6-r11"
	ips "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/venus/ips-v6079"
	"github.com/JimWen/secfabric/internal/mock/vendors/waf/dbappsecurity"
	"github.com/JimWen/secfabric/internal/mock/vendors/waf/nsfocus"
	maf "github.com/JimWen/secfabric/internal/mock/vendors/waf/venus/maf"
)

// Populated variants have separate IDs so existing empty-state fixtures remain
// useful. Only the package-selected variant participates in the vendor fleet.
// This file follows historical registrations. Existing B2/B3 demo identities
// retain their opt-ins and receive populated builders; other CLI-only fixtures
// keep their original initial state.
func init() {
	for _, version := range []string{"35r1", "48", "85", "95"} {
		entry := sangforEntry("firewall/sangfor-af-v8-0-" + version)
		if version == "35r1" || version == "95" {
			entry = nativeSangforEntry(version)
		}
		entry.ID += "-inventory"
		Register(entry.Definition, func(o Options) http.Handler { return sangfor.NewInventory(version, o.Seed, o.Credential) })
	}
	Register(Definition{ID: "firewall/qianxin-secgate3600-v3-6-6-0-inventory", Auth: []string{"session cookie"}, Pagination: []string{"page_index/page_size"}, Capabilities: []string{"device.health", "blocklist.read", "network.policy.read", "network.block_ip", "network.unblock_ip"}, Datasets: []string{"config-blacklist", "config-policy"}}, vendor(secgate.NewInventory))
	Register(Definition{ID: "waf/nsfocus-waf-v6-0-7-inventory", Demo: vendorDemo(map[string]any{"interface_verified": true}, "password"), Auth: []string{"bearer-session", "SHA1 request signature"}, Pagination: []string{"single response inventory"}, Capabilities: []string{"device.health", "blocklist.read", "network.block_ip", "network.unblock_ip"}, Datasets: []string{"config-policy"}}, vendor(nsfocus.NewInventory))
	Register(m1MingyuDefinition("inventory", true), vendor(dbappsecurity.NewInventory))
	Register(m1MingyuDefinition("allowlist", false), vendor(dbappsecurity.NewAllowlistInventory))
	Register(Definition{ID: "ids-ips/nsfocus-nips-v5-6-r11-inventory", Auth: []string{"session", "SHA256 query signature"}, Pagination: []string{"query page"}, Capabilities: []string{"blocklist.read"}}, vendor(nips.NewInventory))
	Register(Definition{ID: "ids-ips/venus-ips-v6079-inventory", Auth: []string{"session"}, Pagination: []string{"explicit native page / bounded response"}, Capabilities: []string{"device.health", "device.status.read", "blocklist.read", "x-venus.domain.block"}}, vendor(ips.NewInventory))
	Register(Definition{ID: "waf/venus-maf-inventory", Auth: []string{"explicit SHA256 login and manually supplied authorization"}, Pagination: []string{"single page; explicit page/page_size"}, Capabilities: []string{"x-venus.sites.read"}}, vendor(maf.NewInventory))
	m1PopulateHistoricalDemo("firewall/qianxin-secgate3600-v3-6-6-0", vendor(secgate.NewInventory))
	m1PopulateHistoricalDemo("ids-ips/nsfocus-nips-v5-6-r11", vendor(nips.NewInventory))
	m1PopulateHistoricalDemo("ids-ips/venus-ips-v6079", vendor(ips.NewInventory))
	m1RetireHistoricalDemo()
}

func m1PopulateHistoricalDemo(id string, build func(Options) http.Handler) {
	for i := range entries {
		if entries[i].ID == id {
			entries[i].build = build
			return
		}
	}
	panic("missing historical M1 mock registration: " + id)
}

func m1RetireHistoricalDemo() {
	ids := []string{
		"firewall/sangfor-af-v8-0-35r1", "firewall/sangfor-af-v8-0-48", "firewall/sangfor-af-v8-0-85", "firewall/sangfor-af-v8-0-95",
		"waf/nsfocus-waf-v6-0-7", "waf/dbappsecurity-mingyu-waf",
	}
	for i := range entries {
		if slices.Contains(ids, entries[i].ID) {
			entries[i].Demo = nil
		}
	}
}

func m1MingyuDefinition(suffix string, demo bool) Definition {
	d := Definition{ID: "waf/dbappsecurity-mingyu-waf-" + suffix, Auth: []string{"RSA PKCS1 v1.5 login", "bearer-session"}, Pagination: []string{"page/per_page"}, Capabilities: []string{"device.health", "waf.site.read", "blocklist.read", "allowlist.read", "network.block_ip", "network.unblock_ip"}, Datasets: []string{"config-site"}}
	if demo {
		d.Demo = vendorDemo(map[string]any{"interface_verified": true}, "password")
	}
	return d
}
