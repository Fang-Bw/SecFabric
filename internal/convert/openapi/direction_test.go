package openapi

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/schema"
	"github.com/stretchr/testify/require"
)

func TestReadOnlyPropertiesAreExcludedFromRequestsButRetainedInResponses(t *testing.T) {
	data := `{"openapi":"3.0.3","info":{"title":"review","version":"1"},"components":{"schemas":{"Object":{"type":"object","required":["id","name"],"properties":{"id":{"type":"string","readOnly":true},"name":{"type":"string"}}}}},"paths":{"/health":{"get":{"responses":{"200":{"description":"ok"}}}},"/objects":{"post":{"requestBody":{"required":true,"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Object"}}}},"responses":{"201":{"description":"ok","content":{"application/json":{"schema":{"$ref":"#/components/schemas/Object"}}}}}}}}}`
	p, r, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(data)}, convert.Options{Name: "review-api"})
	require.NoError(t, err)
	require.Equal(t, 2, r.Summary.Converted)
	input, err := schema.Compile(p.Operations[1].Input)
	require.NoError(t, err)
	require.NoError(t, input.Validate(map[string]any{"body": map[string]any{"name": "example"}}))
	require.Error(t, input.Validate(map[string]any{"body": map[string]any{}}))
	generated := p.Cases[1].Input["body"].(map[string]any)
	require.Equal(t, map[string]any{"name": "xxxx"}, generated)
	require.Equal(t, map[string]any{"name": "xxxx"}, p.Cases[1].Mock[0].Match.BodyJSON)
	output, err := schema.Compile(p.Operations[1].Output)
	require.NoError(t, err)
	require.Error(t, output.Validate(map[string]any{"name": "example"}))
	require.NoError(t, output.Validate(map[string]any{"id": "server-id", "name": "example"}))
	golden(t, "request-readonly", p.Files)
}

func TestRequiredJSONNullAndNullableBodiesAreUnsupported(t *testing.T) {
	for _, bodySchema := range []string{`{"type":"null"}`, `{"type":["object","null"]}`, `{}`} {
		data := `{"openapi":"3.1.0","info":{"title":"review","version":"1"},"paths":{"/health":{"get":{"responses":{"200":{"description":"ok"}}}},"/null":{"post":{"requestBody":{"required":true,"content":{"application/json":{"schema":` + bodySchema + `}}},"responses":{"200":{"description":"ok"}}}}}}`
		p, r, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(data)}, convert.Options{Name: "review-api"})
		require.NoError(t, err)
		require.Len(t, p.Operations, 1)
		require.Equal(t, 2, r.Summary.SourceEntries)
		require.Equal(t, 1, r.Summary.Converted)
		require.Equal(t, 1, r.Summary.Gaps[convert.Body])
		require.Equal(t, 50.0, r.Summary.Coverage)
		require.Equal(t, convert.Unsupported, r.Entries[len(r.Entries)-1].Status)
		require.Contains(t, r.Entries[len(r.Entries)-1].Reason, "null")
		if bodySchema == `{"type":"null"}` {
			golden(t, "request-null", p.Files)
		}
	}
}
