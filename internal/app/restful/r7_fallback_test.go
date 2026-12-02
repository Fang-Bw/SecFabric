package restful

import (
	"encoding/json"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestR7ReservedPrefixCaseVariantsReturnJSON404(t *testing.T) {
	for _, path := range []string{"/API", "/OAPI", "/Api/v1/missing", "/oApI/missing", "/api/../missing", "/OAPI//missing"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			notFound().ServeHTTP(response, httptest.NewRequest("GET", path, nil))
			require.Equal(t, 404, response.Code)
			require.Contains(t, response.Header().Get("Content-Type"), "application/json")
			var body map[string]any
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
			require.Equal(t, "SF_NOT_FOUND", body["code"])
			require.Contains(t, body, "requestId")
		})
	}
}

func TestR7LiveReservedFallbackUsesJSON404(t *testing.T) {
	db, err := dal.Open(dal.Config{DataDir: t.TempDir()})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = pool.Close() })
	config := DefaultConfig()
	config.DataDir = t.TempDir()
	app, err := New(config, db)
	require.NoError(t, err)
	t.Cleanup(app.Close)
	server := httptest.NewServer(boundServerHandler(t, app))
	t.Cleanup(server.Close)
	for _, path := range []string{"/API", "/OAPI", "/Api/v1/auth/login", "/oApI/v1/missing", "/api/../missing", "/OAPI//missing"} {
		response, err := server.Client().Get(server.URL + path)
		require.NoError(t, err)
		require.Equal(t, http.StatusNotFound, response.StatusCode, path)
		require.Contains(t, response.Header.Get("Content-Type"), "application/json")
		var body map[string]any
		require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
		require.NoError(t, response.Body.Close())
		require.Equal(t, "SF_NOT_FOUND", body["code"])
		require.NotEmpty(t, body["requestId"])
	}
	// HEAD requests succeed on SPA index and remain 404 on reserved API paths.
	for _, tc := range []struct {
		path string
		code int
	}{
		{"/", http.StatusOK},
		{"/devices", http.StatusOK},
		{"/api/v1/missing", http.StatusNotFound},
	} {
		req, err := http.NewRequest(http.MethodHead, server.URL+tc.path, nil)
		require.NoError(t, err)
		resp, err := server.Client().Do(req)
		require.NoError(t, err)
		require.Equal(t, tc.code, resp.StatusCode, tc.path)
		require.NoError(t, resp.Body.Close())
	}
}
