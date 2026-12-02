package veops

import (
	"context"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"testing"
)

const packagePath = "../../../../../packages/cmdb/veops-cmdb-v2"

func TestPackageOfflineContracts(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 12)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, c.Name+": "+c.Message)
	}
}
