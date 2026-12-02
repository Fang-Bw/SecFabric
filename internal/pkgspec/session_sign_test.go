package pkgspec

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSessionSignatureValidationAndDeclarationOrder(t *testing.T) {
	auth := `auth:
  type: session
  session:
    reloginWhen: resp.status == 401
    login: {method: POST, path: /login, extract: {token: resp.body.token}}
    apply:
      sign:
        vars:
          z: auth.token + request.bodyText
          a: sha256Hex(vars.z)
        headers: {X-Sign: '${vars.a}'}
`
	files := validFiles()
	files["connector.yaml"] = strings.Replace(files["connector.yaml"], "auth: {type: none}", auth, 1)
	p, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
	b, err := json.Marshal(p.Connector.Auth.Session.Apply)
	require.NoError(t, err)
	require.Contains(t, string(b), "auth.token + request.bodyText")
	// Reversed order would fail execution, and must not result from JSON key sorting.
	require.Less(t, strings.Index(string(b), "auth.token"), strings.Index(string(b), "sha256Hex"))
	for _, invalid := range []string{"resp.body", "secret.unknown + resp.body"} {
		files["connector.yaml"] = strings.Replace(strings.Replace(validFiles()["connector.yaml"], "auth: {type: none}", auth, 1), "auth.token + request.bodyText", invalid, 1)
		_, report = Load(writeFiles(t, files))
		require.NotEmpty(t, report.Errors)
	}
	files["connector.yaml"] = strings.Replace(strings.Replace(validFiles()["connector.yaml"], "auth: {type: none}", auth, 1), "z: auth.token + request.bodyText", "<<: {z: 'auth.token + request.bodyText'}", 1)
	_, report = Load(writeFiles(t, files))
	require.Contains(t, report.String(), "merge")
}
