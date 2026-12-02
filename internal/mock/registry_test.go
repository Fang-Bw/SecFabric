package mock

import (
	"context"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryMatchesCatalogAndStartsEveryDemo(t *testing.T) {
	paths, err := filepath.Glob("../../packages/demo/*/package.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	expected := []string{}
	for _, path := range paths {
		p, r := pkgspec.Load(filepath.Dir(path))
		require.Empty(t, r.Errors)
		expected = append(expected, p.Catalog.Mock)
	}
	actual := []string{}
	for _, d := range List() {
		if !strings.HasPrefix(d.ID, "demo/") {
			continue
		}
		actual = append(actual, d.ID)
		p, r := pkgspec.Load("../../packages/" + d.ID)
		require.Empty(t, r.Errors)
		require.Equal(t, d.ID, p.Catalog.Mock)
		h, err := New(d.ID, Options{Seed: 42, Credential: "fake-registry-key"})
		require.NoError(t, err)
		server := httptest.NewServer(h)
		defer server.Close()
		e := executor.New(executor.Options{})
		defer e.Close()
		secret := map[string]any{"credential": "fake-registry-key", "password": "fake-registry-key"}
		_, err = e.Invoke(context.Background(), executor.Device{ID: d.ID, PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secret: secret}, "system.info", nil)
		require.NoError(t, err, d.ID)
		require.NotEmpty(t, d.Auth)
		require.NotEmpty(t, d.Pagination)
		require.NotEmpty(t, d.Faults)
	}
	require.ElementsMatch(t, expected, actual)
	_, err = New("unknown", Options{Credential: "fake-key"})
	require.Error(t, err)
	_, err = New("hids", Options{})
	require.Error(t, err, "empty credentials must be rejected")
}
func TestFaultModesAndCancellation(t *testing.T) {
	for mode, want := range map[string]int{"error": 503, "rate-limit": 429} {
		h, err := New("hids", Options{Credential: "fake-key", Fault: mode})
		require.NoError(t, err)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/health", nil))
		require.Equal(t, want, rr.Code)
		if want == 429 {
			require.Equal(t, "1", rr.Header().Get("Retry-After"))
		}
	}
	_, err := New("hids", Options{Credential: "fake-key", Fault: "unknown"})
	require.Error(t, err)
	h, err := New("hids", Options{Credential: "fake-key", Fault: "delay"})
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	h.handler = http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil).WithContext(ctx))
	require.False(t, called, "cancellation must bypass the delayed handler")
	require.Empty(t, response.Body.String())
}

func TestRegistryMetadataCannotBeMutatedAndFaultsAreJSON(t *testing.T) {
	original := List()
	definitions := List()
	for i := range definitions {
		for _, values := range [][]string{definitions[i].Auth, definitions[i].Pagination, definitions[i].Capabilities, definitions[i].Datasets, definitions[i].Faults} {
			if len(values) > 0 {
				values[0] = "changed"
			}
		}
	}
	unchanged := List()
	// Runtime constructors cannot be compared with reflect.DeepEqual. Their
	// independently cloned metadata is covered by TestDemoSpecificationMetadataIsCallerOwned.
	for i := range original {
		original[i].Demo = nil
		unchanged[i].Demo = nil
	}
	require.Equal(t, original, unchanged)
	h, err := New("demo/demo-firewall", Options{Credential: "fake-key", Fault: "error"})
	require.NoError(t, err)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest("GET", "/health", nil))
	require.Equal(t, "application/json", response.Header().Get("Content-Type"))
	require.NotContains(t, response.Body.String(), "fake-key")
}

func TestRegistryAcceptsPackageCatalogKeysBeyondDemo(t *testing.T) {
	old := entries
	t.Cleanup(func() { entries = old })
	entries = append(entries, registration{Definition: Definition{ID: "firewall/test-vendor"}, build: func(Options) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	}})
	server, err := New("firewall/test-vendor", Options{Credential: "fake-key"})
	require.NoError(t, err)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequest("GET", "/health", nil))
	require.Equal(t, http.StatusNoContent, response.Code)
}
