package pkgspec

import (
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSchemaStrictnessAndAllExpressionSites(t *testing.T) {
	mutations := []struct{ file, addition string }{
		{"connector.yaml", "templates: {bad: {method: GET, path: /test, response: {data: secret.password}}}\n"},
		{"connector.yaml", "templates: {bad: {method: GET, path: '/${resp.body}'}}\n"},
		{"connector.yaml", "unknownField: true\n"},
		{"operations/main.yaml", "  output: {type: invalid}\n"},
	}
	for _, change := range mutations {
		files := validFiles()
		files[change.file] += change.addition
		_, r := Load(writeFiles(t, files))
		require.NotEmpty(t, r.Errors, change.addition)
	}
	files := validFiles()
	files["connector.yaml"] = strings.Replace(files["connector.yaml"], "auth: {type: none}", "auth: {type: sign, sign: {vars: {z: '1', a: 'vars.z + 1'}, headers: {X-Sign: '${vars.a}'}}}", 1)
	p, r := Load(writeFiles(t, files))
	require.Empty(t, r.Errors)
	require.Equal(t, "z", p.Connector.Auth.Sign.Vars[0].Name)
	require.Equal(t, "a", p.Connector.Auth.Sign.Vars[1].Name)
	files = validFiles()
	files["operations/main.yaml"] = strings.Replace(files["operations/main.yaml"], "kind: readonly\n  risk: L0", "kind: mutation", 1)
	files["tests/cases/write.yaml"] = "cases: [{name: mutation, operation: system.info, mock: [], expect: {success: true}}]"
	p, r = Load(writeFiles(t, files))
	require.Empty(t, r.Errors)
	require.Equal(t, "L2", p.Operations[0].Risk)
	files = validFiles()
	files["connector.yaml"] = strings.Replace(files["connector.yaml"], "type: object, properties:", "type: object, $ref: 'https://example.invalid/schema', properties:", 1)
	_, r = Load(writeFiles(t, files))
	require.NotEmpty(t, r.Errors)
}
func TestDirectoryHardlinksAndPackDoesNotOverwrite(t *testing.T) {
	dir := writeFiles(t, validFiles())
	require.NoError(t, os.Link(filepath.Join(dir, "README.md"), filepath.Join(dir, "COPY")))
	_, r := Load(dir)
	require.NotEmpty(t, r.Errors)
	dir = writeFiles(t, validFiles())
	dest := filepath.Join(t.TempDir(), "existing.sfpkg")
	require.NoError(t, os.WriteFile(dest, []byte("keep"), 0600))
	require.Error(t, Pack(dir, dest))
	b, err := os.ReadFile(dest)
	require.NoError(t, err)
	require.Equal(t, "keep", string(b))
}
func TestResponseLimitRejectsTrailingGarbage(t *testing.T) {
	for _, v := range []any{"2MiBgarbage", "2 junk", -1, 0, 1.5} {
		_, err := ResponseLimit(v)
		require.Error(t, err, v)
	}
}

func TestNestedSecretTypeAndProbeCaseReference(t *testing.T) {
	files := validFiles()
	files["connector.yaml"] = strings.Replace(files["connector.yaml"], "credentials: {type: object, properties: {password: {type: string, x-sf-secret: true}}}", "credentials: {type: object, anyOf: [{properties: {password: {type: number, x-sf-secret: true}}}]}", 1)
	_, r := Load(writeFiles(t, files))
	require.Contains(t, r.String(), "secret-type")
	files = validFiles()
	files["tests/cases/probe.yaml"] = "cases: [{name: probe, operation: system.info, probe: true, expect: {success: true}}]"
	_, r = Load(writeFiles(t, files))
	require.Empty(t, r.Errors)
	files["tests/cases/probe.yaml"] = "cases: [{name: probe, capability: x-test.foo, probe: true, expect: {success: true}}]"
	_, r = Load(writeFiles(t, files))
	require.NotEmpty(t, r.Errors)
}

func TestSignatureVariablesRejectYAMLMerge(t *testing.T) {
	files := validFiles()
	files["connector.yaml"] = strings.Replace(files["connector.yaml"], "auth: {type: none}", "auth:\n  type: sign\n  sign:\n    vars:\n      <<: {z: '1'}\n      a: vars.z + 1\n    headers: {X-Sign: '${vars.a}'}", 1)
	_, report := Load(writeFiles(t, files))
	require.NotEmpty(t, report.Errors)
	require.Contains(t, report.String(), "merge")
}

func TestCredentialSecretLocationsAreRepresentable(t *testing.T) {
	definitions := []string{
		"{type: object, properties: {tokens: {type: array, items: {type: string, x-sf-secret: true}}}}",
		"{type: object, patternProperties: {'.*': {type: string, x-sf-secret: true}}}",
		"{type: object, if: {properties: {kind: {const: login}}}, then: {properties: {password: {type: string, x-sf-secret: true}}}}",
		"{type: object, $defs: {hidden: {type: string, x-sf-secret: true}}, additionalProperties: {$ref: '#/$defs/hidden'}}",
	}
	for _, definition := range definitions {
		files := validFiles()
		files["connector.yaml"] = strings.Replace(files["connector.yaml"], "{type: object, properties: {password: {type: string, x-sf-secret: true}}}", definition, 1)
		_, report := Load(writeFiles(t, files))
		require.Contains(t, report.String(), "secret-location", definition)
	}
}
