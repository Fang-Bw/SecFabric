package mock

import (
	edr "github.com/JimWen/secfabric/internal/mock/vendors/edr/sangfor"
	af "github.com/JimWen/secfabric/internal/mock/vendors/firewall/sangfor/af-v8-0-106"
	xdr "github.com/JimWen/secfabric/internal/mock/vendors/ndr/sangfor/xdr-v2-2"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"net/http"
)

func init() {
	Register(Definition{ID: "edr/sangfor-edr-webcli", Auth: []string{"Cookie + login_token"}, Pagination: []string{"POST body pageNo/pageLimit"}, Datasets: []string{"advanced-warnings", "advanced-incidents"}, Demo: c3Demo("edr")}, func(o Options) http.Handler { return edr.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ndr/sangfor-xdr-v2-2", Auth: []string{"HMAC-SHA256 unsigned UTF-8"}, Pagination: []string{"POST body pageNum/pageSize for alerts; explicit raw pages otherwise"}, Datasets: []string{"alerts"}, Demo: c3Demo("xdr")}, func(o Options) http.Handler { return xdr.New(o.Seed, o.Credential) })
	Register(Definition{ID: "firewall/sangfor-af-v8-0-106", Auth: []string{"session cookie"}, Pagination: []string{"explicit _start/_length"}, Demo: c3Demo("af")}, func(o Options) http.Handler { return af.New(o.Seed, o.Credential) })
}
func c3Demo(product string) *DemoDeviceSpec {
	return &DemoDeviceSpec{
		Name:   demoDeviceName,
		Labels: map[string]string{"site": "c3-sangfor-demo"}, Probe: true,
		Credentials: func(_ *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
			config := map[string]any{"base_url": address, "tls_verify": true}
			secret := map[string]any{}
			switch product {
			case "edr":
				config["username"] = "fixture-user"
				secret["cookie"] = "session=" + credential
				secret["login_token"] = credential
			case "xdr":
				config["access_key"] = "fake-c3-access"
				secret["secret_key"] = credential
			case "af":
				secret["username"] = "fixture-user"
				secret["password"] = credential
			}
			return config, secret
		},
	}
}
