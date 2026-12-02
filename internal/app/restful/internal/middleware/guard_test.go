package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUndeclaredRoutesDenyAndMetadataIsBounded(t *testing.T) {
	guard := New(nil)
	reached := false
	h := Base(guard.ForRoute("GET", "/unregistered", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true })))
	request := httptest.NewRequest("GET", "/unregistered", nil)
	request.Header.Set("X-Request-ID", "invalid request id")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	require.Equal(t, 403, response.Code)
	require.False(t, reached)
	require.NotEqual(t, "invalid request id", response.Header().Get("X-Request-ID"))
	require.Contains(t, response.Body.String(), "SF_FORBIDDEN")
	request.RemoteAddr = "[::1]:1234"
	request.Header.Set("X-Forwarded-For", "192.0.2.5")
	require.Equal(t, "::1", clientIP(request))
}
