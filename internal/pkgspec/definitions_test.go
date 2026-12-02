package pkgspec

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const customDefinitions = `definitions:
  - id: x-test.logs.read
    kind: readonly
    risk: L0
    title: {zh: 日志查询, en: Read logs}
    input: {type: object}
    output: {type: object, required: [items], properties: {items: {type: array}}}
bindings:
  - capability: x-test.logs.read
    steps: [{id: list, operation: system.info}]
    output: {items: '${steps.list.data.items}'}
`

func TestCustomCapabilityDefinitionsAndGeneratedCaseTags(t *testing.T) {
	files := validFiles()
	files["capabilities.yaml"] = customDefinitions
	files["tests/cases/generated.yaml"] = `cases: [{name: request shape, tags: [generated], operation: system.info, expect: {success: true}}]`
	p, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, "L0", p.Bindings[0].Risk)
}

func TestCustomCapabilityDefinitionBoundaries(t *testing.T) {
	for _, change := range []struct{ name, old, replacement, code string }{
		{"vendor", "x-test.logs.read", "x-other.logs.read", "vendor"},
		{"builtin", "x-test.logs.read", "device.health", "builtin"},
		{"readonly risk", "risk: L0", "risk: L1", "risk"},
		{"mutation minimum", "kind: readonly", "kind: mutation", "risk"},
		{"invalid schema", "input: {type: object}", "input: {type: impossible}", "schema"},
		{"remote ref", "input: {type: object}", "input: {$ref: 'https://example.invalid/schema'}", "schema"},
		{"missing title", "title: {zh: 日志查询, en: Read logs}", "title: {en: Read logs}", "schema"},
		{"undefined binding", "capability: x-test.logs.read", "capability: x-test.missing", "reference"},
	} {
		t.Run(change.name, func(t *testing.T) {
			files := validFiles()
			files["capabilities.yaml"] = strings.ReplaceAll(customDefinitions, change.old, change.replacement)
			_, report := Load(writeFiles(t, files))
			require.NotEmpty(t, report.Errors)
			require.Contains(t, report.String(), change.code)
		})
	}
	files := validFiles()
	definition := strings.Split(strings.TrimPrefix(customDefinitions, "definitions:\n"), "bindings:")[0]
	files["capabilities.yaml"] = "definitions:\n" + definition + definition + "bindings: []\n"
	_, report := Load(writeFiles(t, files))
	require.Contains(t, report.String(), "duplicate")
}

func TestCustomMutationBindingRiskEscalation(t *testing.T) {
	for _, extra := range []string{"", "    verify: {operation: system.info, assert: 'true'}\n", "    rollback: [{id: undo, operation: system.info}]\n", "    verify: {operation: system.info, assert: 'true'}\n    rollback: [{id: undo, operation: system.info}]\n"} {
		files := validFiles()
		files["capabilities.yaml"] = strings.ReplaceAll(strings.ReplaceAll(customDefinitions, "kind: readonly", "kind: mutation"), "risk: L0", "risk: L1") + extra
		files["capabilities.yaml"] = strings.Replace(files["capabilities.yaml"], "input: {type: object}", "input: {type: object, properties: {target: {type: string, x-sf-target: opaque}}}", 1)
		p, report := Load(writeFiles(t, files))
		require.Empty(t, report.Errors, report.String())
		expected := "L2"
		if strings.Contains(extra, "verify:") && strings.Contains(extra, "rollback:") {
			expected = "L1"
		}
		require.Equal(t, expected, p.Bindings[0].Risk)
		if expected == "L2" {
			require.Contains(t, report.String(), "risk-elevated")
		}
	}
}

func TestCustomCapabilityAcceptsBooleanSubschemas(t *testing.T) {
	files := validFiles()
	files["capabilities.yaml"] = strings.Replace(customDefinitions, "input: {type: object}", "input: {type: object, properties: {free: true, never: false, list: {type: array, items: true}}}", 1)
	_, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
}
