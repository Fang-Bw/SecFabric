package mock_test

import (
	"context"
	"fmt"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/mock"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// Method counts include explicitly hidden interfaces; unsupported transports must
// stay hidden and are documented per package rather than faked as JSON requests.
var b4AssetIDPackages = map[string]int{
	"vuln/aliyun-sas-vulnerability-management": 12,
	"identity/tencent-bh":                      6,
	"gateway/das-gateway-v3":                   2,
	"edr/dptech-eds":                           2,
	"gateway/leadsec-tam":                      2,
	"vuln/infobyte-faraday-v5-22":              7,
	"vuln/huoxian-dongtai-iast":                12,
	"cloud/anyi-cloud-native-security":         10,
	"identity/zhizhangyi-mbs":                  11,
	"vuln/nsfocus-rsas-v6-0r04f04sp09":         42,
	"vuln/chaitin-cloudwalker":                 6,
	"vuln/chaitin-jianwei-vuln":                33,
	"siem/das-dbaudit":                         4,
	"identity/jumpserver-bastionhost-v4-10-16": 4,
	"vuln/owasp-dependency-track-sca-v5-0":     5,
	"vuln/defectdojo-defectdojo":               6,
	"asset/qianxin-caasm-v1":                   12,
	"vuln/qianxin-vs-secvss3600":               8,
}

func TestB4AssetIDPackages(t *testing.T) {
	for name, count := range b4AssetIDPackages {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", name))
			require.Empty(t, report.Errors, report.String())
			require.GreaterOrEqual(t, len(p.Operations), count)
			require.Len(t, p.Interfaces, len(p.Operations))
			for _, op := range p.Operations {
				require.Contains(t, op.SourceRef, "octobus@fe5f59b:services/")
			}
			for _, entry := range p.Interfaces {
				require.Equal(t, "confirmed", entry.Status)
				require.NotEmpty(t, entry.Note)
			}
			result := pkgtest.Run(context.Background(), p, "")
			require.NotEmpty(t, result.Cases)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

// Every visible method must work through its registered mock; wrong credentials
// must fail before a fixture is returned. This is separate from ordered stubs.
func TestB4AssetIDRegisteredMocks(t *testing.T) {
	checked := 0
	for name := range b4AssetIDPackages {
		checked++
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", name))
			require.Empty(t, report.Errors, report.String())
			handler, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 41, Credential: "fake-b4-credential"})
			require.NoError(t, err)
			server := httptest.NewServer(handler)
			defer server.Close()
			for _, c := range p.Cases {
				if c.Operation == "" || !c.Expect.Success {
					continue
				}
				t.Run(c.Operation, func(t *testing.T) {
					e := executor.New(executor.Options{})
					defer e.Close()
					copy := *p
					copy.Connector.HTTP.BaseURL = server.URL
					d := executor.Device{ID: c.Operation, PackageRef: &copy, Config: c.Config, Secret: c.Secret}
					result, err := e.Invoke(context.Background(), d, c.Operation, c.Input)
					require.NoError(t, err)
					require.Equal(t, 200, result.Status)
					op, _ := p.Operation(c.Operation)
					if op.Auth == "none" {
						return
					}
					secret := maps.Clone(c.Secret)
					secret["credential"] = "fake-wrong-credential"
					d.Secret = secret
					d.ID += "-bad"
					_, err = e.Invoke(context.Background(), d, c.Operation, c.Input)
					require.Error(t, err, "mock must authenticate requests")
				})
			}
		})
	}
	require.Equal(t, 18, checked, "registered mock coverage must not depend on catalog display tags")
}

func TestB4LeadsecOwnedMutation(t *testing.T) {
	p, report := pkgspec.Load("../../packages/gateway/leadsec-tam")
	require.Empty(t, report.Errors, report.String())
	handler, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 41, Credential: "fake-b4-credential"})
	require.NoError(t, err)
	server := httptest.NewServer(handler)
	defer server.Close()
	p.Connector.HTTP.BaseURL = server.URL
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "tam", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "fixture-user", "interface_verified": true}, Secret: map[string]any{"credential": "fake-b4-credential"}}
	ctx := context.Background()
	in := map[string]any{"ip": "192.0.2.99", "reason": "fixture reason"}
	result, err := e.Invoke(ctx, d, "read100", map[string]any{"ip": "192.0.2.99"})
	require.NoError(t, err)
	require.Empty(t, result.Items, "no preseeded enforcement entries")
	state, err := runner.New(e).Apply(ctx, d, "x-leadsec.blacklist.add", in, nil)
	require.NoError(t, err)
	require.True(t, state.Verified)
	in["reason"] = "another reason"
	state, err = runner.New(e).Apply(ctx, d, "x-leadsec.blacklist.add", in, nil)
	require.NoError(t, err)
	require.True(t, state.Verified)
	result, err = e.Invoke(ctx, d, "read100", map[string]any{"ip": "192.0.2.99"})
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	require.Equal(t, "secfabric:fixture reason", result.Items[0].(map[string]any)["remark"], "existing item must not be overwritten")
	require.Empty(t, p.Bindings[0].Rollback)
	require.NotEmpty(t, p.Bindings[0].Irreversible)
}

func TestB4CAASMNonceFreshAtSameTimestamp(t *testing.T) {
	p, report := pkgspec.Load("../../packages/asset/qianxin-caasm-v1")
	require.Empty(t, report.Errors)
	nonces := []string{}
	h, err := mock.New(p.Catalog.Mock, mock.Options{Credential: "fake-b4-credential"})
	require.NoError(t, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonces = append(nonces, r.Header.Get("auth-credentials"))
		h.ServeHTTP(w, r)
	}))
	defer server.Close()
	p.Connector.HTTP.BaseURL = server.URL
	sequence := 0
	e := executor.New(executor.Options{Expressions: expr.New(expr.Options{UUID: func() string { sequence++; return fmt.Sprintf("%08d-0000-4000-8000-000000000000", sequence) }})})
	defer e.Close()
	c := p.Cases[0]
	d := executor.Device{ID: "nonce", PackageRef: p, Config: c.Config, Secret: c.Secret}
	ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 8, 4, 0, 0, 0, time.UTC))
	for range 2 {
		_, err = e.Invoke(ctx, d, c.Operation, c.Input)
		require.NoError(t, err)
	}
	require.Len(t, nonces, 2)
	require.NotEqual(t, nonces[0], nonces[1])
}
