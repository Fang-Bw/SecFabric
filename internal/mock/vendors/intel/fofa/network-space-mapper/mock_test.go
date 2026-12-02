package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIndependentMockContract(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/fofa-network-space-mapper")
	require.Empty(t, report.Errors)
	s := httptest.NewServer(New(71, "fake-domestic-key"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	for _, c := range p.Cases {
		if c.Operation == "" || p.IsHidden(c.Operation) {
			continue
		}
		cfg := map[string]any{}
		for k, v := range c.Config {
			cfg[k] = v
		}
		cfg["base_url"] = s.URL
		d := executor.Device{ID: "fixture", PackageRef: p, Config: cfg, Secret: c.Secret}
		_, err := e.Invoke(context.Background(), d, c.Operation, c.Input)
		require.NoError(t, err, c.Name)
		bad := map[string]any{}
		for k := range c.Secret {
			bad[k] = "wrong-fake-key"
		}
		d.Secret = bad
		_, err = e.Invoke(context.Background(), d, c.Operation, c.Input)
		require.Error(t, err, c.Name)
	}
}
func TestMockRejectsUnknownRouteAndMalformedInput(t *testing.T) {
	h := New(71, "fake-domestic-key")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/unknown", nil))
	require.Equal(t, 404, w.Code)
	r := httptest.NewRequest("GET", "/search/all?key=fake-domestic-key&qbase64=aXA9IjE5Mi4wLjIuNzEi&page=1&size=100&fields=host,ip,port,protocol", strings.NewReader(""))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, 400, w.Code)
}
