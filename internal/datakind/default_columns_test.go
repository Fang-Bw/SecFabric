package datakind

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestOrderedDefaultColumns(t *testing.T) {
	want := map[string][]string{
		"event": {"event_time", "host_ip", "host_name", "pname", "ppname", "cmdline", "euser", "source_device"},
		"alert": {"event_time", "severity", "alert_name", "host_ip", "src_ip", "dst_ip", "domain", "source_device"},
		"intel": {"ioc_value", "data_type", "reputation", "confidence", "tags", "intel_source", "last_seen", "source_device"},
	}
	for key, columns := range want {
		k, ok := Lookup(key)
		require.True(t, ok)
		require.Equal(t, columns, k.Columns())
		require.NoError(t, Validate(k))
		k.DefaultColumns = []string{"unknown"}
		require.ErrorContains(t, Validate(k), "default column")
		k.DefaultColumns = []string{columns[0], columns[0]}
		require.ErrorContains(t, Validate(k), "default column")
	}
	k := Kind{Fields: []Field{{Key: "second", DefaultColumn: true}, {Key: "hidden"}, {Key: "first", DefaultColumn: true}}}
	require.Equal(t, []string{"second", "first"}, k.Columns(), "legacy field flags remain supported")
	k.DefaultColumns = []string{"first", "second"}
	require.Equal(t, []string{"first", "second"}, k.Columns())
}

func TestIntelReputationLabels(t *testing.T) {
	k, ok := Lookup("intel")
	require.True(t, ok)
	reputation := k.FieldMap()["reputation"]
	require.Len(t, reputation.Enum, 3)
	for _, value := range reputation.Enum {
		require.NotEmpty(t, value.Title["zh"])
		require.NotEmpty(t, value.Title["en"])
	}
}

func TestSubtypeDefaultColumnsValidation(t *testing.T) {
	const definition = `{"key":"example","title":{"zh":"例","en":"Example"},"data_types":[{"key":"audit","title":{"zh":"审计","en":"Audit"},"default_columns":["operator"]},{"key":"process","title":{"zh":"进程","en":"Process"}}],"fields":[{"key":"operator","title":{"zh":"操作人","en":"Operator"},"type":"STRING","tier":"core","data_types":["audit"]},{"key":"pname","title":{"zh":"进程","en":"Process"},"type":"STRING","tier":"core","data_types":["process"]}]}`
	for _, tc := range []struct {
		name, columns string
		invalid       bool
	}{
		{"valid", `["operator"]`, false},
		{"missing field", `["unknown"]`, true},
		{"duplicate", `["operator","operator"]`, true},
		{"other subtype field", `["pname"]`, true},
		{"explicit empty", `[]`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var k Kind
			require.NoError(t, yaml.UnmarshalStrict([]byte(strings.Replace(definition, `["operator"]`, tc.columns, 1)), &k))
			if tc.invalid {
				require.ErrorContains(t, Validate(k), "default column")
			} else {
				require.NoError(t, Validate(k))
			}
		})
	}
}

func TestDefaultColumnsPreserveExplicitEmptyOnWire(t *testing.T) {
	k := Kind{Key: "example", DefaultColumns: []string{}, DataTypes: []Subtype{{Key: "audit", DefaultColumns: []string{}}, {Key: "process"}}}
	encoded, err := json.Marshal(k)
	require.NoError(t, err)
	var wire map[string]any
	require.NoError(t, json.Unmarshal(encoded, &wire))
	require.Equal(t, []any{}, wire["default_columns"])
	subtypes := wire["data_types"].([]any)
	require.Equal(t, []any{}, subtypes[0].(map[string]any)["default_columns"])
	require.NotContains(t, subtypes[1].(map[string]any), "default_columns")
}

func TestSubtypeColumnFallbackAndIsolation(t *testing.T) {
	k := Kind{Fields: []Field{
		{Key: "time", DefaultColumn: true},
		{Key: "process", DefaultColumn: true, DataTypes: []string{"process"}},
		{Key: "operator", DefaultColumn: true, DataTypes: []string{"audit"}},
	}, DataTypes: []Subtype{{Key: "audit", DefaultColumns: []string{"operator", "time"}}, {Key: "process"}}}
	for _, tc := range []struct {
		name           string
		types, columns []string
	}{
		{"subtype precedes flags", []string{"audit"}, []string{"operator", "time"}},
		{"flags respect selected subtype", []string{"process"}, []string{"time", "process"}},
		{"mixed flags", []string{"audit", "process"}, []string{"time", "process", "operator"}},
		{"all flags", nil, []string{"time", "process", "operator"}},
	} {
		t.Run(tc.name, func(t *testing.T) { require.Equal(t, tc.columns, k.Columns(tc.types...)) })
	}
	k.DefaultColumns = []string{"time"}
	require.Equal(t, []string{"time"}, k.Columns("process"))
	require.Equal(t, []string{"operator", "time"}, k.Columns("audit"))
	k.DataTypes[0].DefaultColumns = []string{}
	require.Empty(t, k.Columns("audit"), "explicit empty defaults do not fall back")
	event, _ := Lookup("event")
	columns := event.Columns("audit")
	columns[0] = "changed"
	for i := range event.DataTypes {
		if len(event.DataTypes[i].DefaultColumns) > 0 {
			event.DataTypes[i].DefaultColumns[0] = "changed"
		}
		event.DataTypes[i].DefaultColumns = []string{"changed"}
	}
	original, _ := Lookup("event")
	require.Equal(t, []string{"event_time", "operator", "operator_ip", "action", "object", "result", "source_device"}, original.Columns("audit"))
}
