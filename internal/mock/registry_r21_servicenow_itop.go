package mock

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/cmdb/itop"
	"github.com/JimWen/secfabric/internal/mock/vendors/cmdb/servicenow"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func cmdbCredentials(mode string) *DemoDeviceSpec {
	return &DemoDeviceSpec{
		Name: demoDeviceName,
		Credentials: func(_ *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
			return map[string]any{"base_url": address, "auth_mode": mode, "username": "demo"}, map[string]any{"password": credential}
		},
		Labels: map[string]string{"site": "cmdb-demo"},
		Probe:  true,
	}
}

func init() {
	Register(Definition{ID: "cmdb/servicenow-cmdb", Demo: cmdbCredentials("basic"), Auth: []string{"Basic", "OAuth 2.0 password/client_credentials session"}, Pagination: []string{"ORDERBYsys_id with sysparm_offset/sysparm_limit"}, Capabilities: []string{"device.health", "asset.lookup"}, Datasets: []string{"asset-server", "asset-service", "asset-application"}}, vendor(servicenow.New))
	Register(Definition{ID: "cmdb/itop-cmdb-v3", Demo: cmdbCredentials("password"), Auth: []string{"form auth_user/auth_pwd", "Auth-Token"}, Pagination: []string{"REST 1.3 bounded full response; organization/class partition"}, Capabilities: []string{"device.health", "asset.lookup"}, Datasets: []string{"asset-server", "asset-virtual-machine", "asset-application"}}, vendor(itop.New))
}
