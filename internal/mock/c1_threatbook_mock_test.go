package mock_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestC1ThreatBookAuthenticatedProbes(t *testing.T) {
	for _, id := range []string{"ndr/threatbook-tdp-v3-3-10", "edr/threatbook-onesec-v2-8-2", "apt-sandbox/threatbook-onesandbox-v3"} {
		t.Run(id, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", id))
			require.Empty(t, report.Errors, report.String())
			h, err := mock.New(id, mock.Options{Seed: 42, Credential: "fake-c1-mock-secret"})
			require.NoError(t, err)
			srv := httptest.NewServer(h)
			t.Cleanup(srv.Close)
			e := executor.New(executor.Options{})
			t.Cleanup(e.Close)
			d := executor.Device{ID: id, PackageRef: p, Config: map[string]any{"base_url": srv.URL, "tls_verify": true}, Secret: map[string]any{"api_key": "fake-c1-mock-secret", "signing_secret": "fake-c1-mock-secret"}}
			result, err := e.Invoke(context.Background(), d, p.Probe.Operation, p.Probe.Input)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, result.Status)
			d.Secret["api_key"] = "fake-wrong-key"
			_, err = e.Invoke(context.Background(), d, p.Probe.Operation, p.Probe.Input)
			require.ErrorContains(t, err, "SF_UPSTREAM_FORBIDDEN")
			req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			require.NotEqual(t, http.StatusOK, w.Code)
		})
	}
}
