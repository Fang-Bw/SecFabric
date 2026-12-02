package pkgspec_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// These literals are independently derived from the fixed interface evidence.
// Missing mappings, collapsed address ranges and invented fields must be visible.
func TestR20ExistingConfigMappings(t *testing.T) {
	cases := []struct{ path, dataset, subtype, raw, want string }{
		{"firewall/sangfor-af-v8-0-48", "config-policy", "policy", `{"name":"web","enable":true,"srcZones":["outside"],"dstZones":["inside"]}`, `{"src_zones":["outside"],"dst_zones":["inside"]}`},
		{"firewall/sangfor-af-v8-0-85", "config-policy", "policy", `{"name":"web","enable":false,"srcZones":["outside"],"dstZones":["inside"]}`, `{"src_zones":["outside"],"dst_zones":["inside"]}`},
		{"firewall/sangfor-af-v8-0-95", "config-policy", "policy", `{"name":"web","enable":true,"srcZones":["outside"],"dstZones":["inside"]}`, `{"src_zones":["outside"],"dst_zones":["inside"]}`},
		{"firewall/sangfor-af-v8-0-48", "config-address-group", "address_group", `{"name":"clients","ipRanges":[{"start":"192.0.2.2","end":"192.0.2.9"},{"start":"198.51.100.0","bits":24}],"domains":["example.test"],"refIpGroup":["nested"]}`, `{"members":["192.0.2.2-192.0.2.9","198.51.100.0/24","example.test","nested"]}`},
		{"firewall/sangfor-af-v8-0-85", "config-address-group", "address_group", `{"name":"clients","ipRanges":[{"start":"192.0.2.2","end":"192.0.2.2"}]}`, `{"members":["192.0.2.2"]}`},
		{"firewall/sangfor-af-v8-0-95", "config-address-group", "address_group", `{"name":"clients","ipRanges":[{"start":"192.0.2.0","bits":24}]}`, `{"members":["192.0.2.0/24"]}`},
		{"firewall/dptech-fw-v4-6-10", "config-policy", "policy", `{"name":"web","enabled":"1","action":"deny","sourceIpObjects":"clients,partners"}`, `{"rule_action":"deny","src_addrs":["clients","partners"]}`},
		{"firewall/dptech-fw-v4-6-10", "config-address-group", "address_group", `{"name":"clients","ip":"192.0.2.0/24,198.51.100.7/32"}`, `{"members":["192.0.2.0/24","198.51.100.7/32"]}`},
		{"firewall/h3c-secpath", "config-policy", "policy", `{"items":[]}`, `{}`},
		{"firewall/h3c-secpath", "config-objects", "address_group", `{"items":[]}`, `{}`},
		{"firewall/h3c-secpath", "config-nat", "nat", `{"items":[]}`, `{"nat_type":"static"}`},
		{"firewall/qianxin-secgate3600-v3-6-6-0", "config-policy", "policy", `{"name":"web","state":"enable","action":"permit","src_zone":"outside","dst_zone":"inside"}`, `{"rule_action":"allow","src_zones":["outside"],"dst_zones":["inside"]}`},
		{"firewall/hillstone-fw-v5-5-r6", "config-address-group", "address_group", `{"name":"clients","ip":[{"ip_addr":"192.0.2.0","netmask":"24","flag":0}]}`, `{"members":["192.0.2.0/24"]}`},
		{"firewall/hillstone-fw-v5-5-r10", "config-address-group", "address_group", `{"name":"clients","ip":[{"ip_addr":"192.0.2.2","netmask":"255.255.255.255","flag":0}]}`, `{"members":["192.0.2.2/255.255.255.255"]}`},
		{"firewall/fortinet-fw", "config-address-group", "address_group", `{"name":"clients","member":[{"name":"network-a"},{"name":"network-b"}]}`, `{"members":["network-a","network-b"]}`},
		{"waf/imperva-waf-gateway-v13-6-90", "config-ip-group", "address_group", `{"entries":[{"type":"single","ipAddressFrom":"192.0.2.2","ipAddressTo":"192.0.2.2","networkAddress":null,"cidrMask":null},{"type":"single","networkAddress":"2001:db8::1","cidrMask":128}]}`, `{"members":["192.0.2.2","2001:db8::1/128"]}`},
		{"waf/chaitin-safeline-v1-0-0", "config-address-group", "address_group", `{"id":"7","name":"clients","original":["192.0.2.2","198.51.100.0/24"],"cidrs":["192.0.2.2/32","198.51.100.0/24"]}`, `{"members":["192.0.2.2","198.51.100.0/24"]}`},
		{"waf/f5-awaf", "config-policy", "policy", `{"id":"7","name":"monitor","active":false,"enforcementMode":"transparent"}`, `{"enabled":false}`},
		{"waf/hillstone-waf-v5-5-r12", "config-policy", "policy", `{"policy":"web"}`, `{"object_name":"web"}`},
		{"waf/hillstone-waf-v5-5-r12", "config-access-policy", "policy", `{"policy":"access"}`, `{"object_name":"access"}`},
		{"waf/hillstone-waf-v5-5-r12", "config-site", "waf_site", `{"id":"7","name":"web"}`, `{"object_id":"7","object_name":"web"}`},
		{"waf/nsfocus-waf-v6-0-7", "config-policy", "policy", `{"id":"7","name":"web","index":"12","action":"2","enabled":"true","iptables":[{"src":{"iplist":[{"ip":"192.0.2.0","mask":"255.255.255.0"}]},"dst":{"iplist":[{"ip":"198.51.100.2","mask":"255.255.255.255"}]}}]}`, `{"rule_seq":12,"rule_action":"deny","enabled":true,"src_addrs":["192.0.2.0/255.255.255.0"],"dst_addrs":["198.51.100.2/255.255.255.255"]}`},
		{"waf/dbappsecurity-mingyu-waf", "config-site", "waf_site", `{"_pk":"7","name":"web","type":"reverse","enable":false}`, `{"enabled":false}`},
		{"gateway/api7-enterprise-v3-10-2", "config-global_rules", "policy", `{"id":"7","plugins":{"unproven-setting":true}}`, `{"object_id":"7"}`},
	}
	for _, tc := range cases {
		t.Run(tc.path+"/"+tc.dataset, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", tc.path))
			require.Empty(t, report.Errors)
			d, ok := p.Dataset(tc.dataset)
			require.True(t, ok)
			require.Equal(t, []string{tc.subtype}, d.DataTypes)
			var raw, want map[string]any
			require.NoError(t, json.Unmarshal([]byte(tc.raw), &raw))
			require.NoError(t, json.Unmarshal([]byte(tc.want), &want))
			now := time.Date(2026, 10, 18, 0, 0, 0, 0, time.UTC)
			row, err := d.Normalize(expr.WithNow(context.Background(), now), raw)
			require.NoError(t, err)
			require.Equal(t, tc.subtype, row["data_type"])
			require.Equal(t, tc.subtype, row["config_type"])
			kind, ok := p.DataKind("config")
			require.True(t, ok)
			require.True(t, filter.Match(filter.Node{Field: "data_type", Op: "eq", Value: tc.subtype}, row, kind.FieldMap()))
			require.False(t, filter.Match(filter.Node{Field: "data_type", Op: "eq", Value: "object"}, row, kind.FieldMap()))
			b, err := json.Marshal(row["attributes"])
			require.NoError(t, err)
			require.JSONEq(t, tc.raw, string(b))
			require.Equal(t, now.Format(time.RFC3339), row["event_time"])
			for field, value := range want {
				actual, err := json.Marshal(row[field])
				require.NoError(t, err)
				expected, err := json.Marshal(value)
				require.NoError(t, err)
				require.JSONEq(t, string(expected), string(actual), field)
			}
			for _, field := range []string{"rule_action", "members", "xlate_src", "xlate_dst", "domains", "backend_addrs", "hit_count", "services"} {
				if _, exists := want[field]; !exists {
					require.NotContains(t, row, field, "do not invent unproven field %s", field)
				}
			}
		})
	}
}

func TestR20ExistingConfigOfflineCases(t *testing.T) {
	paths := []string{"firewall/sangfor-af-v8-0-48", "firewall/sangfor-af-v8-0-85", "firewall/sangfor-af-v8-0-95", "firewall/dptech-fw-v4-6-10", "firewall/h3c-secpath", "firewall/qianxin-secgate3600-v3-6-6-0", "firewall/hillstone-fw-v5-5-r6", "firewall/hillstone-fw-v5-5-r10", "firewall/fortinet-fw", "waf/imperva-waf-gateway-v13-6-90", "waf/chaitin-safeline-v1-0-0", "waf/f5-awaf", "waf/hillstone-waf-v5-5-r12", "waf/nsfocus-waf-v6-0-7", "waf/dbappsecurity-mingyu-waf", "gateway/api7-enterprise-v3-10-2"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors)
			result := pkgtest.Run(context.Background(), p, "")
			t.Logf("%d offline cases", len(result.Cases))
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}
