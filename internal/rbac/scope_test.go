package rbac_test

import (
	"testing"

	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
)

func TestSelectorRejectsMalformedOrAmbiguousInput(t *testing.T) {
	for _, input := range []string{`{"labels":{"zone":"boundary"}}`, `{"labels":{"zone":[]}}`, `{"labels":{"": ["x"]}}`, `{"labels":{"zone":[""]}}`, `{"label":{"zone":["x"]}}`, `[]`, `true`, `{"labels":{"zone":["x"]}} {}`} {
		_, err := rbac.ParseSelector(input)
		require.Error(t, err, input)
	}
	for _, input := range []string{"", "null", "{}", `{"labels":{}}`} {
		selector, err := rbac.ParseSelector(input)
		require.NoError(t, err, input)
		require.Nil(t, selector, "empty selector means unrestricted")
	}
}

func TestScopeUnionAndTokenIntersection(t *testing.T) {
	boundary, err := rbac.ParseSelector(`{"labels":{"zone":["boundary"]}}`)
	require.NoError(t, err)
	internal, err := rbac.ParseSelector(`{"labels":{"zone":["internal"],"team":["blue"]}}`)
	require.NoError(t, err)
	scope := rbac.UnionScopes(boundary, internal)
	require.True(t, scope.Matches(map[string]string{"zone": "boundary"}))
	require.True(t, scope.Matches(map[string]string{"zone": "internal", "team": "blue"}))
	require.False(t, scope.Matches(map[string]string{"zone": "internal", "team": "red"}))
	require.False(t, rbac.UnionScopes().Matches(map[string]string{}), "no role bindings grant no data scope")
	require.True(t, rbac.UnionScopes(boundary, nil).All)
	blue, err := rbac.ParseSelector(`{"labels":{"team":["blue"]}}`)
	require.NoError(t, err)
	restricted := scope.Intersect(blue)
	require.False(t, restricted.Matches(map[string]string{"zone": "boundary", "team": "red"}))
	require.True(t, restricted.Matches(map[string]string{"zone": "boundary", "team": "blue"}))
	require.False(t, scope.Intersect(boundary).Matches(map[string]string{"zone": "internal", "team": "blue"}))
	require.True(t, scope.Intersect(nil).Matches(map[string]string{"zone": "boundary"}))
}

func TestSelectorRejectsDuplicateKeysThatCouldWidenScope(t *testing.T) {
	for _, input := range []string{`{"labels":{"zone":["boundary"]},"labels":{}}`, `{"labels":{"zone":["boundary"],"zone":["internal"]}}`} {
		_, err := rbac.ParseSelector(input)
		require.Error(t, err, "duplicate JSON keys must not silently overwrite a scope restriction")
	}
}

func TestSelectorRequiresExactTopLevelLabelsKey(t *testing.T) {
	for _, input := range []string{
		`{"labels":{"zone":["boundary"]},"LABELS":null}`,
		`{"Labels":null,"labels":{"zone":["boundary"]}}`,
		`{"LABELS":{"zone":["boundary"]}}`,
		`{"lAbElS":{}}`,
	} {
		_, err := rbac.ParseSelector(input)
		require.Error(t, err, input)
	}
	selector, err := rbac.ParseSelector(`{"labels":{"zone":["boundary"],"ZONE":["internal"]}}`)
	require.NoError(t, err, "device label names remain case-sensitive")
	require.Equal(t, map[string][]string{"zone": {"boundary"}, "ZONE": {"internal"}}, selector.Labels)
}

func TestScopeContainsUnionAndCrossKeyCorrelation(t *testing.T) {
	prod, err := rbac.ParseSelector(`{"labels":{"zone":["prod"]}}`)
	require.NoError(t, err)
	staging, err := rbac.ParseSelector(`{"labels":{"zone":["staging"]}}`)
	require.NoError(t, err)
	bothZones, err := rbac.ParseSelector(`{"labels":{"zone":["prod","staging"]}}`)
	require.NoError(t, err)
	threeZones, err := rbac.ParseSelector(`{"labels":{"zone":["prod","staging","dev"]}}`)
	require.NoError(t, err)
	union := rbac.UnionScopes(prod, staging)
	require.True(t, union.Contains(bothZones))
	require.False(t, union.Contains(threeZones))
	require.False(t, union.Contains(nil))

	// Cross-label-key correlation must be preserved: (prod,a) U (staging,b)
	// does NOT cover (prod,b) or (staging,a).
	prodA, err := rbac.ParseSelector(`{"labels":{"zone":["prod"],"env":["a"]}}`)
	require.NoError(t, err)
	stagingB, err := rbac.ParseSelector(`{"labels":{"zone":["staging"],"env":["b"]}}`)
	require.NoError(t, err)
	prodB, err := rbac.ParseSelector(`{"labels":{"zone":["prod"],"env":["b"]}}`)
	require.NoError(t, err)
	crossReq, err := rbac.ParseSelector(`{"labels":{"zone":["prod","staging"],"env":["a","b"]}}`)
	require.NoError(t, err)
	prodAB, err := rbac.ParseSelector(`{"labels":{"zone":["prod"],"env":["a","b"]}}`)
	require.NoError(t, err)
	require.False(t, rbac.UnionScopes(prodA, stagingB).Contains(crossReq))
	require.True(t, rbac.UnionScopes(prodA, prodB).Contains(prodAB))
}
