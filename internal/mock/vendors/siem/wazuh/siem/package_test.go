package mockvendor

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestPackageContract(t *testing.T) {
	p, r := pkgspec.Load("../../../../../../packages/siem/wazuh-siem")
	require.Empty(t, r.Errors)
	require.NotNil(t, p)
	result := pkgtest.Run(context.Background(), p, "")
	require.NotEmpty(t, result.Cases)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
	}
}
func TestVendorMockRequiresAuthentication(t *testing.T) {
	p, r := pkgspec.Load("../../../../../../packages/siem/wazuh-siem")
	require.Empty(t, r.Errors)
	s := httptest.NewServer(New(52, "fake-siem-password"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	_, err := e.Invoke(context.Background(), executor.Device{ID: "fixture", PackageRef: p, Config: map[string]any{"base_url": s.URL, "username": "demo", "tls_verify": true}, Secret: map[string]any{"password": "wrong", "api_key": "wrong", "api_token": "wrong"}}, "alerts.list", map[string]any{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "SF_UPSTREAM_FORBIDDEN")
}

func TestVendorMockFeedsMappedReads(t *testing.T) {
	p, r := pkgspec.Load("../../../../../../packages/siem/wazuh-siem")
	require.Empty(t, r.Errors)
	s := httptest.NewServer(New(52, "fake-siem-password"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "fixture", PackageRef: p, Config: map[string]any{"base_url": s.URL, "username": "demo", "tls_verify": true, "agent_id": "052"}, Secret: map[string]any{"password": "fake-siem-password", "api_key": "fake-siem-password", "api_token": "fake-siem-password"}}
	for _, ds := range p.Datasets {
		result, err := e.Invoke(context.Background(), d, ds.Operation, nil)
		require.NoError(t, err, ds.ID)
		require.NotEmpty(t, result.Items, ds.ID)
		for _, row := range result.Items {
			normalized, err := ds.Normalize(context.Background(), row)
			require.NoError(t, err, ds.ID)
			if ds.Kind == "alert" {
				require.EqualValues(t, 2, normalized["severity"], "mock rule level 8 must normalize to medium severity")
			}
		}
	}
	_, err := runner.New(e).Execute(context.Background(), d, "device.health", nil, 0)
	require.NoError(t, err)
}
