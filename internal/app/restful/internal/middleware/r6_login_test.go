package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR6LoginPairThrottlePreservesOtherSourcesAndAccounts(t *testing.T) {
	guard := New(nil)
	reached := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	handler := Base(guard.ForRoute("POST", "/api/v1/auth/login", reached))
	request := func(ip, account string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"username":"`+account+`","password":"fake-password"}`))
		r.RemoteAddr = ip + ":1234"
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	for range 5 {
		require.Equal(t, 204, request("192.0.2.1", "victim").Code)
	}
	denied := request("192.0.2.1", "victim")
	require.Equal(t, 429, denied.Code, "pair bucket must stop a single source before default account lock")
	require.Equal(t, "12", denied.Header().Get("Retry-After"))
	require.Equal(t, 204, request("192.0.2.2", "victim").Code)
	require.Equal(t, 204, request("192.0.2.1", "other-account").Code)
}

func TestR6LoginPeekPreservesBodyLimits(t *testing.T) {
	handler := Base(New(nil).ForRoute("POST", "/api/v1/auth/login", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })))
	r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(strings.Repeat("x", 65537)))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	require.Equal(t, 413, w.Code)
	require.Contains(t, w.Body.String(), "SF_REQUEST_TOO_LARGE")
}
