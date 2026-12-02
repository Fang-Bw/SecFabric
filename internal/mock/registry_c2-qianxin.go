package mock

import (
	skyeye "github.com/JimWen/secfabric/internal/mock/vendors/ndr/qianxin/skyeye-v4-0-14-0-sp2"
	ngsoc "github.com/JimWen/secfabric/internal/mock/vendors/siem/qianxin/ngsoc-v4-15-1"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"net/http"
)

func init() {
	Register(Definition{ID: "ndr/qianxin-skyeye-v4-0-14-0-sp2", Auth: []string{"preissued CSRF and session cookie"}, Pagination: []string{"one-based offset page, 20 rows"}, Capabilities: []string{"device.health"}, Datasets: []string{"alert-detections"}, Demo: c2QianxinDemo(true)}, func(o Options) http.Handler { return skyeye.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/qianxin-ngsoc-v4-15-1", Auth: []string{"NGSOC-Access-Token"}, Pagination: []string{"explicit page/size"}, Capabilities: []string{"device.health"}, Datasets: []string{}, Demo: c2QianxinDemo(false)}, func(o Options) http.Handler { return ngsoc.New(o.Seed, o.Credential) })
}
func c2QianxinDemo(sky bool) *DemoDeviceSpec {
	return &DemoDeviceSpec{
		Name: demoDeviceName,
		Credentials: func(_ *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
			config := map[string]any{"base_url": address, "tls_verify": true}
			if sky {
				return config, map[string]any{"csrf_token": credential, "cookie": "session=" + credential}
			}
			return config, map[string]any{"access_token": credential}
		},
		Labels: map[string]string{"site": "c2-qianxin-demo"}, Probe: true,
	}
}
