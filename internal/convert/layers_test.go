package convert

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestOpenAPIReconversionOnlyReplacesUpstreamAndReportsManualDifferences(t *testing.T) {
	p, r := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, r.Errors)
	root := filepath.Join(t.TempDir(), "package")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "operations"), 0700))
	manual := []byte("operations: [{id: system.info, kind: readonly, risk: L0, input: {type: object}, title: {en: Refined system information}, request: {template: json_api, path: /api/v1/system/info}}]\n")
	require.NoError(t, os.WriteFile(filepath.Join(root, "operations/manual.yaml"), manual, 0600))
	require.NoError(t, Write(context.Background(), p, &Report{Converter: "openapi"}, root, false))
	require.FileExists(t, filepath.Join(root, "upstream/package.yaml"))
	before, err := os.ReadFile(filepath.Join(root, "operations/manual.yaml"))
	require.NoError(t, err)
	require.Equal(t, manual, before)
	require.NoError(t, Write(context.Background(), p, &Report{Converter: "openapi"}, root, true))
	after, err := os.ReadFile(filepath.Join(root, "operations/manual.yaml"))
	require.NoError(t, err)
	require.Equal(t, manual, after)
	diff, err := os.ReadFile(filepath.Join(root, "upstream/manual-diff.json"))
	require.NoError(t, err)
	require.Contains(t, string(diff), "system.info")
	require.Contains(t, string(diff), "override")
	require.NoFileExists(t, filepath.Join(root, "package.yaml"))
}

func TestWriteRejectsFilesystemRootBeforeAnyMutation(t *testing.T) {
	p, r := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, r.Errors)
	// Invalid input must be rejected before attempting to write a root child.
	// Use an already cancelled context so no filesystem write can occur.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Write(ctx, p, &Report{Converter: "openapi"}, string(filepath.Separator), true)
	require.ErrorContains(t, err, "output directory")
}

func TestReconversionRejectsInvalidEffectiveManualLayerBeforePublishing(t *testing.T) {
	for _, tc := range []struct{ name, file, body string }{
		{"reference", "tests/probe.yaml", "probe: {operation: health.get, input: {}, assert: 'result.status == 200'}\n"},
		{"offline", "operations/manual.yaml", "operations: [{id: health.next, kind: readonly, risk: L0, input: {type: object}, request: {method: GET, path: /manual}}]\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			makePackage := func(id string) *pkgspec.Package {
				p := NewPackage("test-api", "demo", "api", "openapi", "self-authored")
				op := pkgspec.Operation{ID: id, Kind: "readonly", Risk: "L0", Input: pkgspec.Schema{"type": "object"}, Request: pkgspec.Request{Method: "GET", Path: "/health"}}
				p.Operations = []pkgspec.Operation{op}
				p.Probe = pkgspec.Probe{Operation: id, Input: map[string]any{}, Assert: "result.status == 200"}
				c, err := NewGeneratedCase(p, op, map[string]any{}, pkgspec.MockResponse{Status: 200, Body: map[string]any{"healthy": true}})
				require.NoError(t, err)
				p.Cases = []pkgspec.TestCase{c}
				return p
			}
			root := filepath.Join(t.TempDir(), "package")
			require.NoError(t, Write(context.Background(), makePackage("health.get"), &Report{Converter: "openapi"}, root, false))
			before, err := os.ReadFile(filepath.Join(root, "upstream/operations/001.yaml"))
			require.NoError(t, err)
			manual := filepath.Join(root, tc.file)
			require.NoError(t, os.MkdirAll(filepath.Dir(manual), 0700))
			require.NoError(t, os.WriteFile(manual, []byte(tc.body), 0600))
			err = Write(context.Background(), makePackage("health.next"), &Report{Converter: "openapi"}, root, true)
			require.Error(t, err, "must gate the combined effective package before replacing upstream")
			after, readErr := os.ReadFile(filepath.Join(root, "upstream/operations/001.yaml"))
			require.NoError(t, readErr)
			require.Equal(t, before, after)
			preserved, readErr := os.ReadFile(manual)
			require.NoError(t, readErr)
			require.Equal(t, tc.body, string(preserved))
		})
	}
}
