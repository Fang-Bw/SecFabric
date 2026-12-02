package pkgspec

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResultStageValidationReportsFilePathAndMigrationHint(t *testing.T) {
	for _, tc := range []struct{ file, path, body string }{
		{"capabilities.yaml", "bindings[0].verify.assert", "bindings: [{capability: device.health, steps: [{id: read, operation: system.info}], verify: {operation: system.info, assert: 'has(result.data.version)'}}]"},
		{"tests/probe.yaml", "probe.assert", "probe: {operation: system.info, assert: 'has(result.data.version)'}"},
		{"tests/probe.yaml", "probe.versionExpr", "probe: {operation: system.info, assert: 'true', versionExpr: result.data.version}"},
		{"tests/cases/result.yaml", "cases[0].expect.assert", "cases: [{name: info, operation: system.info, expect: {success: true, assert: 'has(result.data.version)'}}]"},
	} {
		t.Run(tc.path, func(t *testing.T) { checkResultValidation(t, tc.file, tc.path, tc.body) })
	}
}

func checkResultValidation(t *testing.T, file, path, body string) {
	t.Helper()
	files := validFiles()
	files["tests/probe.yaml"] = "probe: {operation: system.info, assert: 'true'}"
	files[file] = strings.ReplaceAll(body, "result.", "resp.")
	_, report := Load(writeFiles(t, files))
	require.Len(t, report.Errors, 1, report.String())
	issue := report.Errors[0]
	require.Equal(t, file, issue.File)
	require.Equal(t, path, issue.Path)
	require.Equal(t, "expression", issue.Code)
	require.Contains(t, issue.Message, "`resp` is only available in response mapping; use `result` here")
	files[file] = body
	_, report = Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
}
