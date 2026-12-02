package mock_test

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

var b2Packages = map[string]int{
	"waf/imperva-waf-gateway-v13-6-90":      12,
	"waf/leadsec-waf":                       19,
	"waf/qiming-tianqing-waf":               5,
	"waf/baiduwaf-waf-web-template":         10,
	"firewall/fortinet-fw":                  10,
	"waf/cloudflare-waf":                    5,
	"firewall/tencent-cfw":                  3,
	"firewall/tencent-lighthouse-firewall":  7,
	"firewall/qianxin-secgate3600-v3-6-6-0": 6, // Two login/logout pairs merge into one shared session.
	"firewall/qianxin-secgate3600-web":      3,
	"waf/volcengine-waf":                    14,
	"firewall/volcengine-cloud-firewall":    22,
	"firewall/h3c-secpath":                  10,
	"waf/fortinet-waf":                      4,
}

func TestB2SignedRequestsAgainstIndependentMock(t *testing.T) {
	for _, name := range []string{"waf/volcengine-waf", "firewall/volcengine-cloud-firewall"} {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", name))
			require.Empty(t, report.Errors)
			handler, err := mock.New(name, mock.Options{Credential: "fake-b2-signing-key"})
			require.NoError(t, err)
			server := httptest.NewServer(handler)
			defer server.Close()
			policy, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.1/32"}})
			require.NoError(t, err)
			engine := executor.New(executor.Options{Egress: policy})
			defer engine.Close()
			device := executor.Device{ID: name, PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true, "access_key_id": "fake-b2-access-id", "region": "cn-beijing"}, Secret: map[string]any{"secret_access_key": "fake-b2-signing-key"}}
			_, err = engine.Invoke(context.Background(), device, p.Probe.Operation, map[string]any{"payload": map[string]any{"filter": "a b&c"}})
			require.NoError(t, err)
			device.ID += "-invalid"
			device.Secret = map[string]any{"secret_access_key": "fake-wrong-key"}
			_, err = engine.Invoke(context.Background(), device, p.Probe.Operation, map[string]any{})
			require.Error(t, err)
		})
	}
}

func TestB2PackagesAndOfflineEvidence(t *testing.T) {
	for name, count := range b2Packages {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", name))
			require.Empty(t, report.Errors, report.String())
			operations, interfaces := b2Surface(p)
			require.GreaterOrEqual(t, len(operations), count)
			require.Contains(t, p.Catalog.Sources, "octobus")
			require.GreaterOrEqual(t, len(interfaces), count)
			for _, op := range operations {
				if name == "firewall/qianxin-secgate3600-v3-6-6-0" && op.ID == "policy.list" {
					require.Equal(t, "octobus@fe5f59bf46f12ee24e945864a37cf91c757b4aa6:services/qianxin__fw-secgate3600-policy#ListSecPolicy", op.SourceRef)
				} else {
					require.True(t, strings.HasPrefix(op.SourceRef, "octobus@fe5f59b:services/"), op.ID)
				}
			}
			for _, entry := range interfaces {
				require.Equal(t, "confirmed", entry.Status)
				require.NotEmpty(t, entry.Note)
			}
			_, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 7, Credential: "fake-b2-password"})
			require.NoError(t, err)
			result := pkgtest.Run(context.Background(), p, "")
			require.NotEmpty(t, result.Cases)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

// The two previous SecGate packages contribute six distinct operations to the
// merged package. Keep their complete surface assertions; S1 tests cover the
// full merged inventory and all original package cases are still run above.
func b2Surface(p *pkgspec.Package) ([]pkgspec.Operation, []pkgspec.InterfaceClassification) {
	if p.Metadata.Name != "qianxin-secgate3600-v3-6-6-0" {
		return p.Operations, p.Interfaces
	}
	ids := map[string]bool{"session.login": true, "session.logout": true, "address_group.replace": true, "policy.list": true, "policy.replace": true, "policy.move": true}
	var operations []pkgspec.Operation
	var interfaces []pkgspec.InterfaceClassification
	for _, op := range p.Operations {
		if ids[op.ID] {
			operations = append(operations, op)
		}
	}
	for _, entry := range p.Interfaces {
		if ids[entry.Operation] {
			interfaces = append(interfaces, entry)
		}
	}
	return operations, interfaces
}
