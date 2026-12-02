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

var r13bPackages = map[string]int{
	"waf/hillstone-waf-v5-5-r12":   18,
	"waf/dbappsecurity-mingyu-waf": 9,
	"waf/nsfocus-waf-v6-0-7":       4,  // Optional policy-ID route is a separate primitive.
	"waf/f5-awaf":                  10, // Seven RPC methods share ten HTTP primitives.
	"hids/qingteng-hids-v3-4":      38,
	"hids/qingteng-hids-v5":        23,
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestR13bNativePackagesAndOfflineEvidence(t *testing.T) {
	for name, count := range r13bPackages {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", name))
			require.Empty(t, report.Errors, report.String())
			require.GreaterOrEqual(t, len(p.Operations), count)
			require.Contains(t, p.Catalog.Sources, "octobus")
			require.NotContains(t, p.Catalog.Tags, "需求清单")
			for _, op := range p.Operations {
				require.True(t, strings.Contains(op.SourceRef, "octobus@fe5f59b:services/") || strings.Contains(op.SourceRef, "qingteng-wanxiang-api@") || strings.Contains(op.SourceRef, "qingteng-shenrui-api@"), op.ID)
			}
			for _, entry := range p.Interfaces {
				require.Equal(t, "confirmed", entry.Status)
				require.NotEmpty(t, entry.Note)
			}
			_, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-r13b-password"})
			require.NoError(t, err)
			result := pkgtest.Run(context.Background(), p, "")
			require.NotEmpty(t, result.Cases)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}
