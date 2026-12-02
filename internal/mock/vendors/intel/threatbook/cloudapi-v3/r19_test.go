package mockvendor

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
	"github.com/stretchr/testify/require"
)

func TestR19CloudDefaultEndpoint(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/threatbook-cloudapi-v3")
	require.Empty(t, report.Errors, report.String())
	credentials, err := schema.Defaults(p.Connector.Credentials, map[string]any{"api_key": "fake-r19-key"})
	require.NoError(t, err)
	compiled, err := schema.Compile(p.Connector.Credentials)
	require.NoError(t, err)
	require.NoError(t, compiled.Validate(credentials))
	require.Equal(t, "https://api.threatbook.cn", credentials.(map[string]any)["base_url"])
}

// Evaluate the actual response expression separately so a wrong path cannot
// hide the independently incorrect IOC expansion and normalization.
func TestR19CloudIOCMapExpansion(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/threatbook-cloudapi-v3")
	require.Empty(t, report.Errors, report.String())
	for _, tc := range []struct {
		name, operation, dataset string
		data                     map[string]any
		want                     []string
	}{
		{"single IP", "ip.reputation", "intel-ip", map[string]any{"192.0.2.47": map[string]any{"judgments": []any{"Scanner"}}}, []string{"192.0.2.47"}},
		{"multiple IPs", "ip.reputation", "intel-ip", map[string]any{"198.51.100.19": map[string]any{"judgments": []any{"Whitelist"}}, "192.0.2.47": map[string]any{"judgments": []any{"Scanner"}}}, []string{"192.0.2.47", "198.51.100.19"}},
		{"single domain", "domain.query", "intel-domain", map[string]any{"node.example.invalid": map[string]any{"judgments": []any{"Phishing"}}}, []string{"node.example.invalid"}},
		{"empty data", "ip.reputation", "intel-ip", map[string]any{}, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			op, ok := p.Operation(tc.operation)
			require.True(t, ok)
			program, err := expr.New(expr.Options{}).Compile(expr.Response, op.Response.Items)
			require.NoError(t, err)
			items, err := program.Eval(context.Background(), map[string]any{"resp": map[string]any{"body": map[string]any{"data": tc.data}}})
			require.NoError(t, err)
			rows := items.([]any)
			require.Len(t, rows, len(tc.want), "one result row per IOC map key")
			dataset, ok := p.Dataset(tc.dataset)
			require.True(t, ok)
			for index, row := range rows {
				normalized, err := dataset.Normalize(context.Background(), row)
				require.NoError(t, err, "IOC must come from the outer map key")
				require.Equal(t, tc.want[index], normalized["ioc_value"])
			}
		})
	}
}
