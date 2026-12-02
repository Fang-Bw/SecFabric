package mock

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/hids/qingteng"
	"github.com/JimWen/secfabric/internal/mock/vendors/waf/dbappsecurity"
	"github.com/JimWen/secfabric/internal/mock/vendors/waf/f5"
	"github.com/JimWen/secfabric/internal/mock/vendors/waf/hillstone"
	"github.com/JimWen/secfabric/internal/mock/vendors/waf/nsfocus"
)

var r13bEntries = []registration{
	{Definition: Definition{ID: "waf/hillstone-waf-v5-5-r12", Demo: vendorDemo(map[string]any{"lang": "zh_CN"}, "password", "api_token"), Auth: []string{"cookie-session", "X-Auth headers"}, Pagination: []string{"single response inventory"}, Capabilities: []string{"device.health", "waf.site.read", "blocklist.read"}, Datasets: []string{"config-site", "config-policy", "config-access-policy", "config-vsys", "alert-web-security"}}, build: vendor(hillstone.New)},
	{Definition: Definition{ID: "waf/dbappsecurity-mingyu-waf", Demo: vendorDemo(map[string]any{"interface_verified": true}, "password"), Auth: []string{"RSA PKCS1 v1.5 login", "bearer-session"}, Pagination: []string{"single response inventory"}, Capabilities: []string{"device.health", "waf.site.read", "blocklist.read", "allowlist.read", "network.block_ip", "network.unblock_ip"}, Datasets: []string{"config-site"}}, build: vendor(dbappsecurity.New)},
	{Definition: Definition{ID: "waf/nsfocus-waf-v6-0-7", Demo: vendorDemo(map[string]any{"interface_verified": true}, "password"), Auth: []string{"bearer-session", "SHA1 request signature"}, Pagination: []string{"single response inventory"}, Capabilities: []string{"device.health", "blocklist.read", "network.block_ip", "network.unblock_ip"}, Datasets: []string{"config-policy"}}, build: vendor(nsfocus.New)},
	{Definition: Definition{ID: "waf/f5-awaf", Demo: vendorDemo(map[string]any{"policy_id": "secfabric-policy", "policy_name": "secfabric-deny", "policy_owned": true, "policy_enforced": true, "interface_verified": true}, "password"), Auth: []string{"X-F5-Auth-Token session"}, Pagination: []string{"single response inventory"}, Capabilities: []string{"device.health", "waf.rule.read", "blocklist.read", "allowlist.read", "network.block_ip", "network.unblock_ip"}, Datasets: []string{"config-policy"}}, build: vendor(f5.New)},
	{Definition: Definition{ID: "hids/qingteng-hids-v3-4", Demo: vendorDemo(map[string]any{"system_type": "linux", "interface_verified": true, "baseline_job_id": "job-neutral-01"}, "password"), Auth: []string{"bearer-session", "SHA1 request signature"}, Pagination: []string{"zero-based page/size"}, Capabilities: []string{"host.isolate", "host.release", "host.isolation.read"}, Datasets: []string{"asset-host", "asset-process", "asset-port", "asset-account", "asset-accountgroup", "asset-pkg", "asset-app", "asset-service", "asset-task", "asset-webapp", "asset-website", "asset-webframe", "asset-dbinfo", "asset-jar", "asset-kernel", "asset-env", "alert-brutecrack", "alert-abnormallogin", "alert-webshell", "alert-bounceshell", "alert-localrights", "alert-backdoor", "alert-honeypot", "vulnerability-patch", "vulnerability-poc", "risk-app", "risk-system", "risk-access", "risk-account", "risk-weakpwd", "risk-weakfile", "event-shelllog", "baseline-jobs", "baseline-results"}}, build: vendor(qingteng.NewV34)},
	{Definition: Definition{ID: "hids/qingteng-hids-v5", Demo: vendorDemo(map[string]any{"baseline_task_id": "task-neutral-01", "baseline_id": "baseline-neutral-01", "asset_account_name": "fake-account-definition"}, "token"), Auth: []string{"bearer"}, Pagination: []string{"zero-based page/size"}, Capabilities: []string{}, Datasets: []string{"asset-host", "asset-agent", "alert-detection", "config-baseline", "config-baseline-task", "baseline-results", "event-results", "event-history", "config-asset-definitions", "asset-process", "asset-port", "asset-account", "asset-software", "vulnerability-poc", "event-definitions", "event-host"}}, build: vendor(qingteng.NewV5)},
}

func init() {
	for _, entry := range r13bEntries {
		Register(entry.Definition, entry.build)
	}
}
