package mockvendor

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAuthenticationAndInventory(t *testing.T) {
	handler := New(7, "fake-b3-key")
	denied := httptest.NewRecorder()
	handler.ServeHTTP(denied, httptest.NewRequest(http.MethodPost, "/openapi/asset/list", strings.NewReader(`{"offset":0,"limit":1}`)))
	require.Equal(t, http.StatusUnauthorized, denied.Code)
	req := httptest.NewRequest(http.MethodPost, "/openapi/asset/list", strings.NewReader(`{"offset":0,"limit":1}`))
	req.Header.Set("apikey", "fake-b3-key")
	ok := httptest.NewRecorder()
	handler.ServeHTTP(ok, req)
	require.Equal(t, http.StatusOK, ok.Code)
	require.Contains(t, ok.Body.String(), "192.0.2.61")
}
