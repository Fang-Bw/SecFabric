package main

import (
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"
	"github.com/stretchr/testify/require"
	"reflect"
	"testing"
)

func TestDispatchEmbeddedRequestContract(t *testing.T) {
	schema := wireSchema(reflect.TypeOf(types.OAPIDispatchRequest{}), true)
	require.Contains(t, object(schema["properties"]), "event")
	require.Contains(t, schema["required"], "event")
	require.NotContains(t, object(schema["properties"]), "HeaderIdempotencyKey")
}
