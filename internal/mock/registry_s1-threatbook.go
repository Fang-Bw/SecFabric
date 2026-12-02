package mock

import (
	"net/http"

	"github.com/JimWen/secfabric/internal/mock/vendors/ndr/threatbook/tdp"
)

func init() {
	legacy := vendorDemo(nil, "api_key", "signing_secret")
	legacy.Labels = map[string]string{"site": "s1-threatbook-demo"}
	Register(Definition{
		ID: "ndr/threatbook-tdp", Demo: legacy,
		Auth:         []string{"HMAC-SHA256 query", "tdp-authentication header"},
		Pagination:   []string{"nested body cur_page/page_size"},
		Capabilities: []string{"x-threatbook.domain.block", "x-threatbook.tdp_host.host.compromised"},
		Datasets:     []string{"intel-compromised-host"},
	}, func(o Options) http.Handler { return tdp.New(o.Seed, o.Credential) })
}
