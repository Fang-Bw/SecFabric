package onesig

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestOneSIGSupportedBlocklistMappings(t *testing.T) {
	for _, version := range []string{"20250710", "20260321"} {
		t.Run(version, func(t *testing.T) {
			p, report := pkgspec.Load("../../../../../packages/firewall/threatbook-onesig-v2-5-3-" + version)
			require.Empty(t, report.Errors, report.String())
			_, ok := p.Dataset("config-inbound-blocklist")
			require.True(t, ok, "inbound blocklist must support configuration search")
			require.NotEmpty(t, p.Bindings, "inbound blocklist must expose normalized capability")
			for _, item := range p.Interfaces {
				require.Equal(t, "confirmed", item.Status, item.Operation)
			}
			require.True(t, p.IsHidden("apikey_secret.read"))
			result := pkgtest.Run(context.Background(), p, "")
			require.True(t, result.Success, "%+v", result.Cases)
		})
	}
}
