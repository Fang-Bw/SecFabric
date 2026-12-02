package mock_test

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

// Each exception describes a runtime limitation, never a substitute for a failed request.
func TestM3MockCoverage(t *testing.T) {
	paths := []string{
		"cloud/tencent-csip", "cloud/tencent-ssl-v2019-12-05", "firewall/tencent-cfw", "firewall/tencent-lighthouse-firewall", "identity/tencent-bh", "intel/tencent-tix-saas",
		"cloud/huawei-ccm-v3", "cloud/huawei-dns-v2", "waf/huaweicloud-waf", "waf/baiduwaf-waf-web-template", "cloud/ctyun-accessone-v2",
		"intel/misp-misp", "intel/filigran-opencti", "intel/thehive-cortex", "intel/crowdsec-security-engine",
		"demo/demo-edr", "demo/demo-firewall", "demo/demo-hids", "demo/demo-intel", "demo/demo-ndr", "demo/demo-scanner",
	}
	exceptions := map[string]string{
		// The shared story scene remains empty; the explicit inventory scene is exercised separately.
		"huaweicloud-waf/allowlist.read":                     "empty_data",
		"huaweicloud-waf/network.unblock_ip":                 "write_not_exercised",
		"ctyun-accessone-v2/x-ctyun.access_control.block_ip": "rollback_unavailable",
		"misp-misp/x-misp.attribute.add":                     "rollback_unavailable",
		"filigran-opencti/x-filigran.observable.create":      "rollback_unavailable",
		"thehive-cortex/x-thehive.observable.analyze":        "rollback_unavailable",
		// The story firewall deliberately starts empty. Stateful coverage is tested separately.
		"demo-firewall/blocklist.read":     "empty_data",
		"demo-firewall/network.unblock_ip": "rollback_not_exercised",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) { m3AuditPackage(t, path, exceptions) })
	}
}

func m3AuditPackage(t *testing.T, path string, exceptions map[string]string) {
	t.Helper()
	p, validation := pkgspec.Load("../../packages/" + path)
	require.Empty(t, validation.Errors, validation.String())
	result := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: p.Metadata.Name, Version: p.Metadata.Version}, p)
	for _, c := range result.Checks {
		t.Run(c.Kind+"/"+c.ID, func(t *testing.T) { m3AuditCheck(t, path, p.Metadata.Name, c, exceptions) })
	}
}

func m3AuditCheck(t *testing.T, path, name string, c mockaudit.Check, exceptions map[string]string) {
	t.Helper()
	if reason, ok := exceptions[name+"/"+c.ID]; ok {
		require.Equal(t, reason, c.Reason, "%+v", c)
		if reason == "rollback_unavailable" {
			require.Len(t, c.Phases, 4)
			require.Equal(t, "ok", c.Phases[0].Status, "precheck/plan")
			require.Equal(t, "ok", c.Phases[1].Status, "actual execution")
			require.NotEmpty(t, c.Note, "irreversible rationale")
		}
		return
	}
	require.Equal(t, "ok", c.Status, "%+v", c)
	require.Zero(t, c.MappingErrors)
	if c.Kind == "dataset" && (path == "waf/baiduwaf-waf-web-template" || path == "intel/misp-misp" || path == "intel/filigran-opencti" || path == "intel/thehive-cortex" || path == "intel/crowdsec-security-engine") {
		require.GreaterOrEqual(t, c.Rows, 2, "%+v", c)
	}
}
