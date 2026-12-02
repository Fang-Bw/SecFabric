package mock

import (
	"net/http"

	"github.com/JimWen/secfabric/internal/mock/vendors/cmdb/netbox"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func init() {
	Register(Definition{
		ID: "cmdb/netbox-v4", Auth: []string{"v1 Token or v2 Bearer nbt_ token"}, Pagination: []string{"GET limit/offset, ordering=id"},
		Capabilities: []string{"asset.lookup", "device.health"}, Datasets: []string{"devices", "vms", "ips"},
		Demo: &DemoDeviceSpec{Name: demoDeviceName, Credentials: func(_ *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
			return map[string]any{"base_url": address, "tls_verify": true}, map[string]any{"token": credential}
		}},
	}, func(o Options) http.Handler { return netbox.New(o.Seed, o.Credential) })
}
