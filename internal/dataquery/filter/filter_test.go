package filter

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/stretchr/testify/require"
)

func fields() map[string]datakind.Field {
	k, _ := datakind.Lookup("event")
	f := k.FieldMap()
	f["online"] = datakind.Field{Key: "online", Type: "BOOL"}
	f["tags"] = datakind.Field{Key: "tags", Type: "ARRAY"}
	return f
}
func TestOperatorsAndMissing(t *testing.T) {
	tests := []struct {
		field, op     string
		value, actual any
		match         bool
	}{
		{"pname", "eq", "nginx", "nginx", true}, {"pname", "ne", "sh", "nginx", true}, {"pname", "in", []any{"sh", "nginx"}, "nginx", true}, {"pname", "not_in", []any{"sh"}, "nginx", true},
		{"pname", "contains", []any{"gin", "sh"}, "nginx", true}, {"pname", "not_contains", []any{"sh"}, "nginx", true}, {"pname", "startswith", "ng", "nginx", true}, {"pname", "endswith", "inx", "nginx", true},
		{"pname", "regexp", "^ng.*", "nginx", true}, {"pname", "not_regexp", "^sh$", "nginx", true}, {"pname", "exists", nil, "", true}, {"pname", "not_exists", nil, "", false}, {"pname", "is_empty", nil, "", true}, {"pname", "is_not_empty", nil, "nginx", true},
		{"pid", "eq", 2., 2., true}, {"pid", "ne", 1., 2., true}, {"pid", "gt", 1., 2., true}, {"pid", "gte", 2., 2., true}, {"pid", "lt", 3., 2., true}, {"pid", "lte", 2., 2., true}, {"pid", "in", []any{2.}, 2., true}, {"pid", "not_in", []any{1.}, 2., true}, {"pid", "between", []any{1., 3.}, 2., true}, {"pid", "not_between", []any{3., 4.}, 2., true}, {"pid", "exists", nil, 2., true}, {"pid", "not_exists", nil, 2., false},
		{"host_ip", "eq", "10.0.0.1", "10.0.0.1", true}, {"host_ip", "ne", "10.0.0.2", "10.0.0.1", true}, {"host_ip", "in", []any{"10.0.0.1"}, "10.0.0.1", true}, {"host_ip", "not_in", []any{"10.0.0.2"}, "10.0.0.1", true}, {"host_ip", "cidr", []any{"10.0.0.0/8"}, "10.0.0.1", true}, {"host_ip", "ip_range", []any{"10.0.0.1", "10.0.0.9"}, "10.0.0.2", true}, {"host_ip", "is_local", nil, "10.0.0.1", true}, {"host_ip", "is_public", nil, "10.0.0.1", false}, {"host_ip", "exists", nil, "10.0.0.1", true}, {"host_ip", "not_exists", nil, "10.0.0.1", false},
		{"event_time", "gt", "2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z", true}, {"event_time", "gte", "2026-01-02T00:00:00Z", "2026-01-02T00:00:00Z", true}, {"event_time", "lt", "2026-01-03T00:00:00Z", "2026-01-02T00:00:00Z", true}, {"event_time", "lte", "2026-01-02T00:00:00Z", "2026-01-02T00:00:00Z", true}, {"event_time", "between", []any{"2026-01-01T00:00:00Z", "2026-01-03T00:00:00Z"}, "2026-01-02T00:00:00Z", true},
		{"online", "eq", true, true, true}, {"online", "ne", false, true, true}, {"online", "exists", nil, false, true}, {"online", "not_exists", nil, false, false},
		{"tags", "array_has", "c2", []any{"c2", "attack"}, true}, {"tags", "array_has_any", []any{"c2", "x"}, []any{"c2"}, true}, {"tags", "array_has_all", []any{"c2", "attack"}, []any{"c2", "attack"}, true},
	}
	covered := map[string]bool{}
	for _, tc := range tests {
		t.Run(tc.field+"/"+tc.op, func(t *testing.T) {
			n := Node{Field: tc.field, Op: tc.op, Value: tc.value}
			require.NoError(t, Validate(n, fields()))
			compiled, err := Compile(n, fields())
			require.NoError(t, err)
			require.Equal(t, tc.match, compiled.Match(map[string]any{tc.field: tc.actual}))
			require.Equal(t, tc.match, Match(n, map[string]any{tc.field: tc.actual}, fields()))
			for _, row := range []map[string]any{{}, {tc.field: nil}} {
				require.Equal(t, tc.op == "not_exists" || tc.op == "is_empty", Match(n, row, fields()))
				require.Equal(t, Match(n, row, fields()), compiled.Match(row))
			}
			covered[fields()[tc.field].Type+"/"+tc.op] = true
		})
	}
	for _, typ := range []string{"STRING", "NUMBER", "IP", "TIME", "BOOL", "ARRAY"} {
		for _, op := range datakind.Operators(typ) {
			require.True(t, covered[typ+"/"+op], typ+"/"+op)
		}
	}
}
func TestValidationBoundaries(t *testing.T) {
	for _, n := range []Node{{Field: "missing", Op: "eq", Value: "x"}, {Field: "raw", Op: "eq", Value: "x"}, {Field: "pid", Op: "contains", Value: []any{"x"}}, {Field: "pid", Op: "eq", Value: "2"}, {Field: "pid", Op: "in", Value: 2}, {Field: "pid", Op: "between", Value: []any{1}}, {Field: "host_ip", Op: "cidr", Value: []any{"bad"}}, {Field: "host_ip", Op: "ip_range", Value: []any{"10.0.0.9", "10.0.0.1"}}, {Field: "pname", Op: "regexp", Value: "["}, {Field: "pname", Op: "regexp", Value: strings.Repeat("x", 257)}, {Logic: "not", Children: []Node{{Field: "pid", Op: "eq", Value: 1}}}, {Logic: "and", Field: "pid", Children: []Node{{Field: "pid", Op: "eq", Value: 1}}}} {
		require.Error(t, Validate(n, fields()), "%+v", n)
	}
	n := Node{Field: "pid", Op: "eq", Value: 1}
	for range 5 {
		n = Node{Logic: "and", Children: []Node{n}}
	}
	require.Error(t, Validate(n, fields()))
	leaves := make([]Node, 50)
	for i := range leaves {
		leaves[i] = Node{Field: "pid", Op: "eq", Value: 1}
	}
	require.NoError(t, Validate(Node{Logic: "and", Children: leaves}, fields()))
	require.ErrorContains(t, Validate(Node{Logic: "and", Children: append(leaves, leaves[0])}, fields()), "50 leaves")
	var parsed Node
	require.NoError(t, json.Unmarshal([]byte(`[{"field":"pid","op":"eq","value":1}]`), &parsed))
	require.Equal(t, "and", parsed.Logic)
}
func TestSearchRoundTripAndDiagnostics(t *testing.T) {
	for _, q := range []string{`host_ip=10.0.0.0/8 pname=ngin* pid>=2`, `pname="a b" euser IN (root, "test user")`, `pname!=sh curl`, `online=true`} {
		n, err := Parse(q, fields())
		require.NoError(t, err, q)
		back, ok := Text(n, fields())
		require.True(t, ok)
		n2, err := Parse(back, fields())
		require.NoError(t, err)
		require.Equal(t, n, n2)
	}
	for _, q := range []string{`unknown=x`, `pname>=2`, `pname="open`, `a | stats count`, `a OR b`, `pid=x`} {
		_, err := Parse(q, fields())
		require.Error(t, err)
		var d *Diagnostic
		require.ErrorAs(t, err, &d)
		require.GreaterOrEqual(t, d.Position, 0)
	}
	_, ok := Text(Node{Logic: "or", Children: []Node{{Field: "pid", Op: "eq", Value: 1}}}, fields())
	require.False(t, ok)
	n, err := Parse("needle", fields())
	require.NoError(t, err)
	require.True(t, Match(n, map[string]any{"pname": "a needle b"}, fields()))
	require.False(t, Match(n, map[string]any{"raw": map[string]any{"text": "needle"}}, fields()))
}
func TestTimeBounds(t *testing.T) {
	now := time.Date(2026, 10, 6, 10, 30, 0, 0, time.UTC)
	r, err := ResolveTime(TimeSpec{Earliest: "-7d@d", Latest: "now", TZ: "Asia/Shanghai"}, now, 0)
	require.NoError(t, err)
	require.Equal(t, "2026-09-28T16:00:00Z", r.From.Format(time.RFC3339))
	require.Equal(t, now, r.To)
	for _, s := range []TimeSpec{{Earliest: "now", Latest: "-1h"}, {Earliest: "-31d", Latest: "now"}, {Earliest: "-1h", Latest: "now", TZ: "invalid"}, {Earliest: "-1h@x", Latest: "now"}, {Earliest: "-999999999999d", Latest: "now"}} {
		_, err := ResolveTime(s, now, 0)
		require.Error(t, err)
	}
	r, err = ResolveTime(TimeSpec{Earliest: "2026-03-08T00:00:00-05:00", Latest: "2026-03-09T00:00:00-04:00", TZ: "America/New_York"}, now, 0)
	require.NoError(t, err)
	require.Equal(t, 23*time.Hour, r.To.Sub(r.From))
}
