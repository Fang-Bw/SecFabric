package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestProtocolContract(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/chaitin-cloudatlas")
	require.Empty(t, report.Errors, report.String())
	require.GreaterOrEqual(t, len(p.Operations), 52)
	require.Len(t, p.Interfaces, len(p.Operations))
	for _, entry := range p.Interfaces {
		require.Equal(t, "confirmed", entry.Status)
		require.NotEmpty(t, entry.Note)
	}
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 52)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
	}
}

func TestDetailAndOptionsBranchesHaveNativeOperations(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/chaitin-cloudatlas")
	require.Empty(t, report.Errors)
	for _, id := range []string{"list.products.detail", "list.kbvulns.products", "list.monitoring.rules.detail", "list.task.schedules.detail", "list.task.instances.detail", "list.spaces.detail", "list.tags.options", "list.business.units.options"} {
		_, ok := p.Operation(id)
		require.True(t, ok, id)
	}
}
