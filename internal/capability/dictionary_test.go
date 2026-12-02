package capability

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDictionary(t *testing.T) {
	all := List()
	for _, id := range []string{
		"allowlist.read", "blocklist.read", "device.health", "device.status.read", "endpoint.scan",
		"host.isolate", "host.isolation.read", "host.release", "identity.session.kickout",
		"network.address_group.add_member", "network.address_group.read", "network.address_group.remove_member",
		"network.block_domain", "network.block_ip", "network.policy.read", "network.session.block",
		"network.unblock_domain", "network.unblock_ip", "waf.rule.read", "waf.site.read",
	} {
		_, ok := Lookup(id)
		require.True(t, ok, "historical capability %s remains supported", id)
	}
	for _, c := range all {
		found, ok := Lookup(c.ID)
		require.True(t, ok)
		require.Equal(t, c, found)
		require.NotEmpty(t, c.Title["en"])
		require.NotEmpty(t, c.Title["zh"])
		require.Equal(t, "object", c.Input["type"])
		require.Equal(t, "object", c.Output["type"])
	}
	_, ok := Lookup("unknown")
	require.False(t, ok)
	c, _ := Lookup("network.block_ip")
	require.Equal(t, "L1", c.Risk)
	require.Equal(t, "mutation", c.Kind)
}

func TestDictionaryFieldTitlesAndDeclarationOrderSurviveJSON(t *testing.T) {
	for _, def := range List() {
		assertFieldTitles(t, def.Input)
		assertFieldTitles(t, def.Output)
	}
	def, ok := Lookup("blocklist.read")
	require.True(t, ok)
	encoded, err := json.Marshal(def)
	require.NoError(t, err)
	var wire Definition
	require.NoError(t, json.Unmarshal(encoded, &wire))
	item := wire.Output["properties"].(map[string]any)["items"].(map[string]any)["items"].(map[string]any)
	require.Equal(t, []any{"target", "kind", "expiresAt", "source", "raw"}, item["x-sf-order"])
}
func assertFieldTitles(t *testing.T, schema map[string]any) {
	t.Helper()
	props, _ := schema["properties"].(map[string]any)
	for name, value := range props {
		field := value.(map[string]any)
		title, _ := field["x-sf-title"].(map[string]any)
		require.NotEmpty(t, title["en"], name)
		require.NotEmpty(t, title["zh"], name)
		assertFieldTitles(t, field)
	}
	if item, ok := schema["items"].(map[string]any); ok {
		assertFieldTitles(t, item)
	}
}

func TestResolveAlwaysPrefersBuiltinDefinition(t *testing.T) {
	builtin, ok := Lookup("network.block_ip")
	require.True(t, ok)
	forged := builtin
	forged.Kind = "readonly"
	forged.Risk = "L0"
	resolved, ok := Resolve(builtin.ID, []Definition{forged})
	require.True(t, ok)
	require.Equal(t, "mutation", resolved.Kind)
	require.Equal(t, "L1", resolved.Risk)
}

func TestResolveMissingDefinitionsNeverProducesZeroValue(t *testing.T) {
	_, found := Resolve("", []Definition{{}})
	require.False(t, found)
}
