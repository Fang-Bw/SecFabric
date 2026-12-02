package mock

import (
	b4vendor0 "github.com/JimWen/secfabric/internal/mock/vendors/asset/qianxin/caasm-v1"
	b4vendor1 "github.com/JimWen/secfabric/internal/mock/vendors/cloud/anyi/cloud-native-security"
	b4vendor8 "github.com/JimWen/secfabric/internal/mock/vendors/edr/dptech/eds"
	b4vendor23 "github.com/JimWen/secfabric/internal/mock/vendors/gateway/das/gateway-v3"
	b4vendor24 "github.com/JimWen/secfabric/internal/mock/vendors/gateway/leadsec/tam"
	b4vendor28 "github.com/JimWen/secfabric/internal/mock/vendors/identity/jumpserver/bastionhost-v4-10-16"
	b4vendor30 "github.com/JimWen/secfabric/internal/mock/vendors/identity/tencent/bh"
	b4vendor31 "github.com/JimWen/secfabric/internal/mock/vendors/identity/zhizhangyi/mbs"
	b4vendor32 "github.com/JimWen/secfabric/internal/mock/vendors/siem/das/dbaudit"
	b4SAS "github.com/JimWen/secfabric/internal/mock/vendors/vuln/aliyun/sas-vulnerability-management"
	b4vendor33 "github.com/JimWen/secfabric/internal/mock/vendors/vuln/chaitin/cloudwalker"
	b4vendor35 "github.com/JimWen/secfabric/internal/mock/vendors/vuln/chaitin/jianwei-vuln"
	b4vendor36 "github.com/JimWen/secfabric/internal/mock/vendors/vuln/defectdojo/defectdojo"
	b4vendor37 "github.com/JimWen/secfabric/internal/mock/vendors/vuln/huoxian/dongtai-iast"
	b4vendor38 "github.com/JimWen/secfabric/internal/mock/vendors/vuln/infobyte/faraday-v5-22"
	b4vendor39 "github.com/JimWen/secfabric/internal/mock/vendors/vuln/nsfocus/rsas-v6-0r04f04sp09"
	b4vendor40 "github.com/JimWen/secfabric/internal/mock/vendors/vuln/owasp/dependency-track-sca-v5-0"
	b4vendor41 "github.com/JimWen/secfabric/internal/mock/vendors/vuln/qianxin/vs-secvss3600"
	"net/http"
)

func init() {
	Register(Definition{ID: "vuln/aliyun-sas-vulnerability-management", Demo: b4AssetIDDemo(map[string]any{"access_key": "fake-b4-access-key"}, true), Auth: []string{"aliyun-rpc-hmac-sha1"}, Datasets: []string{"vulnerability"}}, func(o Options) http.Handler { return b4SAS.New(o.Seed, o.Credential) })
	Register(Definition{ID: "asset/qianxin-caasm-v1", Demo: b4AssetIDDemo(map[string]any{"app_key": "fake-b4-app-key"}, true), Auth: []string{"caasm"}, Datasets: []string{}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor0.New(o.Seed, o.Credential) })
	Register(Definition{ID: "cloud/anyi-cloud-native-security", Demo: b4AssetIDDemo(nil, true), Auth: []string{"apikey"}, Datasets: []string{"asset-host"}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor1.New(o.Seed, o.Credential) })
	Register(Definition{ID: "edr/dptech-eds", Demo: b4AssetIDDemo(map[string]any{"username": "fixture-user"}, false), Auth: []string{"basic"}, Datasets: []string{}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor8.New(o.Seed, o.Credential) })
	Register(Definition{ID: "gateway/das-gateway-v3", Demo: b4AssetIDDemo(map[string]any{"username": "fixture-user"}, false), Auth: []string{"basic"}, Datasets: []string{}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor23.New(o.Seed, o.Credential) })
	Register(Definition{ID: "gateway/leadsec-tam", Demo: b4AssetIDDemo(map[string]any{"username": "fixture-user"}, true), Auth: []string{"leadsec"}, Datasets: []string{}, Capabilities: []string{"x-leadsec.blacklist.add"}}, func(o Options) http.Handler { return b4vendor24.New(o.Seed, o.Credential) })
	Register(Definition{ID: "identity/jumpserver-bastionhost-v4-10-16", Demo: b4AssetIDDemo(nil, true), Auth: []string{"bearer"}, Datasets: []string{"asset-host", "asset-account", "event-login"}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor28.New(o.Seed, o.Credential) })
	Register(Definition{ID: "identity/tencent-bh", Demo: b4AssetIDDemo(map[string]any{"region": "ap-guangzhou", "secret_id": "fake-b4-secret-id"}, true), Auth: []string{"tc3"}, Datasets: []string{"asset-host", "asset-account", "event-login"}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor30.New(o.Seed, o.Credential) })
	Register(Definition{ID: "identity/zhizhangyi-mbs", Demo: b4AssetIDDemo(map[string]any{"org_code": "fixture-org", "department_id": "department-41", "appkey": "fake-b4-appkey"}, true), Auth: []string{"mbs"}, Datasets: []string{"asset-account"}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor31.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/das-dbaudit", Demo: b4AssetIDDemo(map[string]any{"access_key": "fake-b4-access-key"}, true), Auth: []string{"dbaudit"}, Datasets: []string{}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor32.New(o.Seed, o.Credential) })
	Register(Definition{ID: "vuln/chaitin-cloudwalker", Demo: b4AssetIDDemo(nil, true), Auth: []string{"bearer"}, Datasets: []string{"vulnerability-cluster", "vulnerability-microservice"}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor33.New(o.Seed, o.Credential) })
	Register(Definition{ID: "vuln/chaitin-jianwei-vuln", Demo: b4AssetIDDemo(nil, true), Auth: []string{"bearer"}, Datasets: []string{}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor35.New(o.Seed, o.Credential) })
	Register(Definition{ID: "vuln/defectdojo-defectdojo", Demo: b4AssetIDDemo(nil, true), Auth: []string{"apikey"}, Datasets: []string{"vulnerability"}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor36.New(o.Seed, o.Credential) })
	Register(Definition{ID: "vuln/huoxian-dongtai-iast", Demo: b4AssetIDDemo(nil, true), Auth: []string{"apikey"}, Datasets: []string{"vulnerability", "asset-software"}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor37.New(o.Seed, o.Credential) })
	Register(Definition{ID: "vuln/infobyte-faraday-v5-22", Demo: b4AssetIDDemo(map[string]any{"username": "fixture-user", "workspace": "fixture-workspace"}, true), Auth: []string{"basic"}, Datasets: []string{"asset-host", "vulnerability"}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor38.New(o.Seed, o.Credential) })
	Register(Definition{ID: "vuln/nsfocus-rsas-v6-0r04f04sp09", Demo: b4AssetIDDemo(map[string]any{"username": "fixture-user"}, true), Auth: []string{"rsas"}, Datasets: []string{}, Capabilities: []string{"device.status.read"}}, func(o Options) http.Handler { return b4vendor39.New(o.Seed, o.Credential) })
	Register(Definition{ID: "vuln/owasp-dependency-track-sca-v5-0", Demo: b4AssetIDDemo(map[string]any{"project_uuid": "project-41"}, true), Auth: []string{"apikey"}, Datasets: []string{"asset-software", "vulnerability"}, Capabilities: []string{}}, func(o Options) http.Handler { return b4vendor40.New(o.Seed, o.Credential) })
	Register(Definition{ID: "vuln/qianxin-vs-secvss3600", Demo: b4AssetIDDemo(nil, true), Auth: []string{"secvss"}, Datasets: []string{}, Capabilities: []string{"device.status.read"}}, func(o Options) http.Handler { return b4vendor41.New(o.Seed, o.Credential) })
}

// b4AssetIDDemo shares the standard credential partitioning and gives this
// batch an independent scenario label. Fake identifiers are public mock inputs.
func b4AssetIDDemo(values map[string]any, probe bool) *DemoDeviceSpec {
	spec := vendorDemo(values, "credential")
	spec.Labels = map[string]string{"site": "b4-assetid-demo"}
	spec.Probe = probe
	return spec
}
