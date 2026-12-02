package itop

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

const packagePath = "../../../../../packages/cmdb/itop-cmdb-v3"

func TestPackageOfflineContracts(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 8)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, c.Name+": "+c.Message)
	}
}
