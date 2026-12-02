package ngsoc

import (
	"context"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestC2NGSOCPackage(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/siem/qianxin-ngsoc-v4-15-1")
	require.Empty(t, report.Errors, report.String())
	packagehistory.RequireCurrent(t, p.Metadata.Name, p.Metadata.Version, p.Digest, "1.0.7")
	require.GreaterOrEqual(t, len(p.Operations), 35)
	result := pkgtest.Run(context.Background(), p, "")
	require.NotEmpty(t, result.Cases)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
	}
}
