package dbappsecurity

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"

	"github.com/stretchr/testify/require"
)

func TestNativePackageEvidence(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/waf/dbappsecurity-mingyu-waf")
	require.Empty(t, report.Errors, report.String())
	require.GreaterOrEqual(t, len(p.Operations), 9)
	require.Equal(t, "native", p.Metadata.Source.Kind)
	require.NotContains(t, p.Catalog.Tags, "需求清单")
	for _, op := range p.Operations {
		require.Contains(t, op.SourceRef, "octobus@fe5f59b:services/")
	}
	for _, item := range p.Interfaces {
		require.Equal(t, "confirmed", item.Status)
		require.NotEmpty(t, item.Note)
	}
	cases := pkgtest.Run(context.Background(), p, "")
	require.NotEmpty(t, cases.Cases)
	for _, c := range cases.Cases {
		require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
	}
}
