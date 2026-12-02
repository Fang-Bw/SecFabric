package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR13hExplicitEndpointBindingsPreserveUndeclaredFields(t *testing.T) {
	var call Call
	require.NoError(t, json.Unmarshal([]byte(`{"endpointBindings":{"waf_base_url":"url","skyeye_domain":"host","endpoint":"hostport"},"config":{"host":"business-host","waf_base_url":"old-url","skyeye_domain":"old-domain","endpoint":"old-endpoint","nested":{"endpoint":"untouched"}}}`), &call))
	got, err := referenceConfig(call, "https://127.0.0.1:49152")
	require.NoError(t, err)
	require.Equal(t, "https://127.0.0.1:49152", got["waf_base_url"])
	require.Equal(t, "127.0.0.1", got["skyeye_domain"])
	require.Equal(t, "127.0.0.1:49152", got["endpoint"])
	require.Equal(t, "business-host", got["host"])
	require.Equal(t, call.Config["nested"], got["nested"])
	require.Equal(t, "old-url", call.Config["waf_base_url"])
}

func TestR13hEndpointBindingsRejectAmbiguousAndUnsafeDeclarations(t *testing.T) {
	for _, raw := range []string{
		`{"endpointBindings":{"endpoint":"guess"}}`,
		`{"endpointBindings":{"nested.endpoint":"url"}}`,
		`{"endpointBindings":{"endpoint":"host"},"endpointFormat":"hostport"}`,
	} {
		var call Call
		require.NoError(t, json.Unmarshal([]byte(raw), &call))
		_, err := referenceConfig(call, "http://127.0.0.1:49152")
		require.Error(t, err, raw)
	}
}

func TestR13hEmptyExplicitBindingsDisableLegacyInference(t *testing.T) {
	var call Call
	require.NoError(t, json.Unmarshal([]byte(`{"endpointBindings":{},"config":{"host":"untouched"}}`), &call))
	got, err := referenceConfig(call, "http://127.0.0.1:49152")
	require.NoError(t, err)
	require.Equal(t, "untouched", got["host"])
}
