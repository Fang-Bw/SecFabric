package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR13hSetupReferencesRejectInvalidPointersAndKeepTypes(t *testing.T) {
	outputs := []any{map[string]any{"a/b": map[string]any{"~key": json.Number("9007199254740993")}, "~bad": "do-not-resolve"}}
	for _, pointer := range []string{"", "/1/token", "/0/missing", "/0/*", "/0/~bad"} {
		_, err := resolveSetupValue(map[string]any{"$setup": pointer}, outputs, &referenceSession{})
		require.Error(t, err, pointer)
	}
	value, err := resolveSetupValue(map[string]any{"$setup": "/0/a~1b/~0key"}, outputs, &referenceSession{})
	require.NoError(t, err)
	require.Equal(t, json.Number("9007199254740993"), value)
}

func TestR13hSetupDerivedNumbersAreRedactedWithoutChangingReportMetadata(t *testing.T) {
	c := Case{session: &referenceSession{}}
	outputs := []any{map[string]any{"id": json.Number("9007199254740993"), "token": "case-1", "flag": true}}
	for _, path := range []string{"/0/id", "/0/token", "/0/flag"} {
		_, err := resolveSetupValue(map[string]any{"$setup": path}, outputs, c.session)
		require.NoError(t, err)
	}
	path := filepath.Join(t.TempDir(), "report.json")
	report := RunReport{Status: "passed", ReferenceUnchanged: true, Cases: []CaseResult{{Name: "case-1", Status: "passed", Reference: &Observation{Output: outputs[0]}}}}
	require.NoError(t, writeReport(path, report, []Case{c}, nil))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var got map[string]any
	require.NoError(t, json.Unmarshal(data, &got))
	require.Equal(t, true, got["referenceUnchanged"])
	result := got["cases"].([]any)[0].(map[string]any)
	require.Equal(t, "case-1", result["name"])
	require.Equal(t, map[string]any{"id": "***", "token": "***", "flag": "***"}, result["reference"].(map[string]any)["output"])
}
