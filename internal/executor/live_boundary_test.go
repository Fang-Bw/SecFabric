package executor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestReadOnlyExecutorRejectsMutationBeforeAuthentication(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++ }))
	defer s.Close()
	p := testPackage(sessionAuth())
	p.Operations[0].Kind = "mutation"
	e := New(Options{ReadOnly: true})
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, s.URL), "test.read", nil)
	require.Error(t, err)
	require.Zero(t, calls)
}

func TestSignatureQueryKeyValuesUsesDecodedSortedActualQuery(t *testing.T) {
	e := engine()
	defer e.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	d := testDevice(p, "http://127.0.0.1:1")
	vars := map[string]any{"config": d.Config}
	s, err := e.state(d, vars, context.Background())
	require.NoError(t, err)
	w, err := e.build(context.Background(), s, pkgspec.Request{Method: "GET", Path: "/read", Query: map[string]any{"z": "中文 +&", "a": "", "b": []any{"2", "1"}}}, vars, "request", nil, map[string]any{"page": 0, "size": 5})
	require.NoError(t, err)
	require.Equal(t, "ab2b1page0size5z中文 +&", requestVars(w)["queryKeyValues"])
}
