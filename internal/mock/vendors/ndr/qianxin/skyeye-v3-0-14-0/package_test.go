package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"testing"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestNativeProtocolAndGoldenRows(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/qianxin-skyeye-v3-0-14-0")
	require.Empty(t, report.Errors, report.String())
	require.GreaterOrEqual(t, len(p.Operations), 4)
	require.NotEmpty(t, p.Datasets)
	for _, i := range p.Interfaces {
		require.Equal(t, "confirmed", i.Status)
		require.NotEmpty(t, i.Note)
	}
	r := pkgtest.Run(context.Background(), p, "")
	for _, c := range r.Cases {
		if c.Status != "PASS" {
			t.Errorf("%s: %s", c.Name, c.Message)
		}
	}
	require.True(t, r.Success)
}
