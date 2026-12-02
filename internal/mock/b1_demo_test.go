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

func TestB1DemoSpecifications(t *testing.T) {
	// Freeze historical acceptance membership independently of public display tags.
	packages := map[string]string{
		"alienvault-otx-v1":                    "b1-intel-demo",
		"chaitin-cloudatlas":                   "b1-intel-demo",
		"chaitin-dsensor-vds-s-h-40-25-07-001": "b1-intel-demo",
		"cisa-kev-v1":                          "b1-intel-demo",
		"crowdsec-security-engine":             "b1-intel-demo",
		"filigran-opencti":                     "b1-intel-demo",
		"first-epss-v1":                        "b1-intel-demo",
		"fofa-network-space-mapper":            "b1-intel-demo",
		"misp-misp":                            "b1-intel-demo",
		"nist-nvd-v2":                          "b1-intel-demo",
		"qianxin-hunter-public":                "b1-intel-demo",
		"qianxin-hunter-v23-1":                 "b1-intel-demo",
		"shodan-internetdb-v1":                 "b1-intel-demo",
		"tencent-tix-saas":                     "b1-intel-demo",
		"thehive-cortex":                       "b1-intel-demo",
		"threatbook-claudsandbox-v3":           "b1-intel-demo",
		"threatbook-cloudapi-v3":               "b1-intel-demo",
		"threatbook-hfish":                     "b1-intel-demo",
		"threatbook-ngtip-v5":                  "b1-intel-demo",
		"threatbook-tdp":                       "s1-threatbook-demo",
		"threatbook-tip-v4":                    "b1-intel-demo",
	}
	definitions := map[string]mock.Definition{}
	for _, definition := range mock.List() {
		definitions[definition.ID] = definition
	}
	covered := 0
	names := map[string]bool{}
	paths, err := filepath.Glob("../../packages/*/*/package.yaml")
	require.NoError(t, err)
	for _, path := range paths {
		pkg, report := pkgspec.Load(filepath.Dir(path))
		require.Empty(t, report.Errors, report.String())
		site, included := packages[pkg.Metadata.Name]
		if !included {
			continue
		}
		covered++
		t.Run(filepath.Base(filepath.Dir(path)), func(t *testing.T) {
			spec := definitions[pkg.Catalog.Mock].Demo
			require.NotNil(t, spec, "each B1 simulator has a self-contained demo")
			name := spec.Name(pkg)
			require.NotEmpty(t, name)
			require.False(t, names[name], "demo identities must remain distinct")
			names[name] = true
			require.Equal(t, name, spec.Name(pkg), "restart preserves device identity")
			require.Equal(t, site, spec.Labels["site"])
			probe, ok := pkg.Operation(pkg.Probe.Operation)
			require.True(t, ok)
			require.Equal(t, probe.Kind == "readonly", spec.Probe, "probe declaration must match the actual operation")
			assertB1DemoCredentialOwnership(t, pkg, spec)
		})
	}
	require.Equal(t, 21, covered, "B1's 22 original packages, with its two legacy TDP packages merged by S1")
}

func TestB1ConfiguredIntelligenceProbes(t *testing.T) {
	for _, tc := range []struct{ name, target, request string }{
		{"alienvault-otx-v1", "192.0.2.123", "/indicators/IPv4/192.0.2.123/general"},
		{"shodan-internetdb-v1", "192.0.2.123", "/192.0.2.123"},
		{"first-epss-v1", "CVE-2099-1234", "/data/v1/epss?cve=CVE-2099-1234&limit=1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg, report := pkgspec.Load(filepath.Join("../../packages/intel", tc.name))
			require.Empty(t, report.Errors, report.String())
			handler, err := mock.New(pkg.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-b1-probe-credential"})
			require.NoError(t, err)
			requests := make(chan string, 4)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests <- r.URL.RequestURI()
				handler.ServeHTTP(w, r)
			}))
			t.Cleanup(server.Close)
			exec := executor.New(executor.Options{})
			t.Cleanup(exec.Close)
			device := executor.Device{ID: tc.name, PackageRef: pkg, Config: map[string]any{"base_url": server.URL, "tls_verify": true, "probe_target": tc.target}}
			result, err := exec.Invoke(context.Background(), device, pkg.Probe.Operation, pkg.Probe.Input, executor.WithLimit(1))
			require.NoError(t, err, "probe must consume the configured IOC rather than a literal template")
			require.Equal(t, http.StatusOK, result.Status)
			require.Equal(t, tc.request, <-requests)
		})
	}
}

func assertB1DemoCredentialOwnership(t *testing.T, pkg *pkgspec.Package, spec *mock.DemoDeviceSpec) {
	t.Helper()
	config, secrets := spec.Credentials(pkg, "http://example.invalid", "fake-b1-demo-first-credential")
	freshConfig, freshSecrets := spec.Credentials(pkg, "http://example.invalid", "fake-b1-demo-second-credential")
	require.Equal(t, "http://example.invalid", config["base_url"])
	for key, value := range secrets {
		require.NotContains(t, config, key, "secret fields cannot enter public configuration")
		if value == "fake-b1-demo-first-credential" {
			require.Equal(t, "fake-b1-demo-second-credential", freshSecrets[key])
		}
	}
	config["base_url"] = "changed"
	secrets["caller-owned"] = true
	require.Equal(t, "http://example.invalid", freshConfig["base_url"])
	require.NotContains(t, freshSecrets, "caller-owned")
}
