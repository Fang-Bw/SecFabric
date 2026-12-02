package pkgtest

import (
	"context"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestR13iNVDOptionalAPIKeyOffline(t *testing.T) {
	p, report := pkgspec.Load("../../packages/intel/nist-nvd-v2")
	require.Empty(t, report.Errors, report.String())
	count := 0
	for _, c := range p.Cases {
		if !strings.HasPrefix(c.Name, "cve.") || !strings.Contains(c.Name, " API key ") {
			continue
		}
		count++
		t.Run(c.Name, func(t *testing.T) {
			result := Run(context.Background(), p, c.Name)
			require.True(t, result.Success, "%+v", result.Cases)
		})
	}
	require.Equal(t, 6, count)
}
