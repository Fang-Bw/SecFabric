package mock_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestB1PlatformPackageContracts(t *testing.T) {
	for _, tc := range []struct {
		name       string
		operations int
	}{
		{"misp-misp", 6}, {"filigran-opencti", 6}, {"crowdsec-security-engine", 7}, {"thehive-cortex", 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages/intel", tc.name))
			require.Empty(t, report.Errors, report.String())
			require.GreaterOrEqual(t, len(p.Operations), tc.operations)
			require.GreaterOrEqual(t, len(p.Interfaces), tc.operations)
			for _, in := range p.Interfaces {
				require.Equal(t, "confirmed", in.Status)
			}
			result := pkgtest.Run(context.Background(), p, "")
			require.GreaterOrEqual(t, len(result.Cases), tc.operations+2)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}
