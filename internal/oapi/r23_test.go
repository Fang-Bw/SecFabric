package oapi

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDispatchStableContract(t *testing.T) {
	var doc map[string]any
	require.NoError(t, json.Unmarshal(base, &doc))
	operation := obj(obj(obj(doc["paths"])["/oapi/v1/dispatches"])["post"])
	require.NotEmpty(t, operation)
	request := obj(obj(media(obj(operation["requestBody"]))["schema"])["properties"])
	require.Contains(t, request, "event")
	require.ElementsMatch(t, []any{"event", "kind", "reason"}, obj(media(obj(operation["requestBody"]))["schema"])["required"])
	require.Contains(t, request, "idempotencyKey")
	response := obj(obj(media(obj(obj(operation["responses"])["200"]))["schema"])["properties"])
	require.Contains(t, response, "matches")
}
