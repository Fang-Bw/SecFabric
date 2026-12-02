package main

import (
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCMDBGatewayProxyRewritesOnlyHeadersAndCannotRedirect(t *testing.T) {
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		require.Equal(t, "/api/v3/biz/search/0?test=1", r.URL.String())
		require.Equal(t, "fake-reader", r.Header.Get("BK_User"))
		require.Equal(t, "0", r.Header.Get("HTTP_BLUEKING_SUPPLIER_ID"))
		require.Empty(t, r.Header.Get("X-Bkapi-Authorization"))
		w.Header().Set("Location", "http://127.0.0.1:8080/forbidden")
		w.WriteHeader(302)
	}))
	defer upstream.Close()
	guard, err := newOutbound([]string{upstream.URL})
	require.NoError(t, err)
	defer guard.transport.CloseIdleConnections()
	handler, err := cmdbGateway(guard, upstream.URL, "fake-reader", "0")
	require.NoError(t, err)
	req := httptest.NewRequest("POST", "http://test.invalid/api/v3/biz/search/0?test=1", nil)
	req.Header.Set("X-Bkapi-Authorization", "fake-secret")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	require.Equal(t, 502, res.Code)
	require.Empty(t, res.Header().Get("Location"))
	require.Equal(t, 1, calls)
	for _, path := range []string{"/not-cmdb", "http://127.0.0.1:8080/forbidden"} {
		res = httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
		require.Equal(t, 403, res.Code)
	}
	require.Equal(t, 1, calls)
	_, err = cmdbGateway(guard, "http://127.0.0.1:8080", "fake-reader", "0")
	require.Error(t, err)
}
