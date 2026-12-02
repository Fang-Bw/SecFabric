package mock_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// These counts are the HTTP primitives required by the pinned B3 service inventory.
var b3NativePackages = map[string]int{
	"apt-sandbox/das-apt":              2,
	"ids-ips/nsfocus-ids-v5-6-r10-f02": 1,
	"ids-ips/nsfocus-nips-v5-6-r11":    5,
	"ids-ips/nsfocus-ads-v4-5-r90-f06": 2,
	"ids-ips/dptech-umc-ads-v5-3-29":   4,
	"ids-ips/venus-ips-v6079":          45,
	"ids-ips/venus-ads-v3-6":           2,
	"apt-sandbox/venus-tar":            12,
	"ndr/qianxin-skyeye-v3-0-14-0":     4,
	"ndr/qianxin-tianyan-platform":     9,
	"edr/qihoo-epp-v10-0-0-08331":      7,
	"edr/topsec-edr":                   6,
	"siem/tophant-xsiem":               6,
	"hids/qianxin-cloudlock-v8-0-8":    1,
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestB3NativePackageEvidence(t *testing.T) {
	for name, count := range b3NativePackages {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", name))
			require.Empty(t, report.Errors, report.String())
			require.GreaterOrEqual(t, len(p.Operations), count)
			require.Contains(t, p.Catalog.Sources, "octobus")
			require.GreaterOrEqual(t, len(p.Interfaces), count)
			for _, op := range p.Operations {
				require.True(t, strings.HasPrefix(op.SourceRef, "octobus@fe5f59b:services/"), op.ID)
			}
			for _, entry := range p.Interfaces {
				require.Equal(t, "confirmed", entry.Status)
				require.NotEmpty(t, entry.Note)
			}
			result := pkgtest.Run(context.Background(), p, "")
			require.NotEmpty(t, result.Cases)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

func TestB3MockRegistrationMatchesNativePackages(t *testing.T) {
	for name := range b3NativePackages {
		p, report := pkgspec.Load(filepath.Join("../../packages", name))
		require.Empty(t, report.Errors, report.String())
		h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 17, Credential: "fake-b3-registry-key"})
		require.NoError(t, err, name)
		require.NotNil(t, h)
	}
}
