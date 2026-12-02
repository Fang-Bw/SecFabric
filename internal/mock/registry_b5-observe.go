package mock

import (
	"net/http"

	b5gateway5 "github.com/JimWen/secfabric/internal/mock/vendors/cloud/ctyun/accessone-v2"
	b5gateway2 "github.com/JimWen/secfabric/internal/mock/vendors/cloud/huawei/ccm-v3"
	b5gateway3 "github.com/JimWen/secfabric/internal/mock/vendors/cloud/huawei/dns-v2"
	b5kubernetes "github.com/JimWen/secfabric/internal/mock/vendors/cloud/kubernetes/kubernetes-api-v1"
	b5openstack "github.com/JimWen/secfabric/internal/mock/vendors/cloud/openinfra/openstack-yoga-v2022-1"
	b5gateway4 "github.com/JimWen/secfabric/internal/mock/vendors/cloud/tencent/ssl-v2019-12-05"
	b5gateway0 "github.com/JimWen/secfabric/internal/mock/vendors/gateway/apache/apisix-v3-17"
	b5gateway1 "github.com/JimWen/secfabric/internal/mock/vendors/gateway/api7/enterprise-v3-10-2"
	b5gateway6 "github.com/JimWen/secfabric/internal/mock/vendors/gateway/hermes/gateway-v1"
	siem3 "github.com/JimWen/secfabric/internal/mock/vendors/siem/ailpha/platform"
	siem4 "github.com/JimWen/secfabric/internal/mock/vendors/siem/chaitin/cosmos"
	siem0 "github.com/JimWen/secfabric/internal/mock/vendors/siem/elastic/elasticsearch-v7-10-0"
	siem1 "github.com/JimWen/secfabric/internal/mock/vendors/siem/elastic/kibana-v7-10-0"
	siem2 "github.com/JimWen/secfabric/internal/mock/vendors/siem/elastic/kibana-v7-17-26"
	b5openobserve "github.com/JimWen/secfabric/internal/mock/vendors/siem/openobserve/openobserve-v0-15-1"
	b5alertmanager "github.com/JimWen/secfabric/internal/mock/vendors/siem/prometheus/alertmanager-v0-27-0"
	b5prometheus "github.com/JimWen/secfabric/internal/mock/vendors/siem/prometheus/prometheus-v3-0-1"
	siem5 "github.com/JimWen/secfabric/internal/mock/vendors/siem/wazuh/siem"
)

func init() {
	Register(Definition{ID: "siem/elastic-elasticsearch-v7-10-0", Demo: b5ObserveDemo(nil, "password"), Auth: []string{"basic"}, Pagination: []string{"single response"}, Capabilities: []string{"device.health"}, Datasets: []string{"config-indices"}}, func(o Options) http.Handler { return siem0.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/elastic-kibana-v7-10-0", Demo: b5ObserveDemo(nil, "password"), Auth: []string{"basic"}, Pagination: []string{"page"}, Capabilities: []string{"device.health", "device.status.read"}, Datasets: []string{"config-saved-objects"}}, func(o Options) http.Handler { return siem1.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/elastic-kibana-v7-17-26", Demo: b5ObserveDemo(nil, "password"), Auth: []string{"basic"}, Pagination: []string{"page"}, Capabilities: []string{"device.health", "device.status.read"}, Datasets: []string{"config-saved-objects"}}, func(o Options) http.Handler { return siem2.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/ailpha-platform", Demo: b5ObserveDemo(nil, "api_key"), Auth: []string{"apikey"}, Pagination: []string{"page"}, Capabilities: []string{"device.health"}, Datasets: []string{"config-linkage-strategies"}}, func(o Options) http.Handler { return siem3.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/chaitin-cosmos", Demo: b5ObserveDemo(nil, "api_token"), Auth: []string{"bearer"}, Pagination: []string{"single response"}, Capabilities: []string{"device.health"}, Datasets: []string{}}, func(o Options) http.Handler { return siem4.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/wazuh-siem", Demo: b5ObserveDemo(map[string]any{"agent_id": "052"}, "password"), Auth: []string{"basic"}, Pagination: []string{"offset"}, Capabilities: []string{"device.health"}, Datasets: []string{"alert-events", "vulnerability-agent"}}, func(o Options) http.Handler { return siem5.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/prometheus-alertmanager-v0-27-0", Demo: b5ObserveDemo(nil, "token"), Auth: []string{"bearer"}, Pagination: nil, Capabilities: []string{"device.health", "device.status.read"}, Datasets: []string{"alerts", "silences", "receivers"}}, func(o Options) http.Handler { return b5alertmanager.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/prometheus-prometheus-v3-0-1", Demo: b5ObserveDemo(map[string]any{"promql": "up"}, "token"), Auth: []string{"bearer"}, Pagination: nil, Capabilities: []string{"device.health", "device.status.read"}, Datasets: []string{"samples", "alerts", "targets", "rules"}}, func(o Options) http.Handler { return b5prometheus.New(o.Seed, o.Credential) })
	Register(Definition{ID: "siem/openobserve-openobserve-v0-15-1", Demo: b5ObserveDemo(map[string]any{"org_id": "org-71", "stream": "logs"}, "password"), Auth: []string{"basic"}, Pagination: nil, Capabilities: []string{"device.health"}, Datasets: []string{"organizations", "streams", "functions", "logs"}}, func(o Options) http.Handler { return b5openobserve.New(o.Seed, o.Credential) })
	Register(Definition{ID: "cloud/kubernetes-kubernetes-api-v1", Demo: b5ObserveDemo(nil, "token"), Auth: []string{"bearer"}, Pagination: []string{"cursor"}, Capabilities: []string{"device.health"}, Datasets: []string{"namespaces", "pods", "services", "deployments", "nodes"}}, func(o Options) http.Handler { return b5kubernetes.New(o.Seed, o.Credential) })
	Register(Definition{ID: "cloud/openinfra-openstack-yoga-v2022-1", Demo: b5ObserveDemo(map[string]any{"project_name": "lab", "project_id": "project-71"}, "password"), Auth: []string{"session"}, Pagination: nil, Capabilities: []string{"device.health"}, Datasets: []string{"projects", "servers", "networks", "volumes", "flavors"}}, func(o Options) http.Handler { return b5openstack.New(o.Seed, o.Credential) })
	Register(Definition{ID: "gateway/apache-apisix-v3-17", Demo: b5ObserveDemo(nil, "api_key"), Auth: []string{"apikey"}, Pagination: []string{"page"}, Capabilities: []string{"device.health"}, Datasets: []string{"config-route", "config-upstream"}}, func(o Options) http.Handler { return b5gateway0.New(o.Seed, o.Credential) })
	Register(Definition{ID: "gateway/api7-enterprise-v3-10-2", Demo: b5ObserveDemo(map[string]any{"gateway_group_id": "group-41", "service_id": "service-41"}, "api_key"), Auth: []string{"apikey"}, Pagination: []string{"page"}, Capabilities: []string{"device.health"}, Datasets: []string{"config-routes", "config-services", "config-global_rules"}}, func(o Options) http.Handler { return b5gateway1.New(o.Seed, o.Credential) })
	Register(Definition{ID: "cloud/huawei-ccm-v3", Demo: b5ObserveDemo(map[string]any{"ak": "fake-access-key"}, "sk"), Auth: []string{"huawei-ccm"}, Pagination: []string{"offset"}, Capabilities: []string{"device.health"}, Datasets: []string{"config-certificates"}}, func(o Options) http.Handler { return b5gateway2.New(o.Seed, o.Credential) })
	Register(Definition{ID: "cloud/huawei-dns-v2", Demo: b5ObserveDemo(map[string]any{"ak": "fake-access-key", "zone_id": "zone-41"}, "sk"), Auth: []string{"huawei-dns"}, Pagination: []string{"offset"}, Capabilities: []string{"device.health"}, Datasets: []string{"config-zones", "config-recordsets"}}, func(o Options) http.Handler { return b5gateway3.New(o.Seed, o.Credential) })
	Register(Definition{ID: "cloud/tencent-ssl-v2019-12-05", Demo: b5ObserveDemo(map[string]any{"secret_id": "fake-access-key", "region": "ap-guangzhou"}, "secret_key"), Auth: []string{"tencent"}, Pagination: []string{"offset"}, Capabilities: []string{"device.health"}, Datasets: []string{"config-certificates"}}, func(o Options) http.Handler { return b5gateway4.New(o.Seed, o.Credential) })
	Register(Definition{ID: "cloud/ctyun-accessone-v2", Demo: b5ObserveDemo(map[string]any{"ak": "fake-access-key", "domain": "app.example.invalid", "product_code": "test-product", "interface_verified": false}, "sk"), Auth: []string{"ctyun"}, Pagination: []string{"page"}, Capabilities: []string{"device.health", "x-ctyun.access_control.block_ip"}, Datasets: []string{"config-domains", "config-waf"}}, func(o Options) http.Handler { return b5gateway5.New(o.Seed, o.Credential) })
	Register(Definition{ID: "gateway/hermes-gateway-v1", Demo: b5ObserveDemo(map[string]any{"health_path": "/health", "webhook_path": "/webhook"}, "api_key"), Auth: []string{"apikey"}, Pagination: []string{"none"}, Capabilities: []string{"device.health"}, Datasets: []string{}}, func(o Options) http.Handler { return b5gateway6.New(o.Seed, o.Credential) })
}

// Profile identifiers are synthetic values required by the local mocks,
// including OpenStack's lab/project-71. They are never production defaults.
func b5ObserveDemo(values map[string]any, secretFields ...string) *DemoDeviceSpec {
	spec := vendorDemo(values, secretFields...)
	spec.Labels = map[string]string{"site": "b5-observe-demo"}
	return spec
}
