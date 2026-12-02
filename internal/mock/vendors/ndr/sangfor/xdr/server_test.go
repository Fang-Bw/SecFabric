package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestPackageContract(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-apps-api")
	require.Empty(t, report.Errors)
	require.GreaterOrEqual(t, len(p.Operations), 83)
	require.GreaterOrEqual(t, len(p.Interfaces), 83)
}

func TestPackageOfflineCases(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-apps-api")
	require.Empty(t, report.Errors, report.String())
	result := pkgtest.Run(context.Background(), p, "")
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
	}
	require.True(t, result.Success)
}

func TestMockRejectsMissingAuthentication(t *testing.T) {
	w := httptest.NewRecorder()
	New(42, "fake-test-key").ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/unrecognized", nil))
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestSignedPackageRequestsAgainstIndependentMock(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-apps-api")
	require.Empty(t, report.Errors)
	for _, c := range p.Cases {
		if c.Operation == "" || !c.Expect.Success {
			continue
		}
		t.Run(c.Name, func(t *testing.T) {
			key := "fake-sangfor-key"
			if password, ok := c.Secret["password"].(string); ok {
				key = password
			}
			server := httptest.NewServer(New(87, key))
			defer server.Close()
			config := map[string]any{}
			for k, v := range c.Config {
				config[k] = v
			}
			config["base_url"] = server.URL
			ex := executor.New(executor.Options{})
			defer ex.Close()
			result, err := ex.Invoke(context.Background(), executor.Device{ID: c.Name, PackageRef: p, Config: config, Secret: c.Secret}, c.Operation, c.Input)
			require.NoError(t, err)
			require.Equal(t, 200, result.Status)
		})
	}
}
