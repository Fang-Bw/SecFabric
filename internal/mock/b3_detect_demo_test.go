package mock_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

// Missing opt-ins, stale credentials and mutation probes must not silently remove
// a B3 demonstration or turn its connectivity check into a device change.
func TestB3DemoCredentialsSupportFreshMocksAndReadonlyProbes(t *testing.T) {
	cases := []struct {
		id    string
		probe bool
	}{
		{"apt-sandbox/das-apt", true},
		{"ids-ips/nsfocus-ids-v5-6-r10-f02", true},
		{"ids-ips/nsfocus-nips-v5-6-r11", true},
		{"ids-ips/nsfocus-ads-v4-5-r90-f06", false},
		{"ids-ips/dptech-umc-ads-v5-3-29", true},
		{"ids-ips/venus-ips-v6079", true},
		{"ids-ips/venus-ads-v3-6", false},
		{"apt-sandbox/venus-tar", true},
		{"ndr/qianxin-skyeye-v3-0-14-0", true},
		{"ndr/qianxin-tianyan-platform", true},
		{"edr/qihoo-epp-v10-0-0-08331", true},
		{"edr/topsec-edr", true},
		{"siem/tophant-xsiem", true},
		{"hids/qianxin-cloudlock-v8-0-8", true},
		{"ndr/chaitin-t-answer-ndr", true},
		{"ndr/chaitin-answer-platform-v25-05-001", true},
		{"ndr/sangfor-sip", true},
		{"ndr/sangfor-xdr-apps-api", true},
		{"ndr/sangfor-xdr-v2-0-45", true},
		{"cloud/tencent-csip", true},
	}
	definitions := map[string]*mock.DemoDeviceSpec{}
	for _, definition := range mock.List() {
		definitions[definition.ID] = definition.Demo
	}
	f := testutil.Setup(t)
	packages := registry.New(f.DB, f.Auth, true)
	vault, err := secret.New(bytes.Repeat([]byte{9}, 32))
	require.NoError(t, err)
	exec := executor.New(executor.Options{})
	t.Cleanup(exec.Close)
	devices := device.New(f.DB, f.Auth, packages, vault, exec)
	names := map[string]bool{}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			spec := definitions[tc.id]
			require.NotNil(t, spec, "B3 demo must be explicitly opted in")
			require.Equal(t, tc.probe, spec.Probe)
			require.Equal(t, "b3-detect-demo", spec.Labels["site"])
			path := filepath.Join("../../packages", tc.id)
			pkg, validation := pkgspec.Load(path)
			require.Empty(t, validation.Errors, validation.String())
			_, err := packages.Import(f.Context, path)
			require.NoError(t, err)
			name := spec.Name(pkg)
			require.NotEmpty(t, name)
			require.False(t, names[name], "demo names must be distinct")
			names[name] = true
			for attempt := 0; attempt < 2; attempt++ {
				credential := fmt.Sprintf("fake-b3-demo-credential-%d-0123456789", attempt)
				assertB3DemoProbe(t, f, devices, pkg, spec, credential)
				require.Equal(t, name, spec.Name(pkg), "rotation must preserve device identity")
			}
		})
	}
}

func assertB3DemoProbe(t *testing.T, f testutil.Metadata, devices *device.Service, pkg *pkgspec.Package, spec *mock.DemoDeviceSpec, credential string) {
	t.Helper()
	handler, err := mock.New(pkg.Catalog.Mock, mock.Options{Seed: 42, Credential: credential})
	require.NoError(t, err)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	config, secrets := spec.Credentials(pkg, server.URL, credential)
	require.Equal(t, server.URL, config["base_url"])
	for _, value := range config {
		require.NotEqual(t, credential, value, "generated credential must stay in secret storage")
	}
	result, err := devices.Probe(f.Context, device.ProbeInput{
		PackageName: pkg.Metadata.Name, PackageVersion: pkg.Metadata.Version, Config: config, Secrets: secrets,
	})
	require.NoError(t, err, "demo credentials must satisfy the package schema")
	if spec.Probe {
		require.True(t, result.Success, "%+v", result.Error)
		require.Positive(t, calls.Load(), "probe must exercise the native mock")
		return
	}
	require.False(t, result.Success)
	require.NotNil(t, result.Error)
	require.Equal(t, "SF_MUTATION_REQUIRES_CHANGE", result.Error.Code)
	require.Zero(t, calls.Load(), "ADS probe must send no login or mutation")
}
