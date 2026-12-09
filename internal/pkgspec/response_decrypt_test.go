package pkgspec

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func decryptTestFiles(templateResponse, opResponse string) map[string][]byte {
	return map[string][]byte{
		"package.yaml": []byte(`{
  "apiVersion": "secfabric.io/v1",
  "kind": "Package",
  "metadata": {
    "name": "demo-decrypt",
    "version": "1.0.0",
    "displayName": {"zh": "解密示例", "en": "Decrypt Demo"},
    "description": {"zh": "示例", "en": "Demo"},
    "vendor": "demo",
    "product": "decrypt",
    "productVersions": "1.0",
    "deviceTypes": ["edr"],
    "license": "Apache-2.0",
    "redistributable": true,
    "source": {"kind": "native", "from": "manual"},
    "maintainers": [{"name": "secfabric"}]
  },
  "spec": {"engine": ">=0.1.0"}
}`),
		"connector.yaml": []byte(`{
  "transport": "http",
  "http": {"baseURL": "${config.base_url}"},
  "credentials": {
    "type": "object",
    "properties": {
      "base_url": {"type": "string", "format": "uri"},
      "app_secret": {"type": "string", "x-sf-secret": true},
      "iv": {"type": "string", "x-sf-secret": true}
    },
    "required": ["base_url", "app_secret", "iv"]
  },
  "auth": {"type": "none"},
  "templates": {
    "encrypted": {
      "method": "POST",
      "encoding": "form",
      "response": ` + templateResponse + `
    }
  }
}`),
		"operations/items.yaml": []byte(`{
  "operations": [
    {
      "id": "items.list",
      "kind": "readonly",
      "risk": "L0",
      "input": {"type": "object", "additionalProperties": false},
      "request": {"template": "encrypted", "path": "/api/items"},
      "response": ` + opResponse + `
    }
  ]
}`),
		"tests/probe.yaml": []byte(`{"probe": {"operation": "items.list", "input": {}, "assert": "result.status == 200"}}`),
		"README.md":        []byte("# Demo\n"),
	}
}

func TestResponseDecryptSchemaValidationAndTemplateMerge(t *testing.T) {
	tplResp := `{
  "success": "resp.status == 200 && resp.body.errno == 0",
  "error": {"message": "string(default(resp.body.errmsg, 'error'))"},
  "decrypt": {
    "field": "data",
    "encoding": "base64",
    "stripPrefixBytes": 4,
    "algorithm": "aes-256-cbc",
    "key": "${secret.app_secret}",
    "iv": "${secret.iv}",
    "keyMode": "openssl",
    "padding": "pkcs7",
    "outputFormat": "json"
  }
}`
	opResp := `{"data": "resp.body.data", "items": "resp.body.data.list", "total": "resp.body.data.total"}`
	pkg, report := FromFiles(decryptTestFiles(tplResp, opResp))
	require.Empty(t, report.Errors)
	require.NotNil(t, pkg)

	op, ok := pkg.Operation("items.list")
	require.True(t, ok)
	merged := Merge(pkg.Connector, op)
	require.NotNil(t, merged.Response.Decrypt)
	require.Equal(t, "data", merged.Response.Decrypt.Field)
	require.Equal(t, 4, merged.Response.Decrypt.StripPrefixBytes)
	require.Equal(t, "aes-256-cbc", merged.Response.Decrypt.Algorithm)
	require.Equal(t, "openssl", merged.Response.Decrypt.KeyMode)
}

func TestResponseDecryptRejectsHardcodedKeyAndKeepsResponseStageIsolated(t *testing.T) {
	t.Run("rejects literal key", func(t *testing.T) {
		tplResp := `{
  "decrypt": {
    "field": "data",
    "algorithm": "aes-256-cbc",
    "key": "hardcoded-not-allowed-32-byte-key!",
    "iv": "${secret.iv}"
  }
}`
		_, report := FromFiles(decryptTestFiles(tplResp, `{"data": "resp.body.data"}`))
		require.NotEmpty(t, report.Errors)
		require.Equal(t, "decrypt-credential", report.Errors[0].Code)
	})

	t.Run("response.data still forbids secret", func(t *testing.T) {
		tplResp := `{
  "decrypt": {
    "field": "data",
    "algorithm": "aes-256-cbc",
    "key": "${secret.app_secret}",
    "iv": "${secret.iv}"
  }
}`
		_, report := FromFiles(decryptTestFiles(tplResp, `{"data": "secret.app_secret"}`))
		require.NotEmpty(t, report.Errors)
	})
}
