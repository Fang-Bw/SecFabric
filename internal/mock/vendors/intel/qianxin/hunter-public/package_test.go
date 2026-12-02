package mockvendor

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestProtocolContract(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/qianxin-hunter-public")
	require.Empty(t, report.Errors, report.String())
	require.GreaterOrEqual(t, len(p.Operations), 3)
	require.Len(t, p.Interfaces, len(p.Operations))
	require.True(t, p.IsHidden("batch.upload"), "multipart branch stays hidden")
	for _, entry := range p.Interfaces {
		require.Equal(t, "confirmed", entry.Status)
		require.NotEmpty(t, entry.Note)
	}
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 3)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
	}
}
