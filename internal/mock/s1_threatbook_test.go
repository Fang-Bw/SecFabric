package mock_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// Exercises the published package identities and every retained offline case.
// Stale operation references, lost row assertions and missing mock registrations
// must fail before a renamed package reaches the catalog.
func TestS1ThreatBookStandardPackages(t *testing.T) {
	cases := []struct {
		path, product, firmware string
		minCases                int
	}{
		{"ndr/threatbook-tdp", "tdp", "unspecified", 15},
		{"ndr/threatbook-tdp-v3-3-10", "tdp", "3.3.10", 204},
		{"edr/threatbook-onesec-v2-8-2", "onesec", "2.8.2", 54},
		{"apt-sandbox/threatbook-onesandbox-v3", "onesandbox", "v3", 23},
		{"firewall/threatbook-onesig-v2-5-3-20250710", "onesig", "2.5.3 D20250710", 318},
		{"firewall/threatbook-onesig-v2-5-3-20260321", "onesig", "2.5.3 D20260321", 318},
		{"intel/threatbook-ngtip-v5", "ngtip", "v5", 22},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", tc.path))
			require.Empty(t, report.Errors, report.String())
			require.Equal(t, filepath.Base(tc.path), p.Metadata.Name)
			require.Equal(t, tc.product, p.Metadata.Product)
			require.Equal(t, tc.firmware, p.Metadata.ProductVersions)
			require.Equal(t, tc.product, p.Catalog.Product.ID)
			require.GreaterOrEqual(t, len(p.Cases), tc.minCases)
			for _, op := range p.Operations {
				require.Regexp(t, `^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`, op.ID)
				require.True(t, regexp.MustCompile(`[\p{Han}]`).MatchString(op.Title["zh"]), op.ID)
				require.NotEqual(t, op.Title["zh"], op.Title["en"], op.ID)
				require.NotContains(t, op.SourceRef, "AgentFlocks/")
			}
			h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-s1-secret"})
			require.NoError(t, err)
			require.NotNil(t, h)
			result := pkgtest.Run(context.Background(), p, "")
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
			require.True(t, result.Success)
		})
	}
}

// These routes contain verbs in their resource names. The public action must
// distinguish a state change from reading its status or aggregate statistics.
func TestS1ThreatBookActionSemantics(t *testing.T) {
	type contract struct{ id, method, path, kind, title string }
	onesig := []contract{
		{"ha_role.switch", "PUT", "/v3/ha/switching", "mutation", "Switch HA roles"},
		{"ha_config.sync", "POST", "/v3/ha/syncConfig", "mutation", "Synchronize HA configuration"},
		{"device_bypass.set", "POST", "/v3/device/onekeyBypass", "mutation", "Set device bypass mode"},
		{"device_quick_bypass.set", "POST", "/v3/device/quickBypass", "mutation", "Set quick bypass mode"},
		{"multiblock_rule.activate", "POST", "/v3/multiblock/rule/active", "mutation", "Activate coordinated block rules"},
		{"tls_decrypt_policy.apply_batch", "POST", "/v3/tls/decrypt/policy/batch", "mutation", "Apply TLS decryption policy changes in bulk"},
		{"product_issue.submit", "POST", "/v3/product/issue", "mutation", "Send product feedback"},
		{"backup_restore_progress.read", "GET", "/v3/backup/recover/progress", "readonly", "Read backup restoration progress"},
		{"device_upgrade_info.read", "GET", "/v3/device/upgradeInfo", "readonly", "Read device upgrade information"},
	}
	packages := map[string][]contract{
		"firewall/threatbook-onesig-v2-5-3-20250710": onesig,
		"firewall/threatbook-onesig-v2-5-3-20260321": onesig,
		"ndr/threatbook-tdp-v3-3-10": {
			{"uploaded_api_summary.read", "POST", "/api/v1/asset/uploadApi/head", "readonly", "Read uploaded API summary"},
			{"dashboard_block.read", "POST", "/api/v1/dashboard/block", "readonly", "Read blocking statistics"},
			{"dashboard_file_check.read", "POST", "/api/v1/dashboard/fileCheck", "readonly", "Read file inspection statistics"},
			{"ioc_update_status.read", "POST", "/api/v1/ioc-update-status", "readonly", "Read IOC update status"},
			{"host_disposal.set", "POST", "/api/v1/response/resolve-host", "mutation", "Set host disposal status"},
		},
		"edr/threatbook-onesec-v2-8-2": {
			{"file_quarantine.restore", "POST", "/api/saasedr/api/client/v1/actions/resotoreQuarantinedFiles", "mutation", "Restore quarantined files"},
		},
	}
	for name, contracts := range packages {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", name))
			require.Empty(t, report.Errors, report.String())
			for _, expected := range contracts {
				t.Run(expected.id, func(t *testing.T) {
					op, ok := p.Operation(expected.id)
					require.True(t, ok, expected.id)
					require.Equal(t, expected.method, op.Request.Method)
					require.Equal(t, expected.path, op.Request.Path)
					require.Equal(t, expected.kind, op.Kind)
					require.Equal(t, expected.title, op.Title["en"])
				})
			}
		})
	}
}

func TestS1TDPLegacyMergedSurface(t *testing.T) {
	p, report := pkgspec.Load("../../packages/ndr/threatbook-tdp")
	require.Empty(t, report.Errors, report.String())
	for _, id := range []string{"domain.block", "domain.unblock", "compromised_host.list"} {
		_, ok := p.Operation(id)
		require.True(t, ok, id)
	}
	dataset, ok := p.Dataset("intel-compromised-host")
	require.True(t, ok)
	require.Equal(t, "compromised_host.list", dataset.Operation)
}

func TestS1TDPLegacyAuthenticationAndExecution(t *testing.T) {
	p, report := pkgspec.Load("../../packages/ndr/threatbook-tdp")
	require.Empty(t, report.Errors, report.String())
	handler, err := mock.New("ndr/threatbook-tdp", mock.Options{Seed: 42, Credential: "fake-s1-secret"})
	require.NoError(t, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/web/host/getFallHostSumList" {
			require.Equal(t, "fake-s1-secret", r.Header.Get("tdp-authentication"))
			require.Empty(t, r.URL.RawQuery, "host queries must not receive the signing API credentials")
		} else {
			require.Empty(t, r.Header.Get("tdp-authentication"))
			require.Equal(t, "fake-s1-secret", r.URL.Query().Get("api_key"))
			require.NotEmpty(t, r.URL.Query().Get("sign"))
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	d := executor.Device{ID: "s1-legacy", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"api_key": "fake-s1-secret", "signing_secret": "fake-s1-secret"}}
	result, err := e.Invoke(context.Background(), d, "compromised_host.list", map[string]any{})
	require.NoError(t, err)
	require.NotEmpty(t, result.Items)
	for _, id := range []string{"domain.block", "domain.unblock"} {
		result, err = e.Invoke(context.Background(), d, id, map[string]any{"ioc_list": []any{"blocked.example.test"}, "remark": "synthetic lifecycle"})
		require.NoError(t, err)
		require.Equal(t, 200, result.Status)
	}
}

func TestS1TDPSharedRoutesHaveNeutralResourceNames(t *testing.T) {
	p, report := pkgspec.Load("../../packages/ndr/threatbook-tdp-v3-3-10")
	require.Empty(t, report.Errors, report.String())
	for id, path := range map[string]string{
		"machine_asset.list": "/api/v1/machine/list",
		"disposal_log.list":  "/api/v1/disposal/log/list",
		"custom_intel.apply": "/api/v1/intel/action",
	} {
		operation, ok := p.Operation(id)
		require.True(t, ok, id)
		require.Equal(t, path, operation.Request.Path)
	}
}
