// B1 vendor registrations; shared registry files are intentionally untouched.
package mock

import (
	"net/http"

	threatbookSandbox "github.com/JimWen/secfabric/internal/mock/vendors/apt-sandbox/threatbook/claudsandbox-v3"
	chaitinDSensor "github.com/JimWen/secfabric/internal/mock/vendors/honeypot/chaitin/dsensor-vds-s-h-40-25-07-001"
	threatbookHFish "github.com/JimWen/secfabric/internal/mock/vendors/honeypot/threatbook/hfish"
	alienvaultOTX "github.com/JimWen/secfabric/internal/mock/vendors/intel/alienvault/otx-v1"
	chaitinCloudAtlas "github.com/JimWen/secfabric/internal/mock/vendors/intel/chaitin/cloudatlas"
	cisaKEV "github.com/JimWen/secfabric/internal/mock/vendors/intel/cisa/kev-v1"
	crowdsecEngine "github.com/JimWen/secfabric/internal/mock/vendors/intel/crowdsec/security-engine"
	filigranOpenCTI "github.com/JimWen/secfabric/internal/mock/vendors/intel/filigran/opencti"
	firstEPSS "github.com/JimWen/secfabric/internal/mock/vendors/intel/first/epss-v1"
	fofaMapper "github.com/JimWen/secfabric/internal/mock/vendors/intel/fofa/network-space-mapper"
	mispPlatform "github.com/JimWen/secfabric/internal/mock/vendors/intel/misp/misp"
	nistNVD "github.com/JimWen/secfabric/internal/mock/vendors/intel/nist/nvd-v2"
	qianxinHunterPublic "github.com/JimWen/secfabric/internal/mock/vendors/intel/qianxin/hunter-public"
	qianxinHunter23 "github.com/JimWen/secfabric/internal/mock/vendors/intel/qianxin/hunter-v23-1"
	shodanInternetDB "github.com/JimWen/secfabric/internal/mock/vendors/intel/shodan/internetdb-v1"
	tencentTIX "github.com/JimWen/secfabric/internal/mock/vendors/intel/tencent/tix-saas"
	thehiveCortex "github.com/JimWen/secfabric/internal/mock/vendors/intel/thehive/cortex"
	threatbookCloudAPI "github.com/JimWen/secfabric/internal/mock/vendors/intel/threatbook/cloudapi-v3"
	threatbookNGTIP "github.com/JimWen/secfabric/internal/mock/vendors/intel/threatbook/ngtip-v5"
	threatbookTDP "github.com/JimWen/secfabric/internal/mock/vendors/intel/threatbook/tdp"
	threatbookTIP "github.com/JimWen/secfabric/internal/mock/vendors/intel/threatbook/tip-v4"
	threatbookTDPHost "github.com/JimWen/secfabric/internal/mock/vendors/ndr/threatbook/tdp-host"
)

func init() {
	Register(Definition{ID: "apt-sandbox/threatbook-claudsandbox-v3", Demo: b1IntelDemo(true, map[string]any{"sandbox_type": "linux_fixture"}, "api_key"), Auth: []string{"API key query"}, Pagination: []string{"single response"}, Capabilities: []string{"x-threatbook.claudsandbox_v3.file.report", "x-threatbook.claudsandbox_v3.file.engines"}, Datasets: []string{"intel-file-report"}}, func(o Options) http.Handler { return threatbookSandbox.New(o.Seed, o.Credential) })
	Register(Definition{ID: "honeypot/chaitin-dsensor-vds-s-h-40-25-07-001", Demo: b1IntelDemo(true, nil, "api_token"), Auth: []string{"API-Token header"}, Pagination: []string{"single response"}, Capabilities: []string{"device.health"}, Datasets: []string{}}, func(o Options) http.Handler { return chaitinDSensor.New(o.Seed, o.Credential) })
	Register(Definition{ID: "honeypot/threatbook-hfish", Demo: b1IntelDemo(true, nil, "api_key"), Auth: []string{"API key query"}, Pagination: []string{"page/limit"}, Capabilities: []string{"x-threatbook.hfish.attacks.ips", "x-threatbook.hfish.attacks.details", "x-threatbook.hfish.system.info", "device.health"}, Datasets: []string{"intel-attack-ip", "event-honeypot"}}, func(o Options) http.Handler { return threatbookHFish.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/alienvault-otx-v1", Demo: b1IntelDemo(true, map[string]any{"probe_target": "192.0.2.91"}), Auth: []string{"none"}, Pagination: []string{"single response"}, Capabilities: []string{"x-alienvault.ip.check", "x-alienvault.domain.check"}, Datasets: []string{"intel-ip", "intel-domain"}}, func(o Options) http.Handler { return alienvaultOTX.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/chaitin-cloudatlas", Demo: b1IntelDemo(true, nil, "token"), Auth: []string{"TOKEN header"}, Pagination: []string{"bounded pages for normalized inventory"}, Capabilities: []string{"device.health"}, Datasets: []string{"intel-ip", "intel-domain"}}, func(o Options) http.Handler { return chaitinCloudAtlas.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/cisa-kev-v1", Demo: b1IntelDemo(true, nil), Auth: []string{"none"}, Pagination: []string{"single response"}, Capabilities: []string{"x-cisa.kev.check"}, Datasets: []string{"vulnerability-kev"}}, func(o Options) http.Handler { return cisaKEV.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/crowdsec-security-engine", Demo: b1IntelDemo(true, map[string]any{"machine_id": "fake-b1-demo-machine"}, "password", "api_key"), Auth: []string{"session"}, Capabilities: []string{"blocklist.read", "network.block_ip"}, Datasets: []string{"alerts"}}, func(o Options) http.Handler { return crowdsecEngine.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/filigran-opencti", Demo: b1IntelDemo(true, nil, "api_key"), Auth: []string{"bearer"}, Capabilities: []string{"x-filigran.indicators.read", "x-filigran.reports.read", "x-filigran.observable.create"}, Datasets: []string{"observables"}}, func(o Options) http.Handler { return filigranOpenCTI.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/first-epss-v1", Demo: b1IntelDemo(true, map[string]any{"probe_target": "CVE-2099-0001"}), Auth: []string{"none"}, Pagination: []string{"single response"}, Capabilities: []string{"x-first.scores.get"}, Datasets: []string{"vulnerability-score"}}, func(o Options) http.Handler { return firstEPSS.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/fofa-network-space-mapper", Demo: b1IntelDemo(true, map[string]any{"email": "fake-b1-demo@example.invalid", "query": `ip="192.0.2.71"`}, "api_key"), Auth: []string{"email and key query"}, Pagination: []string{"bounded pages for normalized inventory"}, Capabilities: []string{"device.health"}, Datasets: []string{"intel-ip"}}, func(o Options) http.Handler { return fofaMapper.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/misp-misp", Demo: b1IntelDemo(true, nil, "api_key"), Auth: []string{"api-key header"}, Capabilities: []string{"x-misp.events.read", "x-misp.attribute.add"}, Datasets: []string{"attributes"}}, func(o Options) http.Handler { return mispPlatform.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/nist-nvd-v2", Demo: b1IntelDemo(true, nil, "api_key"), Auth: []string{"optional apiKey header"}, Pagination: []string{"startIndex/resultsPerPage bounded page"}, Capabilities: []string{"x-nist.cve.lookup", "x-nist.cve.search"}, Datasets: []string{"vulnerability-cve"}}, func(o Options) http.Handler { return nistNVD.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/qianxin-hunter-public", Demo: b1IntelDemo(true, map[string]any{"query": `ip="192.0.2.71"`}, "api_key"), Auth: []string{"api-key query"}, Pagination: []string{"bounded pages for normalized inventory"}, Capabilities: []string{"device.health"}, Datasets: []string{"intel-ip"}}, func(o Options) http.Handler { return qianxinHunterPublic.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/qianxin-hunter-v23-1", Demo: b1IntelDemo(true, map[string]any{"query": `ip="192.0.2.71"`}, "api_key"), Auth: []string{"api-key query"}, Pagination: []string{"bounded pages for normalized inventory"}, Capabilities: []string{"device.health"}, Datasets: []string{"intel-ip"}}, func(o Options) http.Handler { return qianxinHunter23.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/shodan-internetdb-v1", Demo: b1IntelDemo(true, map[string]any{"probe_target": "192.0.2.91"}), Auth: []string{"none"}, Pagination: []string{"single response"}, Capabilities: []string{"x-shodan.ip.lookup"}, Datasets: []string{"intel-ip"}}, func(o Options) http.Handler { return shodanInternetDB.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/tencent-tix-saas", Demo: b1IntelDemo(true, nil, "api_key"), Auth: []string{"body app key"}, Pagination: []string{"single response"}, Capabilities: []string{"device.health"}, Datasets: []string{}}, func(o Options) http.Handler { return tencentTIX.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/thehive-cortex", Demo: b1IntelDemo(true, nil, "api_key"), Auth: []string{"bearer"}, Capabilities: []string{"x-thehive.analyzers.read", "x-thehive.observable.analyze"}, Datasets: []string{"analysis-jobs"}}, func(o Options) http.Handler { return thehiveCortex.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/threatbook-cloudapi-v3", Demo: b1IntelDemo(true, nil, "api_key"), Auth: []string{"API key query"}, Pagination: []string{"single response"}, Capabilities: []string{"x-threatbook.cloudapi_v3.ip.reputation", "x-threatbook.cloudapi_v3.domain.query"}, Datasets: []string{"intel-ip", "intel-domain"}}, func(o Options) http.Handler { return threatbookCloudAPI.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/threatbook-ngtip-v5", Demo: b1IntelDemo(true, nil, "api_key"), Auth: []string{"API key query"}, Pagination: []string{"single response"}, Capabilities: []string{"x-threatbook.ngtip_v5.ip.reputation", "x-threatbook.ngtip_v5.dns.compromised", "x-threatbook.ngtip_v5.file.reputation", "x-threatbook.ngtip_v5.ip.location", "x-threatbook.ngtip_v5.vulnerability.query"}, Datasets: []string{"intel-ip", "intel-domain", "intel-hash", "intel-ip-location"}}, func(o Options) http.Handler { return threatbookNGTIP.New(o.Seed, o.Credential) })
	// S1 retains these CLI aliases; only the combined ndr/threatbook-tdp opts into Demo.
	Register(Definition{ID: "intel/threatbook-tdp", Auth: []string{"HMAC-SHA256 query"}, Pagination: []string{"single response"}, Capabilities: []string{"x-threatbook.domain.block"}, Datasets: []string{}}, func(o Options) http.Handler { return threatbookTDP.New(o.Seed, o.Credential) })
	Register(Definition{ID: "intel/threatbook-tip-v4", Demo: b1IntelDemo(true, nil, "api_key"), Auth: []string{"API key query"}, Pagination: []string{"single response"}, Capabilities: []string{"x-threatbook.tip_v4.ip.reputation"}, Datasets: []string{"intel-ip"}}, func(o Options) http.Handler { return threatbookTIP.New(o.Seed, o.Credential) })
	Register(Definition{ID: "ndr/threatbook-tdp-host", Auth: []string{"tdp-authentication header"}, Pagination: []string{"nested body cur_page/page_size"}, Capabilities: []string{"x-threatbook.tdp_host.host.compromised"}, Datasets: []string{"intel-compromised-host"}}, func(o Options) http.Handler { return threatbookTDPHost.New(o.Seed, o.Credential) })
}

// b1IntelDemo reuses schema-aware credential placement and stable vendor names.
// A separate site keeps intelligence demos outside the existing response story.
func b1IntelDemo(probe bool, values map[string]any, secretFields ...string) *DemoDeviceSpec {
	spec := vendorDemo(values, secretFields...)
	spec.Labels = map[string]string{"site": "b1-intel-demo", "batch": "b1-intel"}
	spec.Probe = probe
	return spec
}
