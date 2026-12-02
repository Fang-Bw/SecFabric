package pkgspec

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConditionalSessionSchemaAndExpressionValidation(t *testing.T) {
	for _, condition := range []string{"config.auth_mode == 'basic'", "resp.status == 200", "config."} {
		files := beforeFiles(t, []map[string]any{})
		var connector map[string]any
		require.NoError(t, json.Unmarshal(files["connector.yaml"], &connector))
		connector["auth"].(map[string]any)["session"].(map[string]any)["skipIf"] = condition
		var err error
		files["connector.yaml"], err = json.Marshal(connector)
		require.NoError(t, err)
		pkg, report := FromFiles(files)
		if condition == "config.auth_mode == 'basic'" {
			require.Empty(t, report.Errors, report.String())
			require.Equal(t, condition, pkg.Connector.Auth.Session.SkipIf)
			continue
		}
		require.NotEmpty(t, report.Errors)
		require.Contains(t, report.String(), "skipIf")
	}
}
