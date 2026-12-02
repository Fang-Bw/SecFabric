package pkgspec

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCredentialDeclarationOrderSurvivesJSON(t *testing.T) {
	files := validFiles()
	files["connector.yaml"] = `transport: http
http: {baseURL: '${config.base_url}'}
auth: {type: none}
credentials:
  type: object
  properties:
    username: {type: string}
    password: {type: string, x-sf-secret: true}
    nested:
      type: object
      properties:
        zebra: {type: string}
        alpha: {type: string}
`
	p, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors)
	raw, err := json.Marshal(p.Connector.Credentials)
	require.NoError(t, err)
	var wire map[string]any
	require.NoError(t, json.Unmarshal(raw, &wire))
	require.Equal(t, []any{"username", "password", "nested"}, wire["x-sf-order"])
	nested := wire["properties"].(map[string]any)["nested"].(map[string]any)
	require.Equal(t, []any{"zebra", "alpha"}, nested["x-sf-order"])
}

func TestBundledCredentialFieldsHaveBilingualTitles(t *testing.T) {
	for _, source := range []string{"../../packages/demo/demo-firewall", "../../packages/firewall/sangfor-af-v8-0-85", "../../packages/waf/chaitin-safeline-v1-0-0"} {
		p, report := Load(source)
		require.Empty(t, report.Errors)
		for key, raw := range p.Connector.Credentials["properties"].(map[string]any) {
			field := raw.(map[string]any)
			titles, ok := field["x-sf-title"].(map[string]any)
			require.True(t, ok, "%s: %s", source, key)
			require.NotEmpty(t, titles["zh"])
			require.NotEmpty(t, titles["en"])
		}
	}
}
