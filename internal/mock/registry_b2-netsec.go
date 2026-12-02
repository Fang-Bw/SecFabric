package mock

import (
	aliyuncfw "github.com/JimWen/secfabric/internal/mock/vendors/firewall/aliyun/cloud-firewall"
	aliyunswas "github.com/JimWen/secfabric/internal/mock/vendors/firewall/aliyun/simple-application-server-firewall"
	fortinetfw "github.com/JimWen/secfabric/internal/mock/vendors/firewall/fortinet/fw"
	huawei "github.com/JimWen/secfabric/internal/mock/vendors/firewall/huawei/usg6000e"
	ruijie "github.com/JimWen/secfabric/internal/mock/vendors/firewall/ruijie/behavior-firewall-v2-3-2-t0"
	tc "github.com/JimWen/secfabric/internal/mock/vendors/firewall/tencent/cfw"
	tl "github.com/JimWen/secfabric/internal/mock/vendors/firewall/tencent/lighthouse-firewall"
	topsec2u "github.com/JimWen/secfabric/internal/mock/vendors/firewall/topsec/fw-2u"
	topsec5u "github.com/JimWen/secfabric/internal/mock/vendors/firewall/topsec/fw-5u"
	topsec376 "github.com/JimWen/secfabric/internal/mock/vendors/firewall/topsec/fw-v3-7-6"
	aliyunwaf "github.com/JimWen/secfabric/internal/mock/vendors/waf/aliyun/waf3"
	baidu "github.com/JimWen/secfabric/internal/mock/vendors/waf/baiduwaf/waf-web-template"
	cloudflare "github.com/JimWen/secfabric/internal/mock/vendors/waf/cloudflare/waf"
	imperva "github.com/JimWen/secfabric/internal/mock/vendors/waf/imperva/waf-gateway-v13-6-90"
	leadsec "github.com/JimWen/secfabric/internal/mock/vendors/waf/leadsec/waf"
	qiming "github.com/JimWen/secfabric/internal/mock/vendors/waf/qiming-tianqing/waf"
	riversec "github.com/JimWen/secfabric/internal/mock/vendors/waf/riversec/waf-v26-03"
	topsec2294 "github.com/JimWen/secfabric/internal/mock/vendors/waf/topsec/waf-v3-2294-20238"
	topsec262406 "github.com/JimWen/secfabric/internal/mock/vendors/waf/topsec/waf-v3-262406-30229"
	venus "github.com/JimWen/secfabric/internal/mock/vendors/waf/venus/maf"

	h3c "github.com/JimWen/secfabric/internal/mock/vendors/firewall/h3c/secpath"
	volcfw "github.com/JimWen/secfabric/internal/mock/vendors/firewall/volcengine/cloud-firewall"
	fortinetwaf "github.com/JimWen/secfabric/internal/mock/vendors/waf/fortinet/waf"
	volcwaf "github.com/JimWen/secfabric/internal/mock/vendors/waf/volcengine/waf"
)

func init() {
	Register(Definition{ID: "waf/venus-maf", Auth: []string{"explicit SHA256 login and manually supplied authorization"}, Pagination: []string{"single page; explicit page/page_size"}, Capabilities: []string{"x-venus.sites.read"}}, vendor(venus.New))
	Register(Definition{ID: "waf/riversec-waf-v26-03", Demo: b2RiversecDemo(), Auth: []string{"query HMAC-SHA256"}, Capabilities: []string{"x-riversec.sites.read"}}, vendor(riversec.New))
	Register(Definition{ID: "firewall/topsec-fw-2u", Auth: []string{"explicit single-use session credentials"}}, vendor(topsec2u.New))
	Register(Definition{ID: "firewall/topsec-fw-5u", Auth: []string{"explicit single-use session credentials"}}, vendor(topsec5u.New))
	Register(Definition{ID: "firewall/topsec-fw-v3-7-6", Auth: []string{"explicit single-use session credentials"}}, vendor(topsec376.New))
	Register(Definition{ID: "waf/topsec-waf-v3-2294-20238", Demo: b2Demo(), Auth: []string{"prelogin AES session"}}, vendor(topsec2294.New))
	Register(Definition{ID: "waf/topsec-waf-v3-262406-30229", Auth: []string{"explicit single-use session credentials"}}, vendor(topsec262406.New))
	Register(Definition{ID: "waf/aliyun-waf3", Demo: b2AliyunDemo(), Auth: []string{"POP HMAC-SHA1"}, Pagination: []string{"single page; explicit PageNumber/PageSize"}, Capabilities: []string{"x-aliyun.waf.resources.read"}}, vendor(aliyunwaf.New))
	Register(Definition{ID: "firewall/aliyun-cloud-firewall", Demo: b2AliyunDemo(), Auth: []string{"ACS3-HMAC-SHA256"}, Pagination: []string{"single page; explicit CurrentPage/PageSize"}, Capabilities: []string{"x-aliyun.cloudfw.assets.read"}}, vendor(aliyuncfw.New))
	Register(Definition{ID: "firewall/aliyun-simple-application-server-firewall", Demo: b2AliyunDemo(), Auth: []string{"ACS3-HMAC-SHA256"}, Pagination: []string{"single page; explicit PageNumber/PageSize"}, Capabilities: []string{"x-aliyun.swas.rules.read"}}, vendor(aliyunswas.New))
	Register(Definition{ID: "firewall/huawei-usg6000e", Auth: []string{"HTTP Basic"}, Pagination: []string{"none; bounded XML replacement"}}, vendor(huawei.New))
	Register(Definition{ID: "firewall/ruijie-behavior-firewall-v2-3-2-t0", Demo: b2Demo(), Auth: []string{"HMAC-MD5 actual JSON bytes"}, Pagination: []string{"explicit native payload"}, Capabilities: []string{"device.health"}}, vendor(ruijie.New))
	Register(Definition{ID: "waf/imperva-waf-gateway-v13-6-90", Demo: b2Demo(), Auth: []string{"basic login + session cookie"}, Pagination: []string{"single response"}, Capabilities: []string{"device.health", "network.address_group.read"}, Datasets: []string{"config-ip-group"}}, vendor(imperva.New))
	Register(Definition{ID: "waf/leadsec-waf", Demo: b2Demo(), Auth: []string{"SHA256 session"}, Pagination: []string{"single response"}, Capabilities: []string{"device.health"}, Datasets: []string{"config-blacklist", "config-whitelist"}}, vendor(leadsec.New))
	Register(Definition{ID: "waf/qiming-tianqing-waf", Demo: b2Demo(), Auth: []string{"SHA256 session"}, Pagination: []string{"none"}, Capabilities: []string{"device.health"}}, vendor(qiming.New))
	Register(Definition{ID: "waf/baiduwaf-waf-web-template", Demo: b2Demo(), Auth: []string{"BCE HMAC-SHA256"}, Pagination: []string{"explicit pageNo/pageSize"}, Capabilities: []string{"x-baiduwaf.templates.read"}, Datasets: []string{"config-template", "config-white", "config-region"}}, vendor(baidu.New))
	Register(Definition{ID: "firewall/fortinet-fw", Auth: []string{"bearer"}, Pagination: []string{"single named object"}, Capabilities: []string{"network.address_group.read"}, Datasets: []string{"config-address-group"}}, vendor(fortinetfw.New))
	Register(Definition{ID: "waf/cloudflare-waf", Demo: b2Demo(), Auth: []string{"bearer"}, Pagination: []string{"page/per_page"}, Capabilities: []string{"device.health", "blocklist.read", "allowlist.read", "network.block_ip", "network.unblock_ip"}}, vendor(cloudflare.New))
	Register(Definition{ID: "firewall/tencent-cfw", Demo: b2Demo(), Auth: []string{"TC3-HMAC-SHA256"}, Pagination: []string{"explicit offset/limit"}, Capabilities: []string{"x-tencent.cfw.rules.read"}}, vendor(tc.New))
	Register(Definition{ID: "firewall/tencent-lighthouse-firewall", Demo: b2Demo(), Auth: []string{"TC3-HMAC-SHA256 with action"}, Pagination: []string{"explicit offset/limit"}, Capabilities: []string{"x-tencent.lighthouse.rules.read"}}, vendor(tl.New))

	Register(Definition{ID: "waf/volcengine-waf", Demo: b2Demo(), Auth: []string{"HMAC-SHA256"}, Pagination: []string{"explicit payload"}, Capabilities: []string{"x-volcengine.waf.read"}}, vendor(volcwaf.New))
	Register(Definition{ID: "firewall/volcengine-cloud-firewall", Demo: b2Demo(), Auth: []string{"HMAC-SHA256"}, Pagination: []string{"explicit payload"}, Capabilities: []string{"x-volcengine.cloud_firewall.read"}}, vendor(volcfw.New))
	Register(Definition{ID: "firewall/h3c-secpath", Demo: b2Demo(), Auth: []string{"basic"}, Pagination: []string{"single native RESTCONF tree"}, Capabilities: []string{"device.health"}, Datasets: []string{"config-zones", "config-zonepairs", "config-policy", "config-objects", "config-services", "config-interfaces", "config-acl", "config-nat"}}, vendor(h3c.New))
	Register(Definition{ID: "waf/fortinet-waf", Demo: b2Demo(), Auth: []string{"base64 Authorization without Basic prefix"}, Pagination: []string{"single response"}, Capabilities: []string{"device.health", "blocklist.read", "network.block_ip", "network.unblock_ip"}}, vendor(fortinetwaf.New))
}

// b2Demo keeps this batch outside the existing response walkthrough. Identifiers
// are synthetic and secrets come from the fresh credential supplied by the host.
func b2Demo() *DemoDeviceSpec {
	spec := vendorDemo(map[string]any{
		"app_id": "fake-b2-app-id", "scope": "zones", "scope_id": "fake-b2-zone", "zone_id": "fake-b2-zone",
		"access_key_id": "fake-b2-access-id", "access_key": "fake-b2-access-id", "secret_id": "fake-b2-access-id",
		"region": "cn-beijing", "instance_id": "fake-b2-instance", "group_name": "secfabric-managed",
		"policy_name": "secfabric-policy", "book_name": "secfabric-blocks", "vdom": "",
		"interface_verified": false, "managed_book": false, "book_enforced": false,
	}, "password", "api_token", "token", "secret_key", "secret_access_key", "signing_secret")
	spec.Labels = map[string]string{"site": "b2-netsec-demo"}
	return spec
}

// b2AliyunDemo supplies fresh signing credentials and a real native list probe.
func b2AliyunDemo() *DemoDeviceSpec {
	spec := vendorDemo(map[string]any{"access_key_id": "fake-b2-access-id", "region_id": "cn-hangzhou", "instance_id": "fake-b2-instance"}, "access_key_secret")
	spec.Labels = map[string]string{"site": "b2-netsec-demo"}
	return spec
}

// b2RiversecDemo uses fresh signing secrets and an empty-state native read.
func b2RiversecDemo() *DemoDeviceSpec {
	spec := vendorDemo(map[string]any{"token_id": "fake-river-id"}, "token_value")
	spec.Labels = map[string]string{"site": "b2-netsec-demo"}
	return spec
}
