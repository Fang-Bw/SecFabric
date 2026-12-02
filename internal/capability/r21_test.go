package capability

import (
	"testing"

	"github.com/JimWen/secfabric/internal/schema"
	"github.com/stretchr/testify/require"
)

func TestAssetLookupContract(t *testing.T) {
	d, ok := Lookup("asset.lookup")
	require.True(t, ok)
	require.Equal(t, "readonly", d.Kind)
	require.Equal(t, "L0", d.Risk)
	input, err := schema.Compile(d.Input)
	require.NoError(t, err)
	for _, value := range []map[string]any{{}, {"ip": ""}, {"hostname": ""}, {"ci_id": ""}, {"other": "x"}} {
		require.Error(t, input.Validate(value), value)
	}
	for _, value := range []map[string]any{{"ip": "192.0.2.10"}, {"hostname": "cmdb.example"}, {"ci_id": "ci-1"}, {"ip": "192.0.2.10", "hostname": "cmdb.example"}} {
		require.NoError(t, input.Validate(value), value)
	}
	output, err := schema.Compile(d.Output)
	require.NoError(t, err)
	require.NoError(t, output.Validate(map[string]any{"items": []any{}}))
	require.Error(t, output.Validate(map[string]any{}))
	item := d.Output["properties"].(map[string]any)["items"].(map[string]any)["items"].(map[string]any)
	fields := item["properties"].(map[string]any)
	for _, key := range []string{"ci_id", "ci_class", "name", "ips", "owner", "owner_group", "department", "business_name", "environment", "criticality", "contacts", "raw"} {
		require.Contains(t, fields, key)
	}
	require.Equal(t, "array", fields["ips"].(map[string]any)["type"])
	require.Equal(t, "array", fields["contacts"].(map[string]any)["type"])
}
