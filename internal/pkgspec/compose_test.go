package pkgspec

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func composeFiles() map[string]string {
	files := validFiles()
	files["operations/compose.yaml"] = `operations:
- id: joined.read
  kind: readonly
  risk: L0
  input: {type: object}
  compose:
    steps: [{id: source, operation: system.info, input: {}}]
    items: '[steps.source.data]'
`
	return files
}

func TestR20CompositionSchemaAndSafety(t *testing.T) {
	_, report := Load(writeFiles(t, composeFiles()))
	require.Empty(t, report.Errors, report.String())
	for _, tc := range []struct{ name, before, after string }{
		{"mutation", "kind: readonly", "kind: mutation"},
		{"recursive", "operation: system.info", "operation: joined.read"},
		{"secret", "'[steps.source.data]'", "'[secret.password]'"},
		{"missing-id", "id: source, ", ""},
		{"duplicate-id", "[{id: source, operation: system.info, input: {}}]", "[{id: source, operation: system.info}, {id: source, operation: system.info}]"},
		{"mixed-request", "  compose:", "  request: {method: GET, path: /info}\n  compose:"},
		{"missing-child", "operation: system.info", "operation: missing.read"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := composeFiles()
			files["operations/compose.yaml"] = strings.ReplaceAll(files["operations/compose.yaml"], tc.before, tc.after)
			_, report := Load(writeFiles(t, files))
			require.NotEmpty(t, report.Errors)
		})
	}
	files := composeFiles()
	files["operations/main.yaml"] = strings.ReplaceAll(files["operations/main.yaml"], "kind: readonly", "kind: mutation")
	_, report = Load(writeFiles(t, files))
	require.Contains(t, report.String(), "readonly")
}
