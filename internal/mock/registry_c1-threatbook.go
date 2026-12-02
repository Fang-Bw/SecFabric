package mock

import (
	vendor2 "github.com/JimWen/secfabric/internal/mock/vendors/apt-sandbox/threatbook/onesandbox-v3"
	vendor1 "github.com/JimWen/secfabric/internal/mock/vendors/edr/threatbook/onesec-v2-8-2"
	vendor0 "github.com/JimWen/secfabric/internal/mock/vendors/ndr/threatbook/tdp-v3-3-10"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"net/http"
)

func init() {
	Register(Definition{ID: "ndr/threatbook-tdp-v3-3-10", Auth: []string{"HMAC-SHA256 query"}, Pagination: []string{"single raw response; no inferred list envelope"}, Demo: c1ThreatBookDemo(true)}, func(o Options) http.Handler { return vendor0.New(o.Seed, o.Credential) })
	Register(Definition{ID: "edr/threatbook-onesec-v2-8-2", Auth: []string{"HMAC-SHA1 query"}, Pagination: []string{"single raw response; no inferred list envelope"}, Demo: c1ThreatBookDemo(true)}, func(o Options) http.Handler { return vendor1.New(o.Seed, o.Credential) })
	Register(Definition{ID: "apt-sandbox/threatbook-onesandbox-v3", Auth: []string{"API key query"}, Pagination: []string{"single raw response; no inferred list envelope"}, Demo: c1ThreatBookDemo(false)}, func(o Options) http.Handler { return vendor2.New(o.Seed, o.Credential) })
}

func c1ThreatBookDemo(signed bool) *DemoDeviceSpec {
	return &DemoDeviceSpec{
		Name: demoDeviceName,
		Credentials: func(_ *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
			secrets := map[string]any{"api_key": credential}
			if signed {
				secrets["signing_secret"] = credential
			}
			return map[string]any{"base_url": address, "tls_verify": true}, secrets
		},
		Labels: map[string]string{"site": "c1-threatbook-demo"}, Probe: true,
	}
}
