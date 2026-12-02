package secgate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func loadPackage(t *testing.T) *pkgspec.Package {
	t.Helper()
	p, report := pkgspec.Load("../../../../../packages/firewall/qianxin-secgate3600-v3-6-6-0")
	require.Empty(t, report.Errors, "%+v", report.Errors)
	return p
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestPackageConfirmedMappingsAndOfflineCases(t *testing.T) {
	p := loadPackage(t)
	require.GreaterOrEqual(t, len(p.Bindings), 5, "readonly inventory and governed blacklist mutation bindings")
	require.GreaterOrEqual(t, len(p.Datasets), 2, "blacklist and policy configuration snapshots enable data searches")
	for _, entry := range p.Interfaces {
		require.Equal(t, "confirmed", entry.Status, entry.Operation)
	}
	report := pkgtest.Run(context.Background(), p, "")
	for _, c := range report.Cases {
		if c.Status == "FAIL" {
			t.Errorf("%s: %s", c.Name, c.Message)
		}
	}
	require.True(t, report.Success)
}

func TestRealExecutorAuthenticationPolicyPaginationAndBlacklist(t *testing.T) {
	p := loadPackage(t)
	server := httptest.NewServer(New(42, "fake-secgate-password"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "secgate", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"username": "demo", "password": "fake-secgate-password"}}
	result, err := e.Invoke(context.Background(), d, "policy.list", nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 60)
	require.Equal(t, 4, result.Pages)
	result, err = e.Invoke(context.Background(), d, "deny_list.list", map[string]any{"search_key": "198.51.100.44"})
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	require.Equal(t, "198.51.100.44", result.Items[0].(map[string]any)["ip_start"])
	d.ID = "wrong-password"
	d.Secret["password"] = "fake-wrong-password"
	_, err = e.Invoke(context.Background(), d, "deny_list.list", nil)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "fake-wrong-password")
}

func TestVendorEnvelopeErrorsAndUnauthorizedRequests(t *testing.T) {
	h := New(42, "fake-secgate-password")
	r := httptest.NewRequest(http.MethodPost, "/v1.0/rest/", strings.NewReader(`[]`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, 401, w.Code)
	require.JSONEq(t, `{"head":{"error_code":1,"error_string":"unauthorized"}}`, w.Body.String())
}

func TestStandardBindingsUseRealPaginatedInventory(t *testing.T) {
	p := loadPackage(t)
	upstream := httptest.NewServer(New(42, "fake-secgate-password"))
	defer upstream.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "capabilities", PackageRef: p, Config: map[string]any{"base_url": upstream.URL, "tls_verify": true}, Secret: map[string]any{"username": "demo", "password": "fake-secgate-password"}}
	result, err := runner.New(e).Execute(context.Background(), d, "network.policy.read", map[string]any{}, 0)
	require.NoError(t, err)
	require.Len(t, result.Data.(map[string]any)["items"], 60)
	result, err = runner.New(e).Execute(context.Background(), d, "blocklist.read", map[string]any{"target": "198.51.100.44"}, 0)
	require.NoError(t, err)
	require.Len(t, result.Data.(map[string]any)["items"], 1)
}

func TestPolicyPageBeyondInventoryDoesNotOverflow(t *testing.T) {
	handler := New(42, "fake-secgate-password")
	login := httptest.NewRecorder()
	handler.ServeHTTP(login, httptest.NewRequest(http.MethodPost, "/v1.0/login", strings.NewReader(`{"username":"demo","password":"fake-secgate-password"}`)))
	var body struct {
		Result struct {
			Token string `json:"token"`
		} `json:"result"`
	}
	require.NoError(t, json.Unmarshal(login.Body.Bytes(), &body))
	req := httptest.NewRequest(http.MethodPost, "/v1.0/rest/", strings.NewReader(`[{"head":{"module":"sec_policy","function":"get_sec_policy","page_index":9223372036854775807,"page_size":20},"body":{"sec_policy":[]}}]`))
	req.AddCookie(&http.Cookie{Name: "token", Value: body.Result.Token})
	out := httptest.NewRecorder()
	require.NotPanics(t, func() { handler.ServeHTTP(out, req) })
	var response struct {
		Data []any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(out.Body.Bytes(), &response))
	require.Empty(t, response.Data)
}

func TestConfigurationDatasetsUseRealInventory(t *testing.T) {
	p := loadPackage(t)
	upstream := httptest.NewServer(New(42, "fake-secgate-password"))
	defer upstream.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	device := executor.Device{ID: "datasets", PackageRef: p, Config: map[string]any{"base_url": upstream.URL, "tls_verify": true}, Secret: map[string]any{"username": "demo", "password": "fake-secgate-password"}}
	for _, dataset := range p.Datasets {
		result, err := e.Invoke(context.Background(), device, dataset.Operation, nil)
		require.NoError(t, err, dataset.ID)
		require.NotEmpty(t, result.Items, dataset.ID)
		row, err := dataset.Normalize(context.Background(), result.Items[0])
		require.NoError(t, err, dataset.ID)
		require.NotEmpty(t, row["attributes"])
		if dataset.ID == "config-blacklist" {
			require.Equal(t, "object", row["config_type"])
			require.Equal(t, "198.51.100.44", row["object_name"])
		}
		if dataset.ID == "config-policy" {
			require.Equal(t, "policy", row["config_type"])
			require.Equal(t, "deny", row["rule_action"])
			require.Equal(t, []any{"external"}, row["src_zones"])
			require.Equal(t, []any{"internal"}, row["dst_zones"])
		}
	}
}
