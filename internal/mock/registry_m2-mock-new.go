package mock

import (
	"net/http"

	firewall360 "github.com/JimWen/secfabric/internal/mock/vendors/firewall/qihoo360/firewall-v5-5"
	muyun "github.com/JimWen/secfabric/internal/mock/vendors/hids/chaitin/muyun-v3"
	dongjian "github.com/JimWen/secfabric/internal/mock/vendors/vuln/chaitin/dongjian-v2-8"
	waf360 "github.com/JimWen/secfabric/internal/mock/vendors/waf/qihoo360/waf-v5-5"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func init() {
	Register(Definition{ID: "hids/chaitin-muyun-v3", Auth: []string{"API-Token cookie"}, Pagination: []string{}, Capabilities: []string{}, Datasets: []string{}, Demo: m2NewDemo("api_token")}, func(o Options) http.Handler { return muyun.New(o.Seed, o.Credential) })
	Register(Definition{ID: "vuln/chaitin-dongjian-v2-8", Auth: []string{"token header"}, Pagination: []string{"query offset/limit"}, Capabilities: []string{}, Datasets: []string{}, Demo: m2NewDemo("token")}, func(o Options) http.Handler { return dongjian.New(o.Seed, o.Credential) })
	Register(Definition{ID: "firewall/qihoo360-firewall-v5-5", Auth: []string{"session Authorization"}, Pagination: []string{}, Capabilities: []string{}, Datasets: []string{}, Demo: m2NewDemo("password")}, func(o Options) http.Handler { return firewall360.New(o.Seed, o.Credential) })
	Register(Definition{ID: "waf/qihoo360-waf-v5-5", Auth: []string{"session cookies; base64 login"}, Pagination: []string{}, Capabilities: []string{}, Datasets: []string{}, Demo: m2NewDemo("password")}, func(o Options) http.Handler { return waf360.New(o.Seed, o.Credential) })
}

func m2NewDemo(secretField string) *DemoDeviceSpec {
	return &DemoDeviceSpec{
		Name: demoDeviceName,
		Credentials: func(_ *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
			config := map[string]any{"base_url": address, "tls_verify": false, "org_id": ""}
			secrets := map[string]any{secretField: credential}
			if secretField == "password" {
				secrets["username"] = "fake-m2-user"
			}
			return config, secrets
		},
		Labels: map[string]string{"site": "m2-mock-demo"},
		Probe:  true,
	}
}
