package mockvendor

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	venusads "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/venus/ads-v3-6"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestADSProbeNeverSendsMutation(t *testing.T) {
	cases := []struct {
		name        string
		packagePath string
		handler     http.Handler
		config      map[string]any
		credentials map[string]any
	}{
		{
			name: "nsfocus", packagePath: "../../../../../../packages/ids-ips/nsfocus-ads-v4-5-r90-f06",
			handler: New(11, "fake-control-key"), config: map[string]any{},
			credentials: map[string]any{"api_key": "fake-control-key"},
		},
		{
			name: "venus", packagePath: "../../../../../../packages/ids-ips/venus-ads-v3-6",
			handler: venusads.New(11, "fake-control-password"), config: map[string]any{"username": "fixture-user"},
			credentials: map[string]any{"password": "fake-control-password"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertMutationProbeBlocked(t, tc.packagePath, tc.handler, tc.config, tc.credentials)
		})
	}
}

func assertMutationProbeBlocked(t *testing.T, packagePath string, handler http.Handler, config, credentials map[string]any) {
	t.Helper()
	p, validation := pkgspec.Load(packagePath)
	require.Empty(t, validation.Errors)
	require.Empty(t, p.Probe.Input)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	config["base_url"] = server.URL
	ex := executor.New(executor.Options{})
	defer ex.Close()

	// Even a direct executor caller cannot send the empty probe input.
	_, err := ex.Invoke(context.Background(), executor.Device{ID: "ads-probe", PackageRef: p, Config: config, Secret: credentials}, p.Probe.Operation, p.Probe.Input)
	require.ErrorContains(t, err, "SF_INPUT_INVALID")
	require.Zero(t, requests.Load())

	// The actual device probe has the stronger readonly-operation guard.
	metadata := testutil.Setup(t)
	packages := registry.New(metadata.DB, metadata.Auth, true)
	_, err = packages.Import(metadata.Context, packagePath)
	require.NoError(t, err)
	vault, err := secret.New(bytes.Repeat([]byte{9}, 32))
	require.NoError(t, err)
	service := device.New(metadata.DB, metadata.Auth, packages, vault, ex)
	result, err := service.Probe(metadata.Context, device.ProbeInput{PackageName: p.Metadata.Name, PackageVersion: p.Metadata.Version, Config: config, Secrets: credentials})
	require.NoError(t, err)
	require.False(t, result.Success)
	require.NotNil(t, result.Error)
	require.Equal(t, "SF_MUTATION_REQUIRES_CHANGE", result.Error.Code)
	require.Zero(t, requests.Load())
}
