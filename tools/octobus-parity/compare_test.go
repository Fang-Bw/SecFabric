package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func snapshot(t *testing.T, source string) any {
	t.Helper()
	var value any
	require.NoError(t, json.Unmarshal([]byte(source), &value))
	return value
}

func TestCompareDetectsEveryRequestAndOutputField(t *testing.T) {
	left := snapshot(t, `{"requests":[{"method":"GET","path":"/objects","query":{"count":["2"]},"headers":{"authorization":["fake-token"]},"body":{"ip":"192.0.2.1"}}],"output":{"items":[{"id":"one"}]}}`)
	right := snapshot(t, `{"requests":[{"method":"POST","path":"/wrong","query":{"count":["3"]},"headers":{"authorization":["fake-other"]},"body":{"ip":"192.0.2.2"}}],"output":{"items":[{"id":"two"}],"extra":true}}`)
	diffs, err := compare(left, right, nil)
	require.NoError(t, err)
	paths := []string{}
	for _, difference := range diffs {
		paths = append(paths, difference.Path)
	}
	require.ElementsMatch(t, []string{"/requests/0/method", "/requests/0/path", "/requests/0/query/count/0", "/requests/0/headers/authorization/0", "/requests/0/body/ip", "/output/items/0/id", "/output/extra"}, paths)
}

func TestCompareMasksOnlyNamedLeavesAndPreservesInputs(t *testing.T) {
	left := snapshot(t, `{"requests":[{"headers":{"x-signature":["a"]},"body":{"nonce":"a","ip":"192.0.2.1"}}]}`)
	right := snapshot(t, `{"requests":[{"headers":{"x-signature":["b"]},"body":{"nonce":"b","ip":"192.0.2.2"}}]}`)
	masks := []Mask{{Path: "/requests/*/headers/x-signature/0", Reason: "per-request signature"}, {Path: "/requests/*/body/nonce", Reason: "random nonce"}}
	diffs, err := compare(left, right, masks)
	require.NoError(t, err)
	require.Len(t, diffs, 1)
	require.Equal(t, "/requests/0/body/ip", diffs[0].Path)
	require.Contains(t, left.(map[string]any)["requests"].([]any)[0].(map[string]any)["headers"], "x-signature")
	require.Equal(t, []any{"a"}, left.(map[string]any)["requests"].([]any)[0].(map[string]any)["headers"].(map[string]any)["x-signature"])
}

func TestCompareRejectsBroadUnusedOrUnexplainedMasks(t *testing.T) {
	value := snapshot(t, `{"requests":[{"body":{"nonce":"x"}}],"output":{}}`)
	for _, mask := range []Mask{{Path: "/requests", Reason: "too broad"}, {Path: "/output", Reason: "too broad"}, {Path: "/requests/*/body/unknown", Reason: "typo"}, {Path: "/requests/*/body/nonce"}} {
		_, err := compare(value, value, []Mask{mask})
		require.Error(t, err, "%+v", mask)
	}
}

func TestCompareMaskDoesNotHideMissingFieldsOrTypeChanges(t *testing.T) {
	left := snapshot(t, `{"output":{"timestamp":"one"}}`)
	for _, right := range []any{snapshot(t, `{"output":{}}`), snapshot(t, `{"output":{"timestamp":2}}`)} {
		diffs, err := compare(left, right, []Mask{{Path: "/output/timestamp", Reason: "clock"}})
		require.NoError(t, err)
		require.NotEmpty(t, diffs)
	}
}

func TestCompareCanonicalJSONAndEscapedPointers(t *testing.T) {
	left := snapshot(t, `{"output":{"a/b~c":1,"nested":[true,null]}}`)
	right := snapshot(t, `{"output":{"nested":[true,null],"a/b~c":1.0}}`)
	diffs, err := compare(left, right, nil)
	require.NoError(t, err)
	require.Empty(t, diffs)
	right.(map[string]any)["output"].(map[string]any)["a/b~c"] = float64(2)
	diffs, err = compare(left, right, nil)
	require.NoError(t, err)
	require.Len(t, diffs, 1)
	require.Equal(t, "/output/a~1b~0c", diffs[0].Path)
}
