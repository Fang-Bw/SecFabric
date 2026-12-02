package pkgspec

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Dropping upstream, merging by filename, or accepting duplicate IDs loses behavior.
func TestSourceLayersOverrideSupplementAndPack(t *testing.T) {
	files := map[string]string{}
	for name, data := range validFiles() {
		files["upstream/"+name] = data
	}
	files["interfaces.yaml"] = "interfaces: [{operation: system.extra, class: raw, fieldSource: none, status: confirmed}]"
	files["operations/manual.yaml"] = strings.ReplaceAll(validFiles()["operations/main.yaml"], "/info", "/refined") + "- id: system.extra\n  kind: readonly\n  risk: L0\n  input: {type: object}\n  request: {method: GET, path: /extra}\n"
	files["upstream/capabilities.yaml"] = "bindings: [{capability: device.health, steps: [{id: info, operation: system.info}], output: {healthy: true}}]\n"
	files["capabilities.yaml"] = "bindings: [{capability: device.health, steps: [{id: extra, operation: system.extra}], output: {healthy: true}}, {capability: blocklist.read, steps: [{id: info, operation: system.info}], output: {items: []}}]\n"
	root := writeFiles(t, files)
	p, report := Load(root)
	require.Empty(t, report.Errors, report.String())
	require.Len(t, p.Operations, 2)
	op, ok := p.Operation("system.info")
	require.True(t, ok)
	require.Equal(t, "/refined", op.Request.Path)
	require.Len(t, p.Bindings, 2)
	for _, b := range p.Bindings {
		if b.Capability == "device.health" {
			require.Equal(t, "system.extra", b.Steps[0].Operation)
		}
	}
	for name := range p.Files {
		require.False(t, strings.HasPrefix(name, "upstream/"))
	}
	archive := filepath.Join(t.TempDir(), "flat.sfpkg")
	require.NoError(t, Pack(root, archive))
	packed, validation := Load(archive)
	require.Empty(t, validation.Errors)
	require.Equal(t, p.Digest, packed.Digest)
}

func TestSourceLayersRejectSameLayerConflicts(t *testing.T) {
	for _, layer := range []string{"", "upstream/"} {
		files := validFiles()
		if layer != "" {
			files = map[string]string{}
			for name, data := range validFiles() {
				files[layer+name] = data
			}
		}
		files[layer+"operations/duplicate.yaml"] = validFiles()["operations/main.yaml"]
		_, report := Load(writeFiles(t, files))
		require.NotEmpty(t, report.Errors)
		require.Contains(t, report.String(), "duplicate")
	}
}

func TestCatalogMetadataIsAdditiveAndValidated(t *testing.T) {
	files := validFiles()
	files["package.yaml"] += "catalog:\n  category: firewall\n  vendor: {id: test, title: {en: Test}}\n  product: {id: device, title: {en: Device}}\n  tier: optional\n  sources: [flocks]\n  verification: flocks\n  tags: []\n"
	_, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
	files["package.yaml"] = strings.ReplaceAll(files["package.yaml"], "tier: optional", "tier: invalid")
	_, report = Load(writeFiles(t, files))
	require.NotEmpty(t, report.Errors)
}

func TestSourceLayersKeepFlattenedFilesWithinImportLimits(t *testing.T) {
	files := map[string]string{}
	for name, data := range validFiles() {
		files["upstream/"+name] = data
	}
	for _, id := range []string{"one", "two", "three"} {
		// Each source file is valid, but their combined JSON exceeds the per-file limit.
		files["upstream/tests/cases/"+id+".yaml"] = "cases: [{name: '" + id + strings.Repeat("x", 800000) + "', operation: system.info, mock: [], expect: {success: true}}]"
	}
	root := writeFiles(t, files)
	archive := filepath.Join(t.TempDir(), "large-flat.sfpkg")
	require.NoError(t, Pack(root, archive))
	_, report := Load(archive)
	require.Empty(t, report.Errors, report.String())
}
