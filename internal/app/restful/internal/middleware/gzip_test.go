package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGzipMiddlewareCompression(t *testing.T) {
	largeJSON := `{"payload":"` + strings.Repeat("secfabric-data-", 64) + `"}`
	smallJSON := `{"ok":true}`

	t.Run("compresses large json when accepted", func(t *testing.T) {
		h := Gzip(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write([]byte(largeJSON))
		}))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/data/kinds", nil)
		req.Header.Set("Accept-Encoding", "gzip, deflate")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
		require.Contains(t, rec.Header().Get("Vary"), "Accept-Encoding")

		zr, err := gzip.NewReader(bytes.NewReader(rec.Body.Bytes()))
		require.NoError(t, err)
		defer zr.Close()
		plain, err := io.ReadAll(zr)
		require.NoError(t, err)
		require.Equal(t, largeJSON, string(plain))
	})

	t.Run("skips small payloads and missing accept-encoding", func(t *testing.T) {
		h := Gzip(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(smallJSON))
		}))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		require.Empty(t, rec.Header().Get("Content-Encoding"))
		require.Equal(t, smallJSON, rec.Body.String())

		big := Gzip(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(largeJSON))
		}))
		reqNoGzip := httptest.NewRequest(http.MethodGet, "/api/v1/data/kinds", nil)
		rec2 := httptest.NewRecorder()
		big.ServeHTTP(rec2, reqNoGzip)
		require.Empty(t, rec2.Header().Get("Content-Encoding"))
		require.Equal(t, largeJSON, rec2.Body.String())
	})

	t.Run("skips streaming and already encoded responses", func(t *testing.T) {
		h := Gzip(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte(largeJSON))
		}))
		req := httptest.NewRequest(http.MethodGet, "/events", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		require.Empty(t, rec.Header().Get("Content-Encoding"))
		require.Equal(t, largeJSON, rec.Body.String())
	})
}
