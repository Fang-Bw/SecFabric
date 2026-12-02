package schema

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDefaultsLocalReferencesAndValidation(t *testing.T) {
	doc := map[string]any{"type": "object", "$defs": map[string]any{"count": map[string]any{"type": "integer", "default": 3}}, "allOf": []any{map[string]any{"properties": map[string]any{"n": map[string]any{"$ref": "#/$defs/count"}}}}, "properties": map[string]any{"object": map[string]any{"type": "object", "default": map[string]any{}, "properties": map[string]any{"enabled": map[string]any{"type": "boolean", "default": true}}}}}
	input := map[string]any{}
	value, err := Defaults(doc, input)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"n": float64(3), "object": map[string]any{"enabled": true}}, value)
	require.Empty(t, input)
	compiled, err := Compile(doc)
	require.NoError(t, err)
	require.NoError(t, compiled.Validate(value))
	again, err := Compile(doc)
	require.NoError(t, err)
	require.Same(t, compiled, again)
	modified := map[string]any{"type": "object", "properties": map[string]any{"a": map[string]any{"type": "string"}}}
	other, err := Compile(modified)
	require.NoError(t, err)
	require.NotSame(t, compiled, other)
}
