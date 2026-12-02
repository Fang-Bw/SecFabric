package netbox

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestNetBoxOfflineContracts(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/cmdb/netbox-v4")
	require.Empty(t, report.Errors, report.String())
	result := pkgtest.Run(context.Background(), p, "")
	require.NotEmpty(t, result.Cases)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
	}
}
