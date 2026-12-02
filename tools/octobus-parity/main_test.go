package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBlockedRunWritesEveryCaseAndPreservesVerification(t *testing.T) {
	workspace := t.TempDir()
	t.Setenv("TMPDIR", workspace)
	source := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(source, "go.mod"), []byte("module independent.invalid/parityfixture\n\ngo 99.0.0\n"), 0600))
	pkg := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(pkg, "tests", "parity"), 0700))
	caseJSON := `{"name":"independent-case","note":"Reference firmware differs from package firmware.","sourceRef":"octobus@fixture:services/fixture#Read","reference":{"service":"fixture","method":"fixture.Service/Read","input":{}},"sfp":{"operation":"read","input":{}},"upstream":[{"method":"GET","path":"/objects","status":200,"body":{}}],"masks":[]}`
	require.NoError(t, os.WriteFile(filepath.Join(pkg, "tests", "parity", "case.json"), []byte(caseJSON), 0600))
	manifest := []byte("catalog:\n  verification: flocks\n")
	require.NoError(t, os.WriteFile(filepath.Join(pkg, "package.yaml"), manifest, 0600))
	err := runParity(context.Background(), source, []string{pkg}, t.TempDir())
	require.Error(t, err)
	data, err := os.ReadFile(filepath.Join(pkg, "tests", "parity", "report.json"))
	require.NoError(t, err)
	var report RunReport
	require.NoError(t, json.Unmarshal(data, &report))
	require.Equal(t, "blocked", report.Status)
	require.Len(t, report.Cases, 1)
	require.Equal(t, "blocked", report.Cases[0].Status)
	require.True(t, report.ReferenceUnchanged)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(data, &fields))
	require.NotEmpty(t, fields["referenceDigestBefore"])
	require.Equal(t, fields["referenceDigestBefore"], fields["referenceDigestAfter"])
	require.Equal(t, "Reference firmware differs from package firmware.", fields["cases"].([]any)[0].(map[string]any)["note"])
	data, err = os.ReadFile(filepath.Join(pkg, "package.yaml"))
	require.NoError(t, err)
	require.Equal(t, manifest, data)
	leftovers, err := os.ReadDir(workspace)
	require.NoError(t, err)
	require.Empty(t, leftovers, "blocked parity runs must clean the caller's temporary workspace")
}

func TestCaseValidationRejectsTraversalAndUnknownFields(t *testing.T) {
	for _, content := range []string{`{"name":"bad","reference":{"service":"../outside"}}`, `{"name":"bad","unrecognized":true}`} {
		pkg := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(pkg, "tests", "parity"), 0700))
		require.NoError(t, os.WriteFile(filepath.Join(pkg, "tests", "parity", "case.json"), []byte(content), 0600))
		_, err := loadCases(pkg)
		require.Error(t, err)
	}
}

func TestReferenceCommitMustMatchEverySourceRef(t *testing.T) {
	commit := "1234567890abcdef1234567890abcdef12345678"
	for _, source := range []string{"octobus@7654321:services/example#Read", "", "octobus@123:services/example#Read"} {
		err := validateReferenceCommit(commit, []Case{{SourceRef: source}})
		require.Error(t, err)
	}
	require.NoError(t, validateReferenceCommit(commit, []Case{{SourceRef: "octobus@1234567:services/example#Read"}}))
	require.Error(t, validateReferenceCommit("", []Case{{SourceRef: "octobus@1234567:services/example#Read"}}))
}

func TestCaseLoadingPreservesLargeIntegerInputsAndFixtures(t *testing.T) {
	path := filepath.Join(t.TempDir(), "case.json")
	raw := `{"name":"large","sourceRef":"octobus@1234567:services/example#Read","reference":{"service":"example","method":"example.Service/Read","input":{"id":9007199254740993}},"sfp":{"operation":"read","input":{"id":9007199254740993}},"upstream":[{"method":"GET","path":"/x","body":{"id":9007199254740993}}]}`
	require.NoError(t, os.WriteFile(path, []byte(raw), 0600))
	c, err := readCase(path)
	require.NoError(t, err)
	for _, v := range []any{c.Reference.Input, c.SFP.Input, c.Upstream[0].Body} {
		encoded, err := json.Marshal(v)
		require.NoError(t, err)
		require.Contains(t, string(encoded), "9007199254740993")
	}
}

func TestReferenceInputExpandsOnlyExplicitEndpointPlaceholders(t *testing.T) {
	original := map[string]any{"host": "$upstream", "baseUrl": "fixed", "target": "$upstream", "nested": map[string]any{"host": "$upstream"}}
	actual := referenceInput(original, "http://127.0.0.1:49152")
	require.Equal(t, "http://127.0.0.1:49152", actual["host"])
	require.Equal(t, "fixed", actual["baseUrl"])
	require.Equal(t, "$upstream", actual["target"])
	require.Equal(t, original["nested"], actual["nested"])
	require.Equal(t, "$upstream", original["host"])
	require.NotPanics(t, func() { referenceInput(nil, "http://127.0.0.1:49152") })
}
