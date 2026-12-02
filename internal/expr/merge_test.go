package expr

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestMergeObjectsKeepsParametersAndProtectsSignedKeys(t *testing.T) {
	e := New(Options{})
	p, err := e.Compile(Request, `mergeObjects(input.query, {'apikey': secret.key})`)
	require.NoError(t, err)
	query := map[string]any{"page": int64(2), "apikey": "untrusted"}
	got, err := p.Eval(context.Background(), map[string]any{"input": map[string]any{"query": query}, "secret": map[string]any{"key": "fake-key"}})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"page": int64(2), "apikey": "fake-key"}, got)
	require.Equal(t, "untrusted", query["apikey"], "do not mutate the caller map")
}
