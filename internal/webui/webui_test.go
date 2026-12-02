package webui

import (
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"testing"
)

func TestEmbeddedSPAFallbackAndCaching(t *testing.T) {
	for _, path := range []string{"/", "/system/users", "/index.html"} {
		response := httptest.NewRecorder()
		Handler().ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		require.Equal(t, 200, response.Code)
		require.Contains(t, response.Body.String(), "<html")
		require.Contains(t, response.Header().Get("Cache-Control"), "no-store")
	}
	for _, path := range []string{"/api/missing", "/oapi/missing", "/healthz/nope", "/readyz/nope", "/assets/missing.js"} {
		response := httptest.NewRecorder()
		Handler().ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		require.Equal(t, 404, response.Code)
	}
	response := httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest("HEAD", "/", nil))
	require.Equal(t, 200, response.Code)
	require.Empty(t, response.Body.String())
	response = httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest("POST", "/system/users", nil))
	require.Equal(t, 404, response.Code)
}
