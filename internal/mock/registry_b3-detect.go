// B3 detect registrations are isolated from shared catalog lists.
package mock

import (
	"net/http"

	b3vendor0 "github.com/JimWen/secfabric/internal/mock/vendors/apt-sandbox/das/apt"
	b3vendor7 "github.com/JimWen/secfabric/internal/mock/vendors/apt-sandbox/venus/tar"
	b3vendor19 "github.com/JimWen/secfabric/internal/mock/vendors/cloud/tencent/csip"
	b3vendor10 "github.com/JimWen/secfabric/internal/mock/vendors/edr/qihoo/epp-v10-0-0-08331"
	b3vendor11 "github.com/JimWen/secfabric/internal/mock/vendors/edr/topsec/edr"
	b3vendor13 "github.com/JimWen/secfabric/internal/mock/vendors/hids/qianxin/cloudlock-v8-0-8"
	b3vendor4 "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/dptech/umc-ads-v5-3-29"
	b3vendor3 "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/nsfocus/ads-v4-5-r90-f06"
	b3vendor1 "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/nsfocus/ids-v5-6-r10-f02"
	b3vendor2 "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/nsfocus/nips-v5-6-r11"
	b3vendor6 "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/venus/ads-v3-6"
	b3vendor5 "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/venus/ips-v6079"
	b3vendor15 "github.com/JimWen/secfabric/internal/mock/vendors/ndr/chaitin/answer-platform-v25-05-001"
	b3vendor14 "github.com/JimWen/secfabric/internal/mock/vendors/ndr/chaitin/t-answer-ndr"
	b3vendor8 "github.com/JimWen/secfabric/internal/mock/vendors/ndr/qianxin/skyeye-v3-0-14-0"
	b3vendor9 "github.com/JimWen/secfabric/internal/mock/vendors/ndr/qianxin/tianyan-platform"
	b3vendor16 "github.com/JimWen/secfabric/internal/mock/vendors/ndr/sangfor/sip"
	b3vendor17 "github.com/JimWen/secfabric/internal/mock/vendors/ndr/sangfor/xdr"
	b3vendor18 "github.com/JimWen/secfabric/internal/mock/vendors/ndr/sangfor/xdr-v2-0-45"
	b3vendor12 "github.com/JimWen/secfabric/internal/mock/vendors/siem/tophant/xsiem"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func init() {
	Register(Definition{ID: "apt-sandbox/das-apt", Demo: b3DetectDemo(true, nil, "api_key"), Auth: []string{"apikey"}, Pagination: []string{"body offset"}, Capabilities: []string{}, Datasets: []string{"asset-host"}}, func(o Options) http.Handler { return b3vendor0.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ids-ips/nsfocus-ids-v5-6-r10-f02", Demo: b3DetectDemo(true, nil, "api_key"), Auth: []string{"apikey"}, Pagination: []string{"explicit native page / bounded response"}, Capabilities: []string{}, Datasets: []string{}}, func(o Options) http.Handler { return b3vendor1.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ids-ips/nsfocus-nips-v5-6-r11", Demo: b3DetectDemo(true, nil, "password"), Auth: []string{"session", "SHA256 query signature"}, Pagination: []string{"query page"}, Capabilities: []string{"blocklist.read"}, Datasets: []string{}}, func(o Options) http.Handler { return b3vendor2.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ids-ips/nsfocus-ads-v4-5-r90-f06", Demo: b3DetectDemo(false, map[string]any{"interface_verified": true}, "api_key"), Auth: []string{"apikey"}, Pagination: []string{"explicit native page / bounded response"}, Capabilities: []string{"network.block_ip"}, Datasets: []string{}}, func(o Options) http.Handler { return b3vendor3.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ids-ips/dptech-umc-ads-v5-3-29", Demo: b3DetectDemo(true, nil, "password"), Auth: []string{"session"}, Pagination: []string{"body page"}, Capabilities: []string{"blocklist.read"}, Datasets: []string{}}, func(o Options) http.Handler { return b3vendor4.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ids-ips/venus-ips-v6079", Demo: b3DetectDemo(true, map[string]any{"interface_verified": true}, "password"), Auth: []string{"session"}, Pagination: []string{"explicit native page / bounded response"}, Capabilities: []string{"device.health", "device.status.read", "blocklist.read", "x-venus.domain.block"}, Datasets: []string{}}, func(o Options) http.Handler { return b3vendor5.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ids-ips/venus-ads-v3-6", Demo: b3DetectDemo(false, map[string]any{"interface_verified": true}, "password"), Auth: []string{"session"}, Pagination: []string{"explicit native page / bounded response"}, Capabilities: []string{"network.block_ip"}, Datasets: []string{}}, func(o Options) http.Handler { return b3vendor6.New(o.Seed, o.Credential) })
	Register(Definition{ID: "apt-sandbox/venus-tar", Demo: b3DetectDemo(true, map[string]any{"check_code": "fake-code"}, "password"), Auth: []string{"session"}, Pagination: []string{"explicit native page / bounded response"}, Capabilities: []string{"device.health", "x-venus.alarms.total.read"}, Datasets: []string{"assets"}}, func(o Options) http.Handler { return b3vendor7.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ndr/qianxin-skyeye-v3-0-14-0", Demo: b3DetectDemo(true, map[string]any{"staff_name": "fake-b3-operator"}, "csrf_token"), Auth: []string{"apikey"}, Pagination: []string{"query offset"}, Capabilities: []string{"device.health"}, Datasets: []string{"alert-detections"}}, func(o Options) http.Handler { return b3vendor8.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ndr/qianxin-tianyan-platform", Demo: b3TianyanDemo(), Auth: []string{"apikey"}, Pagination: []string{"query offset"}, Capabilities: []string{"device.health", "x-qianxin.alarm.mark_handled"}, Datasets: []string{"asset-inventory", "vulnerability-findings"}}, func(o Options) http.Handler { return b3vendor9.New(o.Seed, o.Credential) })
	Register(Definition{ID: "edr/qihoo-epp-v10-0-0-08331", Demo: b3DetectDemo(true, map[string]any{"timestamp_offset": "+08:00"}, "api_key"), Auth: []string{"apikey"}, Pagination: []string{"query page"}, Capabilities: []string{}, Datasets: []string{"asset-host", "alert-endpoint"}}, func(o Options) http.Handler { return b3vendor10.New(o.Seed, o.Credential) })
	Register(Definition{ID: "edr/topsec-edr", Demo: b3DetectDemo(true, map[string]any{"sign_salt": b3vendor11.DemoSignSalt, "aes_key": b3vendor11.DemoAESKey, "aes_iv": b3vendor11.DemoAESIV}, "password"), Auth: []string{"AES-256-CBC session login", "query MD5 signature; plaintext responses only"}, Pagination: []string{"encrypted body page"}, Capabilities: []string{}, Datasets: []string{"asset-host"}}, func(o Options) http.Handler { return b3vendor11.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/tophant-xsiem", Demo: b3DetectDemo(true, nil, "api_key"), Auth: []string{"session"}, Pagination: []string{"body page"}, Capabilities: []string{}, Datasets: []string{"config-devices", "config-collectors"}}, func(o Options) http.Handler { return b3vendor12.New(o.Seed, o.Credential) })
	Register(Definition{ID: "hids/qianxin-cloudlock-v8-0-8", Demo: b3DetectDemo(true, nil, "api_key"), Auth: []string{"apikey"}, Pagination: []string{"body page"}, Capabilities: []string{}, Datasets: []string{"asset-host"}}, func(o Options) http.Handler { return b3vendor13.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ndr/chaitin-t-answer-ndr", Demo: b3DetectDemo(true, nil, "api_token", "password"), Auth: []string{"session"}, Pagination: []string{"body offset"}, Capabilities: []string{"device.health"}, Datasets: []string{"asset-inventory", "alert-detections"}}, func(o Options) http.Handler { return b3vendor14.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ndr/chaitin-answer-platform-v25-05-001", Demo: b3DetectDemo(true, map[string]any{"agent_id": "probe-17"}, "password"), Auth: []string{"session"}, Pagination: []string{"body offset", "body page"}, Capabilities: []string{"device.health", "blocklist.read", "network.block_ip"}, Datasets: []string{"asset-inventory"}}, func(o Options) http.Handler { return b3vendor15.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ndr/sangfor-sip", Demo: b3DetectDemo(true, map[string]any{"platform_name": "fake-b3-platform"}, "password"), Auth: []string{"session"}, Pagination: []string{"explicit native page / bounded response"}, Capabilities: []string{"x-sangfor.sip.get_security_events.read", "x-sangfor.sip.get_ipgroups.read"}, Datasets: []string{"sip-get-risk-business", "sip-get-risk-terminals", "sip-get-servers", "sip-get-terminals", "sip-get-weak-passwords", "sip-get-vulnerabilities", "sip-get-plaintext-transmissions"}}, func(o Options) http.Handler { return b3vendor16.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ndr/sangfor-xdr", Demo: b3DetectDemo(true, map[string]any{"access_key": "fake-b3-access"}, "secret_key"), Auth: []string{"sign"}, Pagination: []string{"query page"}, Capabilities: []string{"x-sangfor.threatexpert.get_product_info.read", "x-sangfor.response.get_task_status.read", "x-sangfor.response.get_task_result.read", "network.block_ip", "host.isolate"}, Datasets: []string{"asset-list-assets", "asset-list-assets-v1", "asset-list-assets-saas", "asset-get-active-assets", "incident-list-incidents", "incident-list-alerts", "vulnerability-list-vulnerabilities"}}, func(o Options) http.Handler { return b3vendor17.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ndr/sangfor-xdr-v2-0-45", Demo: b3DetectDemo(true, map[string]any{"access_key": "fake-b3-access"}, "secret_key"), Auth: []string{"sign"}, Pagination: []string{"explicit native page / bounded response"}, Capabilities: []string{"x-sangfor.v2.search_incidents.read", "x-sangfor.v2.search_alerts.read", "x-sangfor.v2.search_assets.read", "x-sangfor.v2.search_risk_hosts.read", "x-sangfor.v2.search_vulnerabilities.read", "x-sangfor.v2.get_alert_context.read", "x-sangfor.v2.get_incident_context.read"}, Datasets: []string{}}, func(o Options) http.Handler { return b3vendor18.New(o.Seed, o.Credential) })
	Register(Definition{ID: "cloud/tencent-csip", Demo: b3DetectDemo(true, map[string]any{"secret_id": "fake-mock-ak"}, "secret_key"), Auth: []string{"sign"}, Pagination: []string{"body offset"}, Capabilities: []string{"device.health", "x-tencent.risk.statistics.read"}, Datasets: []string{"cvm-assets"}}, func(o Options) http.Handler { return b3vendor19.New(o.Seed, o.Credential) })
}

// All extra values describe our local fixtures, not defaults for real devices.
// The separate site keeps this fleet outside the existing containment stories.
func b3DetectDemo(probe bool, values map[string]any, secretFields ...string) *DemoDeviceSpec {
	spec := vendorDemo(values, secretFields...)
	spec.Labels = map[string]string{"site": "b3-detect-demo"}
	spec.Probe = probe
	return spec
}

func b3TianyanDemo() *DemoDeviceSpec {
	spec := b3DetectDemo(true, nil, "csrf_token")
	credentials := spec.Credentials
	spec.Credentials = func(pkg *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
		config, secrets := credentials(pkg, address, credential)
		secrets["cookie"] = "session=" + credential
		return config, secrets
	}
	return spec
}
