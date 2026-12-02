package f5_test

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/mock"
	bigip "github.com/JimWen/secfabric/internal/mock/vendors/loadbalancer/f5"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestR20F5PackageIndependentOfflineCases(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/loadbalancer/f5-bigip-ltm-gtm")
	require.Empty(t, report.Errors, report.String())
	require.Len(t, p.Datasets, 3)
	require.Len(t, p.Bindings, 4)
	require.Equal(t, "vendor-docs", p.Catalog.Verification)
	for _, op := range p.Operations {
		require.Equal(t, "readonly", op.Kind)
		require.Contains(t, op.SourceRef, "https://clouddocs.f5.com/api/icontrol-rest/APIRef_")
	}
	result := pkgtest.Run(context.Background(), p, "")
	require.NotEmpty(t, result.Cases)
	for _, c := range result.Cases {
		t.Run(c.Name, func(t *testing.T) { require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message) })
	}
}

func TestR20F5StrictMockAndNormalizedJoins(t *testing.T) {
	handler, err := mock.New("loadbalancer/f5-bigip-ltm-gtm", mock.Options{Seed: 42, Credential: "fake-test-password"})
	require.NoError(t, err)
	p, report := pkgspec.Load("../../../../../packages/loadbalancer/f5-bigip-ltm-gtm")
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(handler)
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "f5-test", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo", "tls_verify": false}, Secret: map[string]any{"password": "fake-test-password"}}
	result, err := runner.New(e).Execute(context.Background(), d, "lb.virtual_server.read", nil, 0)
	require.NoError(t, err)
	require.Len(t, result.Items, 3)
	common := result.Items[0].(map[string]any)
	tenant := result.Items[1].(map[string]any)
	require.Equal(t, "/Common/web", common["id"])
	require.Equal(t, "/TenantA/web", tenant["id"])
	require.Equal(t, []any{map[string]any{"address": "10.0.0.11", "port": "443", "state": "up"}, map[string]any{"address": "10.0.0.12", "port": "443", "state": "user-down"}}, common["members"])
	require.Equal(t, []any{map[string]any{"address": "10.1.0.11", "port": "8443", "state": "up"}}, tenant["members"])
	require.Equal(t, false, tenant["enabled"])
	result, err = runner.New(e).Execute(context.Background(), d, "network.nat.read", nil, 0)
	require.NoError(t, err)
	require.Len(t, result.Items, 4)
	require.Equal(t, "192.0.2.30", result.Items[0].(map[string]any)["xlate_src"])
	require.Equal(t, "198.51.100.20", result.Items[1].(map[string]any)["xlate_src"])
	require.Equal(t, "198.51.100.21", result.Items[2].(map[string]any)["xlate_src"])
	result, err = runner.New(e).Execute(context.Background(), d, "lb.gslb.read", nil, 0)
	require.NoError(t, err)
	require.Len(t, result.Items, 4)
	first := result.Items[0].(map[string]any)
	require.Len(t, first["pools"], 2)
	require.Equal(t, "app.example.test", first["domain"])
	tenantGTM := result.Items[1].(map[string]any)["pools"].([]any)[0].(map[string]any)["members"].([]any)[0].(map[string]any)
	require.Equal(t, "192.0.2.20", tenantGTM["vs_address"])
	require.Equal(t, "/TenantA/dc", tenantGTM["server"])
	for _, tc := range []struct {
		method, path, token string
		status              int
	}{
		{"GET", "/mgmt/tm/ltm/virtual", "", 401},
		{"GET", "/mgmt/tm/ltm/pool", "fake-r20-f5-token", 400},
		{"GET", "/mgmt/tm/ltm/virtual?unexpected=true", "fake-r20-f5-token", 400},
		{"POST", "/mgmt/tm/ltm/virtual", "fake-r20-f5-token", 405},
		{"GET", "/mgmt/tm/ltm/unknown", "fake-r20-f5-token", 404},
	} {
		request := httptest.NewRequest(tc.method, tc.path, nil)
		request.Header.Set("X-F5-Auth-Token", tc.token)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		require.Equal(t, tc.status, response.Code, tc.path)
	}
	request := httptest.NewRequest("POST", "/mgmt/shared/authn/login", strings.NewReader(`{"username":"demo","password":"fake-test-password","loginProviderName":"wrong"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	require.Equal(t, http.StatusUnauthorized, response.Code)
}

func TestR20F5GTMUnavailablePreservesLTMAndAccessFailures(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/loadbalancer/f5-bigip-ltm-gtm")
	require.Empty(t, report.Errors)
	for _, status := range []int{404, 401, 403} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			handler, err := mock.New("loadbalancer/f5-bigip-ltm-gtm", mock.Options{Seed: 42, Credential: "fake-test-password"})
			require.NoError(t, err)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasPrefix(r.URL.Path, "/mgmt/tm/gtm/") {
					w.WriteHeader(status)
					_, _ = w.Write([]byte(`{"code":400,"message":"synthetic module or access error"}`))
					return
				}
				handler.ServeHTTP(w, r)
			}))
			defer server.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: "gtm-state", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo", "tls_verify": false}, Secret: map[string]any{"password": "fake-test-password"}}
			_, err = e.Invoke(context.Background(), d, "config.gslb.read", nil)
			expected := "SF_UPSTREAM_FORBIDDEN"
			if status == 404 {
				expected = "SF_UPSTREAM_NOT_FOUND"
			}
			require.ErrorContains(t, err, expected)
			result, err := e.Invoke(context.Background(), d, "config.virtual.read", nil)
			require.NoError(t, err)
			require.Len(t, result.Items, 3)
		})
	}
}

func TestR20F5UnavailableMockRetainsAuthentication(t *testing.T) {
	handler := bigip.NewWithGTM(42, "fake-test-password", false)
	for _, tc := range []struct {
		path, token string
		status      int
	}{
		{"/mgmt/tm/gtm/wideip/a", "fake-r20-f5-token", 404},
		{"/mgmt/tm/gtm/wideip/a", "", 401},
		{"/mgmt/tm/ltm/virtual", "fake-r20-f5-token", 200},
	} {
		req := httptest.NewRequest("GET", tc.path, nil)
		req.Header.Set("X-F5-Auth-Token", tc.token)
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		require.Equal(t, tc.status, out.Code)
	}
}

func TestR20F5MockAuditHasNoGaps(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/loadbalancer/f5-bigip-ltm-gtm")
	require.Empty(t, report.Errors, report.String())
	audit := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: p.Metadata.Name, Version: p.Metadata.Version, CatalogMetadata: *p.Catalog}, p)
	require.Len(t, audit.Checks, 9)
	for _, check := range audit.Checks {
		require.Equal(t, "ok", check.Status, "%s/%s: %s %s", check.Kind, check.ID, check.Reason, check.ErrorCode)
		require.Zero(t, check.MappingErrors)
	}
}

func TestR20F5ProbeAcceptsDeviceServiceRowLimit(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/loadbalancer/f5-bigip-ltm-gtm")
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(bigip.New(42, "fake-probe-password"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "limited-probe", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo", "tls_verify": false}, Secret: map[string]any{"password": "fake-probe-password"}}
	// device.Service deliberately limits connectivity probes to one output row.
	result, err := e.Invoke(context.Background(), d, p.Probe.Operation, p.Probe.Input, executor.WithLimit(1))
	require.NoError(t, err)
	require.True(t, result.Truncated, "multiple configured virtual servers are expected")
	require.Len(t, result.Items, 1)
	predicate, err := expr.New(expr.Options{}).Compile(expr.Assertion, p.Probe.Assert)
	require.NoError(t, err)
	success, err := predicate.Eval(context.Background(), map[string]any{"config": d.Config, "input": p.Probe.Input, "result": runner.Values(result), "output": result.Data})
	require.NoError(t, err)
	require.Equal(t, true, success, "a connectivity probe must accept caller-imposed output truncation")
}
