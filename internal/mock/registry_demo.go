package mock

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
	"github.com/JimWen/secfabric/internal/mock/vendors/demo/firewall"
	"net/http"
)

func init() {
	for _, entry := range demoEntries {
		Register(entry.Definition, entry.build)
	}
}
func demoSource(name string) func(Options) http.Handler {
	return func(options Options) http.Handler {
		return datasources.New(datasources.Options{Name: name, Seed: options.Seed, Credential: options.Credential})
	}
}
func demoFirewall(options Options) http.Handler {
	return firewall.New(firewall.Options{Username: "demo", Password: options.Credential, Seed: options.Seed})
}

var demoEntries = []registration{
	{Definition: Definition{ID: "demo/demo-firewall", Auth: []string{"cookie-session"}, Pagination: []string{"offset/limit"}, Capabilities: []string{"device.health", "blocklist.read", "network.block_ip", "network.unblock_ip", "device.status.read", "allowlist.read", "network.address_group.read", "network.policy.read"}, Datasets: []string{"config-route", "config-object", "config-log-forward", "metric-top-source", "metric-traffic", "event-audit"}}, build: demoFirewall},
	{Definition: Definition{ID: "demo/demo-hids", Auth: []string{"apikey-header"}, Pagination: []string{"page/size"}, Capabilities: []string{}, Datasets: []string{"asset-host", "asset-process", "asset-port", "asset-account", "asset-software", "event-process_start", "event-login", "event-file", "alert", "baseline", "risk-weak_password"}}, build: demoSource("hids")},
	{Definition: Definition{ID: "demo/demo-edr", Auth: []string{"login-token"}, Pagination: []string{"cursor"}, Capabilities: []string{}, Datasets: []string{"event-process_start", "event-network_connection", "alert"}}, build: demoSource("edr")},
	{Definition: Definition{ID: "demo/demo-scanner", Auth: []string{"basic"}, Pagination: []string{"offset/limit"}, Capabilities: []string{}, Datasets: []string{"vulnerability", "risk-exposure", "risk-misconfiguration"}}, build: demoSource("scanner")},
	{Definition: Definition{ID: "demo/demo-ndr", Auth: []string{"hmac"}, Pagination: []string{"search_after"}, Capabilities: []string{}, Datasets: []string{"event-network_connection", "event-dns", "alert"}}, build: demoSource("ndr")},
	{Definition: Definition{ID: "demo/demo-intel", Auth: []string{"apikey-query"}, Pagination: []string{"cursor"}, Capabilities: []string{}, Datasets: []string{"intel-ip", "intel-domain", "intel-hash", "intel-url"}}, build: demoSource("intel")},
}
