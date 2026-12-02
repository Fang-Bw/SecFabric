package executor

import (
	"context"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBodylessHTTPResponsesPermitJSONContentType(t *testing.T) {
	for _, tc := range []struct {
		method string
		status int
		ok     bool
	}{{"DELETE", 204, true}, {"POST", 205, true}, {"HEAD", 200, true}, {"GET", 200, false}} {
		t.Run(tc.method, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
			}))
			defer server.Close()
			p := testPackage(pkgspec.Auth{Type: "none"})
			p.Operations[0].Request.Method = tc.method
			e := engine()
			defer e.Close()
			result, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
			if tc.ok {
				require.NoError(t, err)
				require.Equal(t, "", result.Data)
			} else {
				require.ErrorContains(t, err, "SF_UPSTREAM_PROTOCOL")
			}
		})
	}
}
