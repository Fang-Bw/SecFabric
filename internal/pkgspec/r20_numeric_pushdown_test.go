package pkgspec

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/stretchr/testify/require"
)

func TestR20StructuredNumericFilterPushdown(t *testing.T) {
	for _, tc := range []struct {
		name, field, op, value, arithmetic, want string
	}{
		{"number equal", "x-secfabric.score", "eq", "2.5", "q.value + 0.5", `{"value":2.5,"calculated":3}`},
		{"number list", "x-secfabric.score", "in", "[1.25,2.5]", "q.value.map(v,v + 0.5)", `{"value":[1.25,2.5],"calculated":[1.75,3]}`},
		{"number range", "x-secfabric.score", "between", "[1.25,2.5]", "q.value[1] - q.value[0]", `{"value":[1.25,2.5],"calculated":1.25}`},
		{"integer equal", "rule_seq", "eq", "9007199254740991", "q.value - 1.0", `{"value":9007199254740991,"calculated":9007199254740990}`},
		{"integer list", "rule_seq", "in", "[1,9007199254740991]", "q.value.map(v,v - 1.0)", `{"value":[1,9007199254740991],"calculated":[0,9007199254740990]}`},
		{"integer range", "rule_seq", "between", "[9007199254740990,9007199254740991]", "q.value[1] - q.value[0]", `{"value":[9007199254740990,9007199254740991],"calculated":1}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &Package{
				Operations:     []Operation{{ID: "inventory.read", Kind: "readonly"}},
				DataExtensions: []datakind.Kind{{Key: "config", Fields: []datakind.Field{{Key: "x-secfabric.score", Type: "NUMBER"}}}},
			}
			d := Dataset{Kind: "config", DataTypes: []string{"policy"}, Operation: "inventory.read", Time: DatasetTime{Field: "event_time"}, Map: map[string]string{"event_time": "now", "data_type": "'policy'"}, Pushdown: map[string]Pushdown{
				tc.field: {Ops: []string{tc.op}, Input: map[string]any{"value": map[string]any{"$expr": "q.value"}, "calculated": map[string]any{"$expr": tc.arithmetic}}},
			}}
			require.NoError(t, d.compile(p))
			var n filter.Node
			require.NoError(t, json.Unmarshal([]byte(`{"field":"`+tc.field+`","op":"`+tc.op+`","value":`+tc.value+`}`), &n))
			require.NoError(t, filter.Validate(n, d.compiled.fields))
			plan, err := d.Plan(context.Background(), n, filter.TimeRange{}, false)
			require.NoError(t, err)
			require.Equal(t, []filter.Node{n}, plan.Pushed)
			encoded, err := json.Marshal(plan.Input)
			require.NoError(t, err)
			require.JSONEq(t, tc.want, string(encoded))
			original, err := json.Marshal(n)
			require.NoError(t, err)
			require.Contains(t, string(original), `"value":`+tc.value, "planning must retain the original precise filter")
			if tc.field == "rule_seq" {
				bad := `9007199254740990.5`
				if tc.op != "eq" {
					bad = `[1,9007199254740990.5]`
				}
				require.NoError(t, json.Unmarshal([]byte(`{"field":"rule_seq","op":"`+tc.op+`","value":`+bad+`}`), &n))
				_, err = d.Plan(context.Background(), n, filter.TimeRange{}, false)
				require.Error(t, err, "INT precision must be validated before CEL conversion")
			}
		})
	}
}
