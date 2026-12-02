package sangfor

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNativeVersionsRejectUnprovenRoutes(t *testing.T) {
	for _, tt := range []struct{ version, method, path string }{
		{"45", "GET", "/api/v1/namespaces/public/whiteblacklist"},
		{"35r1", "GET", "/api/v1/namespaces/public/ipgroups"},
		{"35r1", "POST", "/api/batch/v1/namespaces/public/whiteblacklist"},
		{"95", "POST", "/api/v1/namespaces/public/whiteblacklist"},
	} {
		t.Run(tt.version+tt.path, func(t *testing.T) {
			h := NewVersion(tt.version, 42, "fake-r13a-password")
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(`[]`))
			req.AddCookie(&http.Cookie{Name: "token", Value: "fake-af-session-42"})
			result := httptest.NewRecorder()
			h.ServeHTTP(result, req)
			require.Equal(t, http.StatusNotFound, result.Code)
		})
	}
}
