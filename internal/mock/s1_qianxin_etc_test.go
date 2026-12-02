package mock_test

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// These are release identities, not reference plugin names. Counts protect the
// existing offline coverage while the SecGate interface families are combined.
var s1Packages = map[string]int{
	"edr/huorong-edr-v1-0":                  25,
	"firewall/qihoo360-firewall-v5-5":       482,
	"firewall/qianxin-secgate3600-v3-6-6-0": 422,
	"firewall/qianxin-secgate3600-web":      4,
	"hids/chaitin-muyun-v3":                 778,
	"ndr/qianxin-skyeye-v4-0-14-0-sp2":      16,
	"siem/qianxin-ngsoc-v4-15-1":            42,
	"vuln/chaitin-dongjian-v2-8":            121,
	"waf/qihoo360-waf-v5-5":                 75,
	"waf/chaitin-safeline-v1-0-0":           105,
	"waf/huaweicloud-waf":                   66,
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestS1QianxinStandardPackages(t *testing.T) {
	operationID := regexp.MustCompile(`^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`)
	for path, minimumCases := range s1Packages {
		t.Run(path, func(t *testing.T) {
			p, validation := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, validation.Errors, validation.String())
			require.Equal(t, filepath.Base(path), p.Metadata.Name)
			require.Equal(t, p.Metadata.Vendor, p.Catalog.Vendor.ID)
			require.GreaterOrEqual(t, len(p.Cases), minimumCases)
			for _, op := range p.Operations {
				require.Regexp(t, operationID, op.ID)
				require.NotEqual(t, op.Title["en"], op.Title["zh"], op.ID)
				require.NotContains(t, op.ID, "reference")
				require.NotContains(t, op.SourceRef, "AgentFlocks/")
			}
			result := pkgtest.Run(context.Background(), p, "")
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

func TestS1SecGateMergedSurface(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/firewall/qianxin-secgate3600-v3-6-6-0")
	require.Empty(t, validation.Errors, validation.String())
	ids := make([]string, 0, len(p.Operations))
	for _, op := range p.Operations {
		ids = append(ids, op.ID)
	}
	for _, id := range []string{"session.login", "session.logout", "address_group.replace", "policy.list", "policy.replace", "policy.move", "deny_list.list", "deny_list.add", "deny_list.remove"} {
		require.Contains(t, ids, id)
	}
	require.GreaterOrEqual(t, len(p.Datasets), 2)
	for _, id := range []string{"config-blacklist", "config-policy"} {
		_, ok := p.Dataset(id)
		require.True(t, ok, "historical dataset %s missing", id)
	}
}

func TestS1ProductVersionFactsAndTitles(t *testing.T) {
	for path, version := range map[string]string{
		"firewall/qihoo360-firewall-v5-5": "V5.5R605P000B20240625",
		"waf/chaitin-safeline-v1-0-0":     "1.0",
	} {
		p, v := pkgspec.Load(filepath.Join("../../packages", path))
		require.Empty(t, v.Errors)
		require.Equal(t, version, p.Metadata.ProductVersions)
	}
	p, v := pkgspec.Load("../../packages/siem/qianxin-ngsoc-v4-15-1")
	require.Empty(t, v.Errors)
	found := false
	for _, op := range p.Operations {
		if op.ID == "alert_analysis.start" {
			found = true
			require.Equal(t, "发起告警研判", op.Title["zh"])
		}
	}
	require.True(t, found, "semantic resource/action identity")
}

func TestS1CatalogTitlesComposeWithoutRepeatingVendor(t *testing.T) {
	for path := range s1Packages {
		p, report := pkgspec.Load(filepath.Join("../../packages", path))
		require.Empty(t, report.Errors)
		for _, language := range []string{"zh", "en"} {
			require.NotContains(t, p.Catalog.Product.Title[language], p.Catalog.Vendor.Title[language], path+":"+language)
		}
	}
}

func TestS1SecGateHealthCapabilitiesMatchStandardOutput(t *testing.T) {
	for _, path := range []string{"firewall/qianxin-secgate3600-v3-6-6-0", "firewall/qianxin-secgate3600-web"} {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors)
			h, err := mock.New(p.Catalog.Mock, mock.Options{Credential: "fake-health-secret"})
			require.NoError(t, err)
			s := httptest.NewServer(h)
			defer s.Close()
			config, secrets := s1DemoCredentials(t, p, s.URL)
			e := executor.New(executor.Options{})
			defer e.Close()
			result, err := runner.New(e).Execute(context.Background(), executor.Device{ID: path, PackageRef: p, Config: config, Secret: secrets}, "device.health", nil, 1000)
			require.NoError(t, err)
			require.Equal(t, map[string]any{"status": "ok", "version": "", "raw": map[string]any{"authenticated": true}}, result.Data)
		})
	}
}

func s1DemoCredentials(t *testing.T, p *pkgspec.Package, baseURL string) (map[string]any, map[string]any) {
	t.Helper()
	for _, definition := range mock.List() {
		if definition.ID == p.Catalog.Mock {
			return definition.Demo.Credentials(p, baseURL, "fake-health-secret")
		}
	}
	t.Fatalf("missing demo definition for %s", p.Catalog.Mock)
	return nil, nil
}

func TestS1SecGateMergedSession(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/firewall/qianxin-secgate3600-v3-6-6-0")
	require.Empty(t, validation.Errors, validation.String())
	handler, err := mock.New(p.Catalog.Mock, mock.Options{Credential: "fake-s1-password"})
	require.NoError(t, err)
	server := httptest.NewServer(handler)
	defer server.Close()
	policy, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.1/32"}})
	require.NoError(t, err)
	engine := executor.New(executor.Options{Egress: policy})
	defer engine.Close()
	device := executor.Device{ID: "s1-secgate", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"username": "demo", "password": "fake-s1-password"}}
	for _, call := range []struct {
		id    string
		input map[string]any
	}{
		{"session.login", map[string]any{}},
		{"policy.list", map[string]any{}},
		{"address_group.replace", map[string]any{"groups": []any{map[string]any{"name": "fixture-group", "oldname": "fixture-group", "include": []any{}, "exclude": []any{}}}}},
		{"policy.replace", map[string]any{"policies": []any{map[string]any{"name": "fixture-policy", "state": "enable"}}}},
		{"policy.move", map[string]any{"moves": []any{map[string]any{"name": "fixture-policy", "direct": "top", "dst_name": ""}}}},
		{"deny_list.list", map[string]any{}},
		{"session.logout", map[string]any{}},
	} {
		_, err := engine.Invoke(context.Background(), device, call.id, call.input)
		require.NoError(t, err, call.id)
	}
}
