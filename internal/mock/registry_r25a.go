package mock

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/cmdb/veops"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"net/http"
)

func init() {
	Register(Definition{ID: "cmdb/veops-cmdb-v2", Auth: []string{"query _key and SHA-1 _secret (sorted scalar parameter values)"}, Pagination: []string{"GET page/count, numfound total, sort=_id"}, Capabilities: []string{"device.health", "asset.lookup"}, Datasets: []string{"servers", "vms", "businesses"}, Demo: &DemoDeviceSpec{
		Name: demoDeviceName, Credentials: func(_ *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
			return map[string]any{"base_url": address}, map[string]any{"api_key": "fake-veops-key", "api_secret": credential}
		},
	}}, func(o Options) http.Handler { return veops.New(o.Seed, o.Credential) })
}
