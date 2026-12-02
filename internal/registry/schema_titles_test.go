package registry

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSchemaTitlesDoNotChangeCapabilityContract(t *testing.T) {
	pairs := [][2]string{
		{`{"type":"object","properties":{"raw":{"type":"object"}}}`, `{"type":"object","properties":{"raw":{"type":"object","title":"Raw","x-sf-title":{"zh":"原始数据","en":"Raw"}}}}`},
		{`{"type":"array","items":{"type":"string","title":"Old"}}`, `{"type":"array","items":{"type":"string","title":"New"}}`},
		{`{"$defs":{"title":{"type":"string","title":"Old"}},"$ref":"#/$defs/title"}`, `{"$defs":{"title":{"type":"string","title":"New"}},"$ref":"#/$defs/title"}`},
		{`{"allOf":[{"type":"string","title":"Old"}]}`, `{"allOf":[{"type":"string","title":"New"}]}`},
		{`{"additionalProperties":{"type":"string","title":"Old"}}`, `{"additionalProperties":{"type":"string","title":"New"}}`},
	}
	for _, pair := range pairs {
		a, b := decodeSchema(t, pair[0]), decodeSchema(t, pair[1])
		beforeA, beforeB := mustJSON(t, a), mustJSON(t, b)
		require.True(t, sameSchema(a, b), "%s -> %s", pair[0], pair[1])
		require.Equal(t, beforeA, mustJSON(t, a), "comparison must not mutate stored schema")
		require.Equal(t, beforeB, mustJSON(t, b))
	}
}

func TestSchemaTitleComparisonPreservesContractsAndLiteralData(t *testing.T) {
	pairs := [][2]string{
		{`{"properties":{"title":{"type":"string"}}}`, `{"properties":{"title":{"type":"integer"}}}`},
		{`{"properties":{"x-sf-title":{"type":"string"}}}`, `{"properties":{"x-sf-title":{"type":"integer"}}}`},
		{`{"properties":{"x-sf-order":{"type":"string"}}}`, `{"properties":{"x-sf-order":{"type":"integer"}}}`},
		{`{"const":{"title":"Old","x-sf-title":"Old"}}`, `{"const":{"title":"New","x-sf-title":"New"}}`},
		{`{"enum":[{"title":"Old"}]}`, `{"enum":[{"title":"New"}]}`},
		{`{"default":{"title":"Old"}}`, `{"default":{"title":"New"}}`},
		{`{"x-custom":{"title":"Old"}}`, `{"x-custom":{"title":"New"}}`},
		{`{"$ref":"#/x-sf-title","x-sf-title":{"type":"string"}}`, `{"$ref":"#/x-sf-title","x-sf-title":{"type":"integer"}}`},
		{`{"x-sf-target":"ip"}`, `{"x-sf-target":"opaque"}`},
		{`{"x-sf-secret":true}`, `{"x-sf-secret":false}`},
		{`{"x-sf-order":["a","b"]}`, `{"x-sf-order":["b","a"]}`},
		{`{"required":["a"]}`, `{"required":["b"]}`},
		{`{"additionalProperties":true}`, `{"additionalProperties":false}`},
		{`{"$defs":{"title":{"type":"string"}}}`, `{"$defs":{}}`},
	}
	for _, pair := range pairs {
		require.False(t, sameSchema(decodeSchema(t, pair[0]), decodeSchema(t, pair[1])), "%s -> %s", pair[0], pair[1])
	}
}

func decodeSchema(t *testing.T, raw string) map[string]any {
	t.Helper()
	var schema map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &schema))
	return schema
}

func mustJSON(t *testing.T, schema map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(schema)
	require.NoError(t, err)
	return string(raw)
}
