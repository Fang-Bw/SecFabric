package mock_test

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// These are contract limits, not blanket allowances for a vendor or capability.
var m1UnavailableProbes = []string{
	"das-gateway-v3", "nsfocus-ads-v4-5-r90-f06", "venus-ads-v3-6",
	"topsec-fw-2u", "topsec-fw-5u", "topsec-fw-v3-7-6", "huawei-usg6000e",
}

func TestM1MockCoverage(t *testing.T) {
	paths, err := filepath.Glob("../../packages/*/*/package.yaml")
	require.NoError(t, err)
	count := 0
	for _, manifest := range paths {
		p, report := pkgspec.Load(filepath.Dir(manifest))
		require.Empty(t, report.Errors, report.String())
		if !slices.Contains([]string{"sangfor", "venus", "nsfocus", "dbappsecurity", "qianxin", "topsec", "huawei", "ruijie"}, p.Catalog.Vendor.ID) || p.Catalog.Category == "cloud" {
			continue
		}
		count++
		t.Run(p.Metadata.Name, func(t *testing.T) {
			m1AuditPackage(t, p)
		})
	}
	require.Equal(t, 46, count, "all eight M1 vendors, excluding Huawei cloud products")
}

func m1AuditPackage(t *testing.T, p *pkgspec.Package) {
	t.Helper()
	result := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: p.Metadata.Name, Version: p.Metadata.Version}, p)
	for _, check := range result.Checks {
		t.Run(check.Kind+"/"+check.ID, func(t *testing.T) { m1AssertAuditCheck(t, p, check) })
	}
}

func m1AssertAuditCheck(t *testing.T, p *pkgspec.Package, check mockaudit.Check) {
	t.Helper()
	if check.Kind == "probe" && slices.Contains(m1UnavailableProbes, p.Metadata.Name) {
		require.Equal(t, "probe_unavailable", check.Reason)
		require.Zero(t, check.Requests, "write-only probe must not send a request")
		return
	}
	if check.Kind == "mutation" && m1Irreversible(p, check.ID) {
		require.Equal(t, "rollback_unavailable", check.Reason)
		require.Contains(t, check.Phases, mockaudit.Phase{Name: "execute", Status: "ok"})
		return
	}
	// The Mingyu mutation guard rejects every nonempty allowlist.
	// Its populated allowlist is exercised separately with that guard intact.
	if p.Metadata.Name == "dbappsecurity-mingyu-waf" && check.ID == "allowlist.read" {
		require.Equal(t, "empty_data", check.Reason)
		require.Positive(t, check.Requests)
		return
	}
	require.Equal(t, "ok", check.Status, "%s: %s (%s)", check.Reason, check.ErrorCode, check.Sample)
	require.Zero(t, check.MappingErrors)
	if check.Kind == "dataset" && (check.ID == "config-blacklist" && p.Metadata.Vendor == "sangfor" || p.Metadata.Name == "nsfocus-waf-v6-0-7") {
		require.GreaterOrEqual(t, check.Rows, 2)
	}
}

func TestM1HealthGoldenCases(t *testing.T) {
	for _, path := range []string{"apt-sandbox/venus-tar", "ids-ips/venus-ips-v6079", "waf/qiming-tianqing-waf", "firewall/ruijie-behavior-firewall-v2-3-2-t0"} {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors, report.String())
			result := pkgtest.Run(context.Background(), p, "M1 health schema")
			require.Len(t, result.Cases, 1)
			require.Equal(t, "PASS", result.Cases[0].Status, result.Cases[0].Message)
		})
	}
}

func TestM1OfflineCases(t *testing.T) {
	files, err := filepath.Glob("../../packages/*/*/tests/cases/00-m1-mock.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		path := filepath.Dir(filepath.Dir(filepath.Dir(file)))
		p, report := pkgspec.Load(path)
		require.Empty(t, report.Errors, report.String())
		t.Run(p.Metadata.Name, func(t *testing.T) { m1AssertOfflineCases(t, p) })
	}
}

func m1AssertOfflineCases(t *testing.T, p *pkgspec.Package) {
	t.Helper()
	for _, c := range p.Cases {
		if !strings.HasPrefix(c.Name, "M1 ") {
			continue
		}
		result := pkgtest.Run(context.Background(), p, c.Name)
		require.Len(t, result.Cases, 1)
		require.Equal(t, "PASS", result.Cases[0].Status, "%s: %s", c.Name, result.Cases[0].Message)
	}
}

func m1Irreversible(p *pkgspec.Package, id string) bool {
	for _, binding := range p.Bindings {
		if binding.Capability == id {
			return len(binding.Irreversible) > 0
		}
	}
	return false
}
