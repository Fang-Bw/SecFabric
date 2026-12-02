package pkgspec

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMutationRequiresAnnotatedTarget(t *testing.T) {
	files := validFiles()
	files["capabilities.yaml"] = strings.ReplaceAll(strings.ReplaceAll(customDefinitions, "kind: readonly", "kind: mutation"), "risk: L0", "risk: L1")
	_, report := Load(writeFiles(t, files))
	require.Contains(t, report.String(), "SF_CAPABILITY_TARGET_REQUIRED")
	require.Contains(t, report.String(), "capabilities.yaml:definitions[0].input")
}

func TestTargetAnnotationRejectsUnsupportedTypeAndKind(t *testing.T) {
	for _, field := range []string{`{type: integer, x-sf-target: ip}`, `{type: string, x-sf-target: unknown}`, `{type: array, items: {type: integer}, x-sf-target: ip}`} {
		files := validFiles()
		files["capabilities.yaml"] = strings.Replace(customDefinitions, "input: {type: object}", "input: {type: object, properties: {address: "+field+"}}", 1)
		_, report := Load(writeFiles(t, files))
		require.NotEmpty(t, report.Errors, field)
	}
}
