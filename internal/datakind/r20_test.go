package datakind

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR20ConfigurationSubtypeColumns(t *testing.T) {
	k, ok := Lookup("config")
	require.True(t, ok)
	require.Equal(t, "state", k.TimeSemantics)
	columns := map[string][]string{
		"policy":        {"object_name", "rule_seq", "rule_action", "src_addrs", "dst_addrs", "services", "enabled", "source_device"},
		"nat":           {"object_name", "nat_type", "dst_addrs", "xlate_dst", "xlate_port", "enabled", "source_device"},
		"address_group": {"object_name", "members", "summary", "source_device"},
		"load_balancer": {"object_name", "vs_address", "vs_port", "pool_name", "members", "enabled", "source_device"},
		"gslb":          {"object_name", "domains", "pool_name", "backend_addrs", "source_device"},
		"waf_site":      {"object_name", "domains", "backend_addrs", "enabled", "source_device"},
	}
	for subtype, want := range columns {
		t.Run(subtype, func(t *testing.T) {
			require.True(t, k.HasSubtype(subtype))
			require.Equal(t, want, k.Columns(subtype))
		})
	}
	require.NoError(t, Validate(k))
	for _, subtype := range k.DataTypes {
		require.Contains(t, k.FieldMap()["config_type"].Enum, EnumValue{Value: subtype.Key, Title: subtype.Title})
	}
}

func TestR20ConfigurationFieldScopesAndValues(t *testing.T) {
	k, ok := Lookup("config")
	require.True(t, ok)
	fields := k.FieldMap()
	for _, tc := range []struct {
		key, typ string
		subtypes []string
	}{
		{"rule_seq", "INT", []string{"policy", "nat"}},
		{"rule_action", "STRING", []string{"policy"}},
		{"src_zones", "ARRAY", []string{"policy", "nat"}},
		{"dst_zones", "ARRAY", []string{"policy", "nat"}},
		{"src_addrs", "ARRAY", []string{"policy", "nat"}},
		{"dst_addrs", "ARRAY", []string{"policy", "nat"}},
		{"services", "ARRAY", []string{"policy", "nat"}},
		{"hit_count", "INT", []string{"policy"}},
		{"nat_type", "STRING", []string{"nat"}},
		{"xlate_src", "STRING", []string{"nat"}},
		{"xlate_dst", "STRING", []string{"nat"}},
		{"xlate_port", "STRING", []string{"nat"}},
		{"members", "ARRAY", []string{"address_group", "load_balancer"}},
		{"vs_address", "STRING", []string{"load_balancer"}},
		{"vs_port", "STRING", []string{"load_balancer"}},
		{"pool_name", "STRING", []string{"load_balancer", "gslb"}},
		{"domains", "ARRAY", []string{"gslb", "waf_site"}},
		{"backend_addrs", "ARRAY", []string{"waf_site", "gslb"}},
	} {
		t.Run(tc.key, func(t *testing.T) {
			field, found := fields[tc.key]
			require.True(t, found)
			require.Equal(t, tc.typ, field.Type)
			require.ElementsMatch(t, tc.subtypes, field.DataTypes)
			require.NotEmpty(t, field.Title["zh"])
			require.NotEmpty(t, field.Title["en"])
			require.NotContains(t, k.FieldsFor("object"), field)
		})
	}
	require.ElementsMatch(t, []string{"allow", "deny", "drop", "reject", "other"}, enumStrings(fields["rule_action"]))
	require.ElementsMatch(t, []string{"dnat", "snat", "static", "pat"}, enumStrings(fields["nat_type"]))
}

func enumStrings(field Field) []string {
	values := []string{}
	for _, item := range field.Enum {
		values = append(values, item.Value.(string))
	}
	return values
}

func TestR20IntegerValuesAndOperators(t *testing.T) {
	for _, value := range []any{0, -1, int64(42), float64(42), json.Number("42")} {
		require.True(t, ValidValue("INT", value), "%T(%v)", value, value)
	}
	for _, value := range []any{0.5, json.Number("1.5"), "42", nil, true, math.Inf(1), math.NaN()} {
		require.False(t, ValidValue("INT", value), "%T(%v)", value, value)
	}
	require.Equal(t, []string{"eq", "ne", "gt", "gte", "lt", "lte", "in", "not_in", "between", "not_between", "exists", "not_exists"}, Operators("INT"))
}

func TestR20IntegerSafeRangeAndExactJSONValues(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
		valid bool
	}{
		{"positive limit", int64(9007199254740991), true},
		{"negative limit", int64(-9007199254740991), true},
		{"JSON positive limit", json.Number("9007199254740991"), true},
		{"JSON negative limit", json.Number("-9007199254740991"), true},
		{"integer decimal", json.Number("1.0"), true},
		{"integer exponent", json.Number("1e3"), true},
		{"zero with large exponent", json.Number("0e999999999999"), true},
		{"positive overflow", int64(9007199254740992), false},
		{"negative overflow", int64(-9007199254740992), false},
		{"float overflow", float64(9007199254740992), false},
		{"JSON overflow", json.Number("9007199254740992"), false},
		{"rounded large fraction", json.Number("9007199254740990.5"), false},
		{"rounded fraction beyond limit", json.Number("9007199254740991.1"), false},
		{"rounded fraction near one", json.Number("1.00000000000000001"), false},
		{"underflow is not zero", json.Number("1e-999999999999"), false},
		{"hex is not JSON", json.Number("0x1p0"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.valid, ValidValue("INT", tc.value))
		})
	}
}
