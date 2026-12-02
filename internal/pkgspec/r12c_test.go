package pkgspec

import (
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestR12cIrreversibleDeclaration(t *testing.T) {
	files := validFiles()
	files["capabilities.yaml"] = strings.ReplaceAll(strings.ReplaceAll(customDefinitions, "kind: readonly", "kind: mutation"), "risk: L0", "risk: L1") + "    irreversible: {zh: 无恢复接口, en: No restore interface}\n"
	files["capabilities.yaml"] = strings.Replace(files["capabilities.yaml"], "input: {type: object}", "input: {type: object, properties: {target: {type: string, x-sf-target: opaque}}}", 1)
	p, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, "L2", p.Bindings[0].Risk)
	files["capabilities.yaml"] += "    rollback: [{id: undo, operation: system.info}]\n"
	_, report = Load(writeFiles(t, files))
	require.Contains(t, report.String(), "irreversible")
}
