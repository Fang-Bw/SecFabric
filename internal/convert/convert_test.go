package convert

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestConvertedMutationDefinitionUsesTargetValidationGate(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, validation.Errors)
	p.Definitions = []capability.Definition{{ID: "x-secfabric.converted", Kind: "mutation", Risk: "L1", Title: map[string]string{"en": "Converted response", "zh": "转换响应"}, Input: map[string]any{"type": "object"}, Output: map[string]any{"type": "object"}}}
	_, err := Finalize(context.Background(), p, &Report{Converter: "openapi"})
	require.ErrorContains(t, err, "SF_CAPABILITY_TARGET_REQUIRED")
	p.Definitions[0].Input["properties"] = map[string]any{"address": map[string]any{"type": "string", "x-sf-target": "ip-or-cidr"}}
	loaded, err := Finalize(context.Background(), p, &Report{Converter: "openapi"})
	require.NoError(t, err)
	fields, err := capability.TargetFields(loaded.Definitions[0].Input)
	require.NoError(t, err)
	require.Len(t, fields, 1)
	require.Equal(t, "ip-or-cidr", fields[0].Kind)
}

func TestReportCountsSourceOperationsSeparately(t *testing.T) {
	r := &Report{Entries: []Entry{
		{Source: "a", Status: Converted}, {Source: "a", Status: GeneratedCase},
		{Source: "b", Status: Unsupported, Category: Auth},
		{Source: "auth", Status: NeedsManual, Category: Auth, Note: true},
	}}
	r.Recount()
	require.Equal(t, 2, r.Summary.SourceEntries)
	require.Equal(t, 1, r.Summary.Converted)
	require.Equal(t, 1, r.Summary.GeneratedCases)
	require.Equal(t, 50.0, r.Summary.Coverage)
	require.Equal(t, 2, r.Summary.Gaps[Auth])
}

func TestWriteGatesBeforeReplacingDestination(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, validation.Errors)
	out := filepath.Join(t.TempDir(), "out")
	r := &Report{Converter: "openapi"}
	require.NoError(t, Write(context.Background(), p, r, out, false))
	require.FileExists(t, filepath.Join(out, "upstream", "conversion-report.json"))
	require.Error(t, Write(context.Background(), p, r, out, false))
	require.NoError(t, os.WriteFile(filepath.Join(out, "keep"), []byte("old"), 0600))
	p.Cases[0].Mock[0].Match.Path = "/wrong"
	require.Error(t, Write(context.Background(), p, r, out, true))
	require.FileExists(t, filepath.Join(out, "keep"))
	failed := filepath.Join(t.TempDir(), "failed")
	require.Error(t, Write(context.Background(), p, r, failed, false))
	require.NoDirExists(t, failed)
}

func TestNewPackageProducesValidatedGeneratedCase(t *testing.T) {
	p := NewPackage("test-api", "demo", "api", "openapi", "self-authored")
	op := pkgspec.Operation{ID: "health.get", Kind: "readonly", Risk: "L0", Input: pkgspec.Schema{"type": "object"}, Request: pkgspec.Request{Method: "GET", Path: "/health"}}
	p.Operations = []pkgspec.Operation{op}
	p.Probe = pkgspec.Probe{Operation: op.ID, Input: map[string]any{}, Assert: "result.status == 200"}
	c, err := NewGeneratedCase(p, op, map[string]any{}, pkgspec.MockResponse{Status: 200, Body: map[string]any{"healthy": true}})
	require.NoError(t, err)
	p.Cases = []pkgspec.TestCase{c}
	loaded, err := Finalize(context.Background(), p, &Report{Converter: "openapi"})
	require.NoError(t, err)
	require.Equal(t, []string{"generated"}, loaded.Cases[0].Tags)
}

func TestWriteAllPublishesOnlyCompleteServiceSet(t *testing.T) {
	good, validation := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, validation.Errors)
	bad, validation := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, validation.Errors)
	bad.Metadata.Name = "broken-package"
	bad.Cases[0].Mock[0].Match.Path = "/wrong"
	r := &Report{Converter: "octobus"}
	out := filepath.Join(t.TempDir(), "services")
	require.Error(t, WriteAll(context.Background(), []Result{{good, r}, {bad, r}}, out, false))
	require.NoDirExists(t, out)
	require.NoError(t, WriteAll(context.Background(), []Result{{good, r}}, out, false))
	require.FileExists(t, filepath.Join(out, good.Metadata.Name, "upstream", "package.yaml"))
	require.NoError(t, os.WriteFile(filepath.Join(out, "keep"), []byte("old"), 0600))
	require.Error(t, WriteAll(context.Background(), []Result{{good, r}}, out, false))
	require.FileExists(t, filepath.Join(out, "keep"))
	require.Error(t, WriteAll(context.Background(), []Result{{good, r}, {bad, r}}, out, true))
	require.FileExists(t, filepath.Join(out, "keep"))
	require.NoError(t, WriteAll(context.Background(), []Result{{good, r}}, out, true))
	require.FileExists(t, filepath.Join(out, "keep"))
	require.Error(t, WriteAll(context.Background(), []Result{{good, r}, {good, r}}, out, true))
}
