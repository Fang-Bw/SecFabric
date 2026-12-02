package sangformock_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	xdr "github.com/JimWen/secfabric/internal/mock/vendors/ndr/sangfor/xdr"
	xdrv2 "github.com/JimWen/secfabric/internal/mock/vendors/ndr/sangfor/xdr-v2-0-45"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestSignedDatesUseUTCProtocolFormat(t *testing.T) {
	for _, tc := range []struct {
		product   string
		operation string
		handler   http.Handler
	}{
		{product: "xdr-apps-api", operation: "asset.list", handler: xdr.New(17, "fake-sangfor-key")},
		{product: "xdr-v2-0-45", operation: "asset.list", handler: xdrv2.New(17, "fake-sangfor-key")},
	} {
		t.Run(tc.product, func(t *testing.T) {
			p, report := pkgspec.Load("../../../../../packages/ndr/sangfor-" + tc.product)
			require.Empty(t, report.Errors)
			var transmittedDate string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				transmittedDate = r.Header.Get("sign-date")
				tc.handler.ServeHTTP(w, r)
			}))
			defer server.Close()
			ex := executor.New(executor.Options{Expressions: expr.New(expr.Options{Now: func() time.Time {
				return time.Date(2026, 10, 9, 6, 33, 44, 0, time.FixedZone("fixture", 8*60*60))
			}})})
			defer ex.Close()
			_, err := ex.Invoke(context.Background(), executor.Device{ID: "date-format", PackageRef: p,
				Config: map[string]any{"base_url": server.URL, "access_key": "fake-access"},
				Secret: map[string]any{"secret_key": "fake-sangfor-key"}}, tc.operation, map[string]any{})
			require.NoError(t, err)
			require.Equal(t, "20261008T223344Z", transmittedDate)
		})
	}
}
