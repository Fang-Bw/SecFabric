package mock

import (
	"net/http"

	edr "github.com/JimWen/secfabric/internal/mock/vendors/edr/sangfor"
	xdr "github.com/JimWen/secfabric/internal/mock/vendors/ndr/sangfor/xdr"
)

// Historical mock IDs remain usable by installed packages. The catalog opts
// new package identities into the same independently authored wire fixtures.
func init() {
	// Keep the historical CLI fixtures callable, but only current catalog IDs
	// may opt into demo --vendors.
	for i := range entries {
		if entries[i].ID == "edr/sangfor-edr-webcli" || entries[i].ID == "ndr/sangfor-xdr" {
			entries[i].Demo = nil
		}
	}
	Register(Definition{
		ID: "edr/sangfor-edr", Auth: []string{"Cookie + login_token"},
		Pagination: []string{"POST body pageNo/pageLimit"},
		Datasets:   []string{"advanced-warnings", "advanced-incidents"}, Demo: c3Demo("edr"),
	}, func(o Options) http.Handler { return edr.New(o.Seed, o.Credential) })
	Register(Definition{
		ID: "ndr/sangfor-xdr-apps-api", Auth: []string{"sign"}, Pagination: []string{"query page"},
		Capabilities: []string{"x-sangfor.threatexpert.get_product_info.read", "x-sangfor.response.get_task_status.read", "x-sangfor.response.get_task_result.read", "network.block_ip", "host.isolate"},
		Datasets:     []string{"asset-list-assets", "asset-list-assets-v1", "asset-list-assets-saas", "asset-get-active-assets", "incident-list-incidents", "incident-list-alerts", "vulnerability-list-vulnerabilities"},
		Demo:         b3DetectDemo(true, map[string]any{"access_key": "fake-s1-access"}, "secret_key"),
	}, func(o Options) http.Handler { return xdr.New(o.Seed, o.Credential) })
}
