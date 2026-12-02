package capability

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestReadonlyResponseAndDeviceStatusContracts(t *testing.T) {
	for _, id := range []string{"device.status.read", "allowlist.read", "network.address_group.read", "network.policy.read", "waf.site.read", "waf.rule.read", "host.isolation.read"} {
		d, ok := Lookup(id)
		require.True(t, ok, id)
		require.Equal(t, "readonly", d.Kind)
		require.Equal(t, "L0", d.Risk)
		assertFieldTitles(t, d.Input)
		assertFieldTitles(t, d.Output)
		require.NotNil(t, d.Output["x-sf-order"])
		if id != "device.status.read" {
			require.Contains(t, d.Output["properties"], "items")
		}
	}
	d, _ := Lookup("device.status.read")
	p := d.Output["properties"].(map[string]any)
	for _, key := range []string{"cpu", "memory", "disk", "sessions", "uptime", "version", "license", "ha", "interfaces"} {
		require.Contains(t, p, key)
	}
}
