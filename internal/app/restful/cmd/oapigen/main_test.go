package main

import (
	js "github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
	"reflect"
	"testing"
)

func TestFractionalCoverageWireSchema(t *testing.T) {
	schema := wireSchema(reflect.TypeOf(float64(0)), false)
	compiler := js.NewCompiler()
	require.NoError(t, compiler.AddResource("urn:test:coverage", schema))
	compiled, err := compiler.Compile("urn:test:coverage")
	require.NoError(t, err)
	require.NoError(t, compiled.Validate(6.75))
	require.Error(t, compiled.Validate("6.75"))
}
