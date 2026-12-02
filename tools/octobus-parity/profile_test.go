package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestUnavailableParityCaseIsReportedWithoutInvocation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "case.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"name":"unavailable","sourceRef":"flocks:independent#Read","referenceUnavailable":"No reference RPC implements this firmware operation.","sfp":{"operation":"status"}}`), 0600))
	c, err := readCase(path)
	require.NoError(t, err)
	result := runCase(context.Background(), nil, c, func(context.Context, string) (any, error) {
		t.Fatal("unavailable must not invoke reference")
		return nil, nil
	})
	require.Equal(t, "unavailable", result.Status)
	require.False(t, result.SemanticEqual)
}

func TestProfileLoadsStrictScopedRules(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "tests", "parity"), 0700))
	profile := filepath.Join(dir, "tests", "parity", "profile.yaml")
	require.NoError(t, os.WriteFile(profile, []byte("rules:\n- id: numeric-id\n  type: int64-string\n  reason: proto3 int64 JSON\n  operations: [objects.list]\n  path: /output/id\n"), 0600))
	rules, err := loadProfile(dir)
	require.NoError(t, err)
	require.Len(t, rules, len(defaultRules())+1)
	require.NoError(t, os.WriteFile(profile, []byte("rules:\n- id: bad\n  type: int64-string\n  reason: why\n  path: /output/id\n  typo: true\n"), 0600))
	_, err = loadProfile(dir)
	require.Error(t, err)
}

func TestParityCoverageIncludesDatasetAndEveryBindingPhase(t *testing.T) {
	p := &pkgspec.Package{Datasets: []pkgspec.Dataset{{Operation: "data"}}, Bindings: []pkgspec.Binding{{Steps: []pkgspec.Step{{Operation: "read"}}, Snapshot: &pkgspec.Step{Operation: "snapshot"}, Verify: &pkgspec.Verify{Operation: "verify"}, Rollback: []pkgspec.Step{{Operation: "undo"}}}}}
	cases := []CaseResult{{Operation: "data", Status: "passed", SemanticEqual: true}, {Operation: "read", Status: "passed", SemanticEqual: true}, {Operation: "snapshot", Status: "passed", SemanticEqual: true}, {Operation: "verify", Status: "passed", SemanticEqual: true}}
	coverage, complete := mappedCoverage(p, cases)
	require.False(t, complete)
	require.Len(t, coverage, 5)
	cases = append(cases, CaseResult{Operation: "undo", Status: "passed", SemanticEqual: true})
	_, complete = mappedCoverage(p, cases)
	require.True(t, complete)
	cases = append(cases, CaseResult{Operation: "data", Status: "different", SemanticEqual: false})
	_, complete = mappedCoverage(p, cases)
	require.False(t, complete, "one passing example cannot hide another failure")
}

func TestRecorderRetainsIgnoredHeadersForByteEvidence(t *testing.T) {
	// The existing recorder test supplies the request; JSON report fields are
	// asserted by name here so the wire contract cannot accidentally omit false.
	value, err := jsonValue(CaseResult{})
	require.NoError(t, err)
	obj := value.(map[string]any)
	require.Contains(t, obj, "byteEqual")
	require.Contains(t, obj, "semanticEqual")
	_, err = json.Marshal(obj)
	require.NoError(t, err)
}
