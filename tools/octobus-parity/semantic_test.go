package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJSONStringRulePreservesAllBusinessFields(t *testing.T) {
	rules := []Rule{{ID: "raw-json", Type: "json-string", Path: "/output/rawJson", Reason: "JSON text representation"}}
	left := map[string]any{"output": map[string]any{"rawJson": "{\"a\":1,\"b\":2}\n"}}
	right := map[string]any{"output": map[string]any{"rawJson": "{\"b\":2,\"a\":1}"}}
	r, err := compareSemantic(left, right, rules, nil)
	require.NoError(t, err)
	require.True(t, r.SemanticEqual)
	right["output"].(map[string]any)["rawJson"] = `{"a":1,"b":3}`
	r, err = compareSemantic(left, right, rules, nil)
	require.NoError(t, err)
	require.False(t, r.SemanticEqual)
	right["output"].(map[string]any)["rawJson"] = `{broken`
	_, err = compareSemantic(left, right, rules, nil)
	require.Error(t, err)
}

func TestWholeValueRulesRejectUnsupportedWildcard(t *testing.T) {
	for _, r := range []Rule{
		{ID: "json", Type: "json-string", Path: "/output/items/*/rawJson", Reason: "explicit scalar only"},
		{ID: "duplicate", Type: "checked-duplicate", From: "/output/items/*/raw", To: "/output/items/*/value", Reason: "explicit values only"},
	} {
		require.Error(t, validateRule(r))
	}
}

func TestAbsentNullRuleRequiresExistingParentsAndNullLeaf(t *testing.T) {
	rules := []Rule{{ID: "null-result", Type: "absent-null", Path: "/output/err", Reason: "Pinned RPC omits the explicitly null optional error value"}}
	left := semanticJSON(t, `{"output":{}}`)
	r, err := compareSemantic(left, semanticJSON(t, `{"output":{"err":null}}`), rules, nil)
	require.NoError(t, err)
	require.True(t, r.SemanticEqual)
	for _, changed := range []string{`{"output":{"err":"failure"}}`, `{"output":{"err":{}}}`, `{"output":{"err":false}}`, `{"output":null}`} {
		r, err = compareSemantic(left, semanticJSON(t, changed), rules, nil)
		require.NoError(t, err)
		require.False(t, r.SemanticEqual)
	}
}

func TestCheckedDuplicateRuleRequiresCompleteEquality(t *testing.T) {
	rules := []Rule{{ID: "raw-duplicate", Type: "checked-duplicate", From: "/output/raw", To: "/output", Reason: "Full native response is also present in the reference raw sibling"}}
	l := semanticJSON(t, `{"output":{"list":[{"id":1}],"raw":{"list":[{"id":1}]}}}`)
	r := semanticJSON(t, `{"output":{"list":[{"id":1}]}}`)
	got, err := compareSemantic(l, r, rules, nil)
	require.NoError(t, err)
	require.True(t, got.SemanticEqual)
	r = semanticJSON(t, `{"output":{"list":[{"id":2}]}}`)
	_, err = compareSemantic(l, r, rules, nil)
	require.Error(t, err, "must never drop a changed raw field")
	l = semanticJSON(t, `{"output":{"list":[{"id":1}],"raw":{"list":[{"id":1}],"extra":7}}}`)
	r = semanticJSON(t, `{"output":{"list":[{"id":1}]}}`)
	_, err = compareSemantic(l, r, rules, nil)
	require.Error(t, err, "must never discard an unknown raw field")
}

func semanticJSON(t *testing.T, text string) any {
	t.Helper()
	var v any
	require.NoError(t, decodeJSON(strings.NewReader(text), &v))
	return v
}

func TestSemanticRulesExplainRepresentationalDifferences(t *testing.T) {
	left := semanticJSON(t, `{"requests":[{"method":"POST","path":"/ip","headers":{"user-agent":["ref"]},"body":{"id":7}}],"output":{"items":[{"id":"9223372036854775807"}]}}`)
	right := semanticJSON(t, `{"requests":[{"method":"POST","path":"/ip","headers":{"accept":["application/json"]},"body":{"id":7}}],"output":{"data":{"cidr":"","items":[{"id":9223372036854775807}]}}}`)
	rules := append(defaultRules(), []Rule{
		{ID: "result-envelope", Type: "output-map", From: "/output", To: "/output/data", Reason: "SFP exposes the data envelope"},
		{ID: "empty-cidr", Type: "proto3-default", Path: "/output/data/cidr", Default: "", Reason: "proto3 scalar string omitted when empty"},
		{ID: "result-id", Type: "int64-string", Path: "/output/data/items/*/id", Reason: "protobuf JSON int64"},
	}...)
	result, err := compareSemantic(left, right, rules, nil)
	require.NoError(t, err)
	require.False(t, result.ByteEqual)
	require.True(t, result.SemanticEqual, "%+v", result.Differences)
	require.Len(t, result.AppliedRules, 5)
	require.NotContains(t, left.(map[string]any)["output"], "data", "observations must remain unchanged")
}

func TestSemanticRulesPreserveProtocolStructure(t *testing.T) {
	base := `{"requests":[{"method":"GET","path":"/x","headers":{"authorization":["fake-a"]},"body":{}}],"output":{"items":[{"id":1},{"id":2}]}}`
	for name, changed := range map[string]string{
		"method":      strings.Replace(base, "GET", "POST", 1),
		"path":        strings.Replace(base, "/x", "/y", 1),
		"auth":        strings.Replace(base, "fake-a", "fake-b", 1),
		"array-order": strings.Replace(base, `{"id":1},{"id":2}`, `{"id":2},{"id":1}`, 1),
		"missing":     strings.Replace(base, `{"id":1}`, `{}`, 1),
		"type":        strings.Replace(base, `"id":1`, `"id":"1"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			result, err := compareSemantic(semanticJSON(t, base), semanticJSON(t, changed), defaultRules(), nil)
			require.NoError(t, err)
			require.False(t, result.SemanticEqual)
		})
	}
}

func TestSemanticDefaultsOnlyFillDeclaredScalarLeaves(t *testing.T) {
	rule := Rule{ID: "default", Type: "proto3-default", Path: "/output/items/*/flag", Default: false, Reason: "declared proto3 boolean"}
	for _, right := range []string{`{"output":{"items":[{"flag":null}]}}`, `{"output":{"items":[{"flag":"false"}]}}`, `{"output":{"items":[{"flag":true}]}}`, `{"output":{"items":[{},{}]}}`} {
		result, err := compareSemantic(semanticJSON(t, `{"output":{"items":[{}]}}`), semanticJSON(t, right), []Rule{rule}, nil)
		require.NoError(t, err)
		require.False(t, result.SemanticEqual, right)
	}
	result, err := compareSemantic(semanticJSON(t, `{"output":{"items":[{}]}}`), semanticJSON(t, `{"output":{"items":[{"flag":false}]}}`), []Rule{rule}, nil)
	require.NoError(t, err)
	require.True(t, result.SemanticEqual)
}

func TestInt64StringIsExactBoundedIntegerConversion(t *testing.T) {
	rule := Rule{ID: "id", Type: "int64-string", Path: "/output/id", Reason: "protobuf int64"}
	for _, value := range []string{`"9223372036854775808"`, `"1.0"`, `"01"`, `"1e0"`, `true`, `null`} {
		result, err := compareSemantic(semanticJSON(t, `{"output":{"id":1}}`), semanticJSON(t, `{"output":{"id":`+value+`}}`), []Rule{rule}, nil)
		require.NoError(t, err)
		require.False(t, result.SemanticEqual, value)
	}
	result, err := compareSemantic(semanticJSON(t, `{"output":{"id":-9223372036854775808}}`), semanticJSON(t, `{"output":{"id":"-9223372036854775808"}}`), []Rule{rule}, nil)
	require.NoError(t, err)
	require.True(t, result.SemanticEqual)
}

func TestOutputMappingCannotDiscardSiblingsOrOverwriteFields(t *testing.T) {
	rule := Rule{ID: "output", Type: "output-map", From: "/output/data", To: "/output", Reason: "explicit output contract"}
	result, err := compareSemantic(semanticJSON(t, `{"output":{"data":{"items":[1]},"unexpected":7}}`), semanticJSON(t, `{"output":{"items":[1]}}`), []Rule{rule}, nil)
	require.NoError(t, err)
	require.False(t, result.SemanticEqual)
	_, err = compareSemantic(semanticJSON(t, `{"output":{"a":1,"b":2}}`), semanticJSON(t, `{"output":{"b":1}}`), []Rule{{ID: "collision", Type: "output-map", From: "/output/a", To: "/output/b", Reason: "must not overwrite"}}, nil)
	require.Error(t, err)
}

func TestSemanticProfileRejectsBroadRulesAndAuthenticationMasks(t *testing.T) {
	for _, rule := range []Rule{
		{ID: "bad", Type: "ignore-header", Header: "authorization", Reason: "cannot ignore authentication"},
		{ID: "bad", Type: "proto3-default", Path: "/output/*", Default: "", Reason: "wildcard field"},
		{ID: "bad", Type: "proto3-default", Path: "/output/items", Default: []any{}, Reason: "container"},
		{ID: "bad", Type: "int64-string", Path: "/requests/*/headers/authorization/0", Reason: "authentication"},
		{ID: "bad", Type: "output-map", From: "/requests/0/path", To: "/requests/0/path", Reason: "not an output"},
		{ID: "bad", Type: "int64-string", Path: "/output/id"},
		{ID: "bad", Type: "anything", Path: "/output/id", Reason: "unknown"},
	} {
		require.Error(t, validateRules([]Rule{rule}), "%+v", rule)
	}
	require.Error(t, validateRules([]Rule{{ID: "a", Type: "int64-string", Path: "/output/id", Reason: "a"}, {ID: "a", Type: "int64-string", Path: "/output/other", Reason: "b"}}))
	require.NoError(t, validateRules([]Rule{{ID: "default", Type: "proto3-default", Path: "/output/id", Default: json.Number("0"), Reason: "proto3 int64 zero"}}))
}

func TestSemanticComparisonNeverMasksAuthenticationOrRoute(t *testing.T) {
	left := semanticJSON(t, `{"requests":[{"method":"GET","path":"/safe","headers":{"authorization":["fake-a"]},"body":{"password":0}}],"output":{}}`)
	right := semanticJSON(t, `{"requests":[{"method":"POST","path":"/wrong","headers":{"authorization":["fake-b"]},"body":{"password":"0"}}],"output":{}}`)
	_, err := compareSemantic(left, right, []Rule{{ID: "auth", Type: "int64-string", Path: "/requests/0/body/password", Reason: "not actually a proto integer"}}, nil)
	require.Error(t, err)
	for _, path := range []string{"/requests/0/path", "/requests/0/method", "/requests/0/headers/authorization/0", "/requests/0/headers/x-signature/0", "/requests/0/body/password"} {
		_, err = compareSemantic(left, right, nil, []Mask{{Path: path, Reason: "claim volatility"}})
		require.Error(t, err, path)
	}
}

func TestNeutralLanguageHeaderCanBeIgnoredButConcreteLanguageCannot(t *testing.T) {
	base := semanticJSON(t, `{"requests":[{"headers":{}}]}`)
	for _, language := range []string{"*", "zh-CN"} {
		right := semanticJSON(t, `{"requests":[{"headers":{"accept-language":["`+language+`"]}}]}`)
		result, err := compareSemantic(base, right, defaultRules(), nil)
		require.NoError(t, err)
		require.Equal(t, language == "*", result.SemanticEqual)
	}
}

func TestVolatileMasksCannotHideBusinessExpiry(t *testing.T) {
	for _, path := range []string{"/output/expires", "/output/generatedAt", "/requests/0/body/expires"} {
		require.Error(t, validateVolatileMasks([]Mask{{Path: path, Reason: "claimed clock variance"}}))
	}
}

func TestOutputMapRenamesMembersWithoutReorderingArrays(t *testing.T) {
	left := semanticJSON(t, `{"output":{"list":[{"hostName":"a"},{"hostName":"b"}]}}`)
	right := semanticJSON(t, `{"output":{"list":[{"host_name":"a"},{"host_name":"b"}]}}`)
	rule := Rule{ID: "name", Type: "output-map", From: "/output/list/*/hostName", To: "/output/list/*/host_name", Reason: "protobuf lower camel field name maps to vendor snake case"}
	result, err := compareSemantic(left, right, []Rule{rule}, nil)
	require.NoError(t, err)
	require.True(t, result.SemanticEqual)
	reordered := semanticJSON(t, `{"output":{"list":[{"host_name":"b"},{"host_name":"a"}]}}`)
	result, err = compareSemantic(left, reordered, []Rule{rule}, nil)
	require.NoError(t, err)
	require.False(t, result.SemanticEqual)
	for _, paths := range [][2]string{{"/output/list/*", "/output/list/*/value"}, {"/output/list/0", "/output/list/1"}, {"/output/list/*/id", "/output/other/*/id"}} {
		_, err = compareSemantic(left, right, []Rule{{ID: "bad", Type: "output-map", From: paths[0], To: paths[1], Reason: "cannot relocate array elements"}}, nil)
		require.Error(t, err)
	}
}

func TestOutputMapRetainsExplicitArrayIndex(t *testing.T) {
	left := map[string]any{"output": map[string]any{"items": []any{map[string]any{"id": "a"}, map[string]any{"name": "b"}}}}
	right := map[string]any{"output": map[string]any{"items": []any{map[string]any{}, map[string]any{"name": "b", "id": "a"}}}}
	rule := Rule{ID: "array-index-move", Type: "output-map", From: "/output/items/0/id", To: "/output/items/1/id", Reason: "Proposed member rename must retain array identity."}
	_, err := compareSemantic(left, right, []Rule{rule}, nil)
	require.Error(t, err)
	rule.To = "/output/other/0/id"
	require.Error(t, validateRules([]Rule{rule}))
	rule.To = "/output/items/0/identifier"
	require.NoError(t, validateRules([]Rule{rule}))
}

func TestScalarRulesCannotNormalizeRequestCredentialAliases(t *testing.T) {
	for _, field := range []string{"apiId", "appId", "clientId", "uid", "account"} {
		rule := Rule{ID: "credential-id", Type: "int64-string", Path: "/requests/*/body/" + field, Reason: "Request credential identifiers must remain exact."}
		require.Error(t, validateRules([]Rule{rule}), field)
	}
}

func TestOutputMapPreservesEscapedArrayPathIdentity(t *testing.T) {
	rule := Rule{ID: "escaped-array", Type: "output-map", From: "/output/a~1b/c/0/id", To: "/output/a/b~1c/0/id", Reason: "Escaped member names identify distinct arrays."}
	require.Error(t, validateRules([]Rule{rule}))
}
