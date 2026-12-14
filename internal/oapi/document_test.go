package oapi

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"
)

func TestGeneratedDocumentExistsAndDescribesStableContract(t *testing.T) {
	raw, err := os.ReadFile("openapi.json")
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, json.Unmarshal(raw, &doc))
	require.Equal(t, "3.1.0", doc["openapi"])
	paths := doc["paths"].(map[string]any)
	require.Len(t, paths, 20)
	require.Contains(t, paths, "/oapi/v1/data/searches/{id}/events")
	require.Contains(t, paths, "/oapi/v1/catalog")
	require.Contains(t, paths, "/oapi/v1/catalog/{id}")
	require.Contains(t, paths, "/oapi/v1/data/search")
	require.Contains(t, paths, "/oapi/v1/data/kinds")
	require.Contains(t, paths, "/oapi/v1/data/sources")
	require.Contains(t, paths, "/oapi/v1/devices/{id}")
	require.Contains(t, paths, "/oapi/v1/devices/{id}/operations")
	require.Contains(t, paths, "/oapi/v1/openapi.json")
}

// kin-openapi 0.133 supports the 3.0 dialect: validate that complete schema
// representation; the public 3.1 document is additionally checked by JSON Schema.
func TestOpenAPIKinValidation(t *testing.T) {
	raw, err := os.ReadFile("openapi30.json")
	require.NoError(t, err)
	doc, err := openapi3.NewLoader().LoadFromData(raw)
	require.NoError(t, err)
	require.NoError(t, doc.Validate(context.Background()))
}
