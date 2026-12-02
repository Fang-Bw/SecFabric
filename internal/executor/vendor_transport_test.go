package executor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestOperationNoAuthIsolatedFromConnectorCredentials(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	var leaked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/login" {
			writeJSON(w, map[string]any{"code": 0, "token": "fake-session"})
			return
		}
		for _, h := range []string{"Authorization", "Cookie", "X-Session", "X-Connector-Secret"} {
			if r.Header.Get(h) != "" {
				leaked = append(leaked, h)
			}
		}
		writeJSON(w, map[string]any{"ok": true})
	}))
	defer server.Close()
	p := testPackage(sessionAuth())
	p.Connector.HTTP.Headers = map[string]any{"X-Connector-Secret": "${secret.password}"}
	require.NoError(t, json.Unmarshal([]byte(`{"id":"public.read","auth":"none","kind":"readonly","input":{"type":"object"},"request":{"method":"GET","path":"/public","headers":{"Accept":"application/json"}},"response":{"data":"resp.body"}}`), &p.Operations[0]))
	e := engine()
	defer e.Close()
	result, err := e.Invoke(context.Background(), testDevice(p, server.URL), "public.read", nil)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"ok": true}, result.Data)
	require.Equal(t, []string{"/public"}, paths, "operation-local authentication must not start a connector session")
	require.Empty(t, leaked, "connector-wide credentials must not reach explicitly unauthenticated operation")
	_, err = e.Invoke(context.Background(), testDevice(p, server.URL), "public.read", nil)
	require.NoError(t, err)
	require.Equal(t, "session", p.Connector.Auth.Type, "auth override must not mutate shared package")
}

func TestBodyPaginationAdvancesWithoutQueryParameters(t *testing.T) {
	var mu sync.Mutex
	bodies := []map[string]any{}
	queries := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		bodies = append(bodies, body)
		queries = append(queries, r.URL.RawQuery)
		mu.Unlock()
		writeJSON(w, map[string]any{"items": []any{map[string]any{"page": body["pageNo"]}}, "total": 2})
	}))
	defer server.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	require.NoError(t, json.Unmarshal([]byte(`{"id":"pages","kind":"readonly","input":{"type":"object"},"request":{"method":"POST","path":"/pages","body":{"pageNo":"${input.pageNo}","pageSize":"${input.pageSize}"}},"response":{"items":"resp.body.items","total":"resp.body.total"},"pagination":{"type":"page","in":"body","pageParam":"pageNo","limitParam":"pageSize","pageSize":1}}`), &p.Operations[0]))
	e := engine()
	defer e.Close()
	result, err := e.Invoke(context.Background(), testDevice(p, server.URL), "pages", nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 2)
	require.Equal(t, []string{"", ""}, queries)
	require.Equal(t, []map[string]any{{"pageNo": float64(1), "pageSize": float64(1)}, {"pageNo": float64(2), "pageSize": float64(1)}}, bodies)
}
