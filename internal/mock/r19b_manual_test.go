package mock_test

import (
	"context"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"testing"
)

// These cases derive their wire and response expectations from R18 manual facts.
func TestR19bManualContracts(t *testing.T) {
	for _, path := range []string{"firewall/hillstone-fw-v5-5-r4", "identity/sangfor-atrust-v3", "siem/prometheus-prometheus-v3-0-1"} {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load("../../packages/" + path)
			require.Empty(t, report.Errors, report.String())
			result := pkgtest.Run(context.Background(), p, "")
			for _, c := range result.Cases {
				t.Run(c.Name, func(t *testing.T) { require.Equal(t, "PASS", c.Status, c.Message) })
			}
		})
	}
}
