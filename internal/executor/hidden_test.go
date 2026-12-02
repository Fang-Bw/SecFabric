package executor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestHiddenOperationsAreRejectedBeforeAuthentication(t *testing.T) {
	for _, status := range []string{"suggested", "confirmed"} {
		t.Run(status, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				writeJSON(w, map[string]any{"credential": "fake-sensitive-result"})
			}))
			defer server.Close()
			p := testPackage(pkgspec.Auth{Type: "none"})
			p.Interfaces = []pkgspec.InterfaceClassification{{Operation: "test.read", Class: "hidden", Status: status, FieldSource: "none"}}
			e := engine()
			defer e.Close()
			result, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
			var denied *Error
			require.ErrorAs(t, err, &denied)
			require.Equal(t, "SF_OPERATION_NOT_FOUND", denied.Code)
			require.Nil(t, result.Data)
			require.Zero(t, calls.Load())
		})
	}
}
