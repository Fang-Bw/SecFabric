package filter

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompiledMatcherRegexpSemanticsAndAllocations(t *testing.T) {
	for _, op := range []string{"regexp", "not_regexp"} {
		t.Run(op, func(t *testing.T) {
			n := Node{Logic: "and", Children: []Node{
				{Field: "pname", Op: op, Value: "^(nginx|中文)$"},
				{Logic: "or", Children: []Node{{Field: "pid", Op: "eq", Value: 1}, {Field: "pname", Op: "regexp", Value: "^nginx$"}}},
			}}
			matcher, err := Compile(n, fields())
			require.NoError(t, err)
			for _, row := range []map[string]any{{"pname": "nginx"}, {"pname": "中文", "pid": 1}, {"pname": "sh", "pid": 1}, {"pname": "sh", "pid": 2}, {"pname": "", "pid": 1}, {"pname": nil}, {}, {"pname": 42}} {
				require.Equal(t, Match(n, row, fields()), matcher.Match(row), "%v", row)
			}
			leaf, err := Compile(n.Children[0], fields())
			require.NoError(t, err)
			row := map[string]any{"pname": "nginx"}
			allocations := testing.AllocsPerRun(100, func() { leaf.Match(row) })
			require.Less(t, allocations, float64(1), "row evaluation must reuse the compiled regexp")
		})
	}
}

func TestCompiledMatcherValidationAndSnapshot(t *testing.T) {
	for _, pattern := range []string{"[", strings.Repeat("x", 257)} {
		_, err := Compile(Node{Field: "pname", Op: "regexp", Value: pattern}, fields())
		require.Error(t, err)
	}
	n := Node{Logic: "and", Children: []Node{{Field: "pname", Op: "in", Value: []any{"nginx"}}, {Field: "pname", Op: "regexp", Value: "^nginx$"}}}
	dictionary := fields()
	matcher, err := Compile(n, dictionary)
	require.NoError(t, err)
	n.Children[0].Value.([]any)[0] = "sh"
	n.Children[1].Value = "^sh$"
	delete(dictionary, "pname")
	require.True(t, matcher.Match(map[string]any{"pname": "nginx"}))
	require.False(t, matcher.Match(map[string]any{"pname": "sh"}))
}
