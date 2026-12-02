package capability

import (
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/schema"
	"github.com/stretchr/testify/require"
)

func TestR20ConfigurationReadonlyContracts(t *testing.T) {
	for _, tc := range []struct {
		id, valid, invalid string
		fields             []string
	}{
		{
			"network.nat.read",
			`{"items":[{"id":"/Common/nat","name":"nat","nat_type":"static","enabled":true,"orig_src":["192.0.2.10"],"orig_dst":["198.51.100.10"],"orig_service":"tcp/443","xlate_src":"198.51.100.20","xlate_dst":"192.0.2.20","xlate_port":"8443","zones":["external"],"raw":{}}]}`,
			`{"items":[{"orig_src":"192.0.2.10"}]}`,
			[]string{"id", "name", "nat_type", "enabled", "orig_src", "orig_dst", "orig_service", "xlate_src", "xlate_dst", "xlate_port", "zones", "raw"},
		},
		{
			"lb.virtual_server.read",
			`{"items":[{"id":"/Common/web","name":"web","vs_address":"192.0.2.10","vs_port":"443","protocol":"tcp","enabled":true,"pool":"/Common/web-pool","members":[{"address":"192.0.2.20","port":"8443","state":"up"}],"snat":"/Common/snat-pool","raw":{}}]}`,
			`{"items":[{"members":[{"port":8443}]}]}`,
			[]string{"id", "name", "vs_address", "vs_port", "protocol", "enabled", "pool", "members", "snat", "raw"},
		},
		{
			"lb.gslb.read",
			`{"items":[{"domain":"web.example","record_type":"a","pools":[{"name":"/Common/global-web","members":[{"server":"/Common/server","vs_address":"192.0.2.10","vs_port":"443"}]}],"raw":{}}]}`,
			`{"items":[{"pools":[{"members":[{"vs_port":443}]}]}]}`,
			[]string{"domain", "record_type", "pools", "raw"},
		},
	} {
		t.Run(tc.id, func(t *testing.T) {
			d, ok := Lookup(tc.id)
			require.True(t, ok)
			require.Equal(t, "readonly", d.Kind)
			require.Equal(t, "L0", d.Risk)
			assertFieldTitles(t, d.Input)
			assertFieldTitles(t, d.Output)
			item := outputItem(t, d)
			for _, field := range tc.fields {
				require.Contains(t, item["properties"], field)
			}
			require.Empty(t, item["required"], "new output fields are optional")
			validateOutputJSON(t, d, tc.valid, true)
			validateOutputJSON(t, d, `{"items":[{}]}`, true)
			validateOutputJSON(t, d, tc.invalid, false)
			validateOutputJSON(t, d, `{}`, false)
		})
	}
}

func TestR20ExistingConfigurationContractsRemainAdditive(t *testing.T) {
	for _, tc := range []struct {
		id, legacy, extended, invalid string
		fields                        []string
	}{
		{
			"network.policy.read",
			`{"items":[{"id":"old-rule","action":"vendor-specific-action","raw":{}}]}`,
			`{"items":[{"id":"rule","seq":1,"src_zones":["internal"],"dst_zones":["external"],"hit_count":4,"description":"Web access","raw":{}}]}`,
			`{"items":[{"id":"rule","seq":1.5,"raw":{}}]}`,
			[]string{"id", "name", "enabled", "action", "sources", "destinations", "services", "raw", "seq", "src_zones", "dst_zones", "hit_count", "description"},
		},
		{
			"waf.site.read",
			`{"items":[{"id":"old-site","raw":{}}]}`,
			`{"items":[{"id":"site","listen":["192.0.2.10:443"],"upstreams":["192.0.2.20:8443"],"protocols":["https"],"raw":{}}]}`,
			`{"items":[{"id":"site","listen":"192.0.2.10:443","raw":{}}]}`,
			[]string{"id", "name", "domains", "enabled", "raw", "listen", "upstreams", "protocols"},
		},
	} {
		t.Run(tc.id, func(t *testing.T) {
			d, ok := Lookup(tc.id)
			require.True(t, ok)
			item := outputItem(t, d)
			require.Equal(t, []any{"id", "raw"}, item["required"])
			for _, field := range tc.fields {
				require.Contains(t, item["properties"], field)
			}
			validateOutputJSON(t, d, tc.legacy, true)
			validateOutputJSON(t, d, tc.extended, true)
			validateOutputJSON(t, d, tc.invalid, false)
		})
	}
	d, _ := Lookup("network.policy.read")
	action := outputItem(t, d)["properties"].(map[string]any)["action"].(map[string]any)
	for _, value := range []string{"allow", "deny", "drop", "reject", "other"} {
		require.Contains(t, action["description"], value)
	}
}

func outputItem(t *testing.T, d Definition) map[string]any {
	t.Helper()
	return d.Output["properties"].(map[string]any)["items"].(map[string]any)["items"].(map[string]any)
}

func validateOutputJSON(t *testing.T, d Definition, text string, valid bool) {
	t.Helper()
	compiled, err := schema.Compile(d.Output)
	require.NoError(t, err)
	var value any
	require.NoError(t, json.Unmarshal([]byte(text), &value))
	err = compiled.Validate(value)
	if valid {
		require.NoError(t, err)
	} else {
		require.Error(t, err)
	}
}
