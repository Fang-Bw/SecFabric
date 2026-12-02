package pkgspec

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR13gEncodingSchemaTemplateAndStoredBytes(t *testing.T) {
	for _, encoding := range []string{"json", "form", "xml", "text"} {
		t.Run(encoding, func(t *testing.T) {
			files := validFiles()
			body := `{value: '${input.value}'}`
			if encoding == "xml" || encoding == "text" {
				body = `'<q>${input.value}</q>'`
			}
			files["connector.yaml"] += "templates:\n  encoded:\n    method: POST\n    path: /data\n    encoding: " + encoding + "\n    body: " + body + "\n"
			files["operations/main.yaml"] = strings.Replace(files["operations/main.yaml"], "method: GET, path: /info", "template: encoded", 1)
			p, r := Load(writeFiles(t, files))
			require.Empty(t, r.Errors, r.String())
			merged := Merge(p.Connector, p.Operations[0])
			raw, err := json.Marshal(merged.Request)
			require.NoError(t, err)
			var request map[string]any
			require.NoError(t, json.Unmarshal(raw, &request))
			require.Equal(t, encoding, request["encoding"])
			restored, r := Restore(p.Files, p.Digest, StorageVersion)
			require.Empty(t, r.Errors, r.String())
			require.Equal(t, p.Digest, restored.Digest)
			require.Equal(t, p.Files, restored.Files)
			files["operations/main.yaml"] = strings.Replace(files["operations/main.yaml"], "template: encoded", "template: encoded, encoding: json, body: {override: true}", 1)
			overridden, r := Load(writeFiles(t, files))
			require.Empty(t, r.Errors, r.String())
			merged = Merge(overridden.Connector, overridden.Operations[0])
			raw, err = json.Marshal(merged.Request)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(raw, &request))
			require.Equal(t, "json", request["encoding"])
		})
	}
}

func TestR13gEncodingImportValidation(t *testing.T) {
	for _, tc := range []struct {
		request string
		valid   bool
	}{
		{`method: POST, path: /info, encoding: form, body: {x: [1, 2]}`, true},
		{`method: POST, path: /info, encoding: xml, body: '<q>${input.x}</q>'`, true},
		{`method: POST, path: /info, encoding: text, body: {$expr: "input.text"}`, true},
		{`method: POST, path: /info, encoding: multipart, body: null`, false},
		{`method: POST, path: /info, encoding: binary, body: null`, false},
		{`method: POST, path: /info, encoding: form, body: 'bad'`, false},
		{`method: POST, path: /info, encoding: xml, body: {$expr: "input.xml"}`, false},
		{`method: POST, path: /info, encoding: text, body: [1]`, false},
	} {
		files := validFiles()
		files["operations/main.yaml"] = strings.Replace(files["operations/main.yaml"], "method: GET, path: /info", tc.request, 1)
		_, r := Load(writeFiles(t, files))
		if tc.valid {
			require.Empty(t, r.Errors, r.String())
		} else {
			require.NotEmpty(t, r.Errors, tc.request)
		}
	}
	// A template's form encoding must also validate an operation's inherited body.
	files := validFiles()
	files["connector.yaml"] += "templates:\n  form: {method: POST, path: /data, encoding: form}\n"
	files["operations/main.yaml"] = strings.Replace(files["operations/main.yaml"], "method: GET, path: /info", `template: form, body: 'bad'`, 1)
	_, r := Load(writeFiles(t, files))
	require.NotEmpty(t, r.Errors)
}

func TestR13gSessionRequestEncodingSchema(t *testing.T) {
	step := beforeRequest()
	step["encoding"] = "form"
	step["body"] = map[string]any{"value": "${secret.password}"}
	files := beforeFiles(t, []map[string]any{step})
	p, r := FromFiles(files)
	require.Empty(t, r.Errors, r.String())
	require.NotNil(t, p)
}

func TestR13gAESRejectedAtPackageImport(t *testing.T) {
	files := validFiles()
	files["operations/main.yaml"] = strings.Replace(files["operations/main.yaml"], "method: GET, path: /info", `method: POST, path: /info, body: "${aesCBCEncryptHex(config.key, secret.iv, 'abc')}"`, 1)
	_, r := Load(writeFiles(t, files))
	require.Contains(t, r.String(), "key and iv must reference secret or auth fields")
}
