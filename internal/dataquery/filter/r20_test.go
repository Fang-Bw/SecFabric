package filter

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/stretchr/testify/require"
)

func TestR20IntegerFiltersUseNumericOrder(t *testing.T) {
	fields := map[string]datakind.Field{"rule_seq": {Key: "rule_seq", Type: "INT"}}
	require.Negative(t, Compare("INT", 2, 10), "rule order must not sort lexicographically")
	require.Positive(t, Compare("INT", 10, 2))
	require.Equal(t, 0, Compare("INT", 2, float64(2)))
	node, err := Parse("rule_seq>=10", fields)
	require.NoError(t, err)
	require.True(t, Match(node, map[string]any{"rule_seq": 11}, fields))
	require.False(t, Match(node, map[string]any{"rule_seq": 2}, fields))
	compiled, err := Compile(node, fields)
	require.NoError(t, err)
	require.True(t, compiled.Match(map[string]any{"rule_seq": 11}))
	require.False(t, compiled.Match(map[string]any{"rule_seq": 2}))
	text, ok := Text(node, fields)
	require.True(t, ok)
	roundtrip, err := Parse(text, fields)
	require.NoError(t, err)
	require.Equal(t, node, roundtrip)
	for _, input := range []string{"rule_seq=1.5", "rule_seq=NaN", "rule_seq=Inf", "rule_seq=invalid", "rule_seq=9007199254740992", "rule_seq=9007199254740990.5"} {
		_, err := Parse(input, fields)
		require.Error(t, err, input)
	}
}

func TestR20StructuredIntegerFiltersPreservePrecision(t *testing.T) {
	fields := map[string]datakind.Field{"rule_seq": {Key: "rule_seq", Type: "INT"}}
	for _, value := range []string{"9007199254740990.5", "9007199254740992", "1.5"} {
		for _, body := range []string{
			fmt.Sprintf(`{"field":"rule_seq","op":"eq","value":%s}`, value),
			fmt.Sprintf(`{"field":"rule_seq","op":"in","value":[1,%s]}`, value),
			fmt.Sprintf(`{"field":"rule_seq","op":"between","value":[1,%s]}`, value),
			fmt.Sprintf(`{"logic":"and","children":[{"field":"rule_seq","op":"eq","value":%s}]}`, value),
			fmt.Sprintf(`[{"field":"rule_seq","op":"eq","value":%s}]`, value),
		} {
			var node Node
			require.NoError(t, json.Unmarshal([]byte(body), &node))
			require.Error(t, Validate(node, fields), body)
		}
	}
	var valid Node
	require.NoError(t, json.Unmarshal([]byte(`{"field":"rule_seq","op":"eq","value":9007199254740991}`), &valid))
	require.NoError(t, Validate(valid, fields))
	require.True(t, Match(valid, map[string]any{"rule_seq": json.Number("9007199254740991")}, fields))
}

func TestR20StructuredArrayFiltersKeepNumericJSONSemantics(t *testing.T) {
	fields := map[string]datakind.Field{"members": {Key: "members", Type: "ARRAY"}}
	for _, value := range []string{"1", "1.0", "1e0"} {
		for _, op := range []string{"array_has", "array_has_any", "array_has_all"} {
			literal := value
			if op != "array_has" {
				literal = "[" + value + "]"
			}
			var node Node
			require.NoError(t, json.Unmarshal([]byte(fmt.Sprintf(`{"field":"members","op":%q,"value":%s}`, op, literal)), &node))
			compiled, err := Compile(node, fields)
			require.NoError(t, err)
			for _, row := range []map[string]any{{"members": []any{float64(1)}}, {"members": []any{1}}} {
				require.True(t, Match(node, row, fields), "%s %s", op, literal)
				require.True(t, compiled.Match(row), "%s %s", op, literal)
			}
			require.False(t, Match(node, map[string]any{"members": []any{"1", float64(2)}}, fields))
		}
	}
}
