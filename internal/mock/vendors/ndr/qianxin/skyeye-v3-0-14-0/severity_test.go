package mockvendor

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestSkyEyeSeverityPreservesAlerts(t *testing.T) {
	for _, name := range []string{"qianxin-skyeye-v3-0-14-0", "qianxin-skyeye-v4-0-14-0-sp2"} {
		t.Run(name, func(t *testing.T) {
			checkSeverityCases(t, name)
		})
	}
}

func checkSeverityCases(t *testing.T, name string) {
	t.Helper()
	p, report := pkgspec.Load("../../../../../../packages/ndr/" + name)
	require.Empty(t, report.Errors, report.String())
	for _, state := range []string{"high", "unknown", "missing", "null"} {
		t.Run(state, func(t *testing.T) {
			result := pkgtest.Run(context.Background(), p, "R28b alert-detections "+state+" severity preserves alert")
			require.True(t, result.Success, "%+v", result.Cases)
		})
	}
}
