package executor

import (
	"context"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestQueryWholeValueExpression(t *testing.T) {
	e := New(Options{})
	defer e.Close()
	vars := map[string]any{"input": map[string]any{"query": map[string]any{"q": "a b", "page": 2, "skip": nil, "ids": []any{"one", nil, "two"}}}}
	q, err := e.query(context.Background(), expr.Request, map[string]any{"$expr": "input.query"}, vars)
	require.NoError(t, err)
	require.Equal(t, "ids=one&ids=two&page=2&q=a+b", q.Encode())
	_, err = e.query(context.Background(), expr.Request, map[string]any{"$expr": "[1,2]"}, vars)
	require.Error(t, err)
}
