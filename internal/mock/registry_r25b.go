package mock

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/cmdb/ralph"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"net/http"
)

func init() {
	Register(Definition{
		ID: "cmdb/ralph-v3", Auth: []string{"Authorization: Token"}, Pagination: []string{"GET limit/offset, ordering=id"},
		Capabilities: []string{"device.health", "asset.lookup"}, Datasets: []string{"dc", "vm", "cloud", "services", "ips"},
		Demo: &DemoDeviceSpec{Name: demoDeviceName, Credentials: func(_ *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
			return map[string]any{"base_url": address, "tls_verify": true}, map[string]any{"token": credential}
		}},
	}, func(o Options) http.Handler { return ralph.New(o.Seed, o.Credential) })
}
