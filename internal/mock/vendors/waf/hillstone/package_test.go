package hillstone

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

const packagePath = "../../../../../packages/waf/hillstone-waf-v5-5-r12"

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestNativePackageProtocolEvidence(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	require.GreaterOrEqual(t, len(p.Operations), 18)
	for _, in := range p.Interfaces {
		require.Equal(t, "confirmed", in.Status, in.Operation)
		require.NotEmpty(t, in.Note, in.Operation)
	}
	for _, b := range p.Bindings {
		require.NotContains(t, b.Capability, "network.block")
		require.NotContains(t, b.Capability, "network.unblock")
	}
	reportCases := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(reportCases.Cases), 40)
	for _, c := range reportCases.Cases {
		if c.Status != "PASS" {
			t.Errorf("%s: %s", c.Name, c.Message)
		}
	}
}

func TestPackageAgainstIndependentMock(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(New(42, "fake-r13b-password"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "hillstone", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo", "tls_verify": true, "lang": "zh_CN"}, Secret: map[string]any{"password": "fake-r13b-password"}}
	ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC))
	r := runner.New(e)
	for _, capability := range []string{"device.health", "waf.site.read", "blocklist.read"} {
		_, err := r.Execute(ctx, d, capability, nil, 0)
		require.NoError(t, err, capability)
	}
	for _, dataset := range p.Datasets {
		result, err := e.Invoke(ctx, d, dataset.Operation, nil)
		require.NoError(t, err, dataset.ID)
		require.NotEmpty(t, result.Items, dataset.ID)
		for _, raw := range result.Items {
			_, err = dataset.Normalize(ctx, raw)
			require.NoError(t, err, dataset.ID)
		}
	}
	_, err := e.Invoke(ctx, d, "site.create", map[string]any{"website": map[string]any{"name": "test-site", "domain": "new.example"}})
	require.NoError(t, err)
	found, err := r.Execute(ctx, d, "waf.site.read", map[string]any{"name": "test-site"}, 0)
	require.NoError(t, err)
	require.Len(t, found.Items, 1)
	id := found.Items[0].(map[string]any)["id"]
	_, err = e.Invoke(ctx, d, "site.update", map[string]any{"website": map[string]any{"id": id, "name": "updated-site"}})
	require.NoError(t, err)
	found, err = r.Execute(ctx, d, "waf.site.read", map[string]any{"name": "updated-site"}, 0)
	require.NoError(t, err)
	require.Len(t, found.Items, 1)
	_, err = e.Invoke(ctx, d, "site.delete", map[string]any{"website": map[string]any{"id": id}})
	require.NoError(t, err)
	found, err = r.Execute(ctx, d, "waf.site.read", map[string]any{"name": "updated-site"}, 0)
	require.NoError(t, err)
	require.Empty(t, found.Items)
	blocked, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "203.0.113.66"}, 0)
	require.NoError(t, err)
	require.Empty(t, blocked.Items, "no story target may be preseeded")
}

func TestMockRejectsWrongCredentialAndUnsupportedPaths(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors)
	server := httptest.NewServer(New(42, "fake-r13b-password"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "bad", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo", "lang": "zh_CN", "tls_verify": true}, Secret: map[string]any{"password": "wrong-fake-password"}}
	_, err := e.Invoke(context.Background(), d, "site.list", nil)
	require.Error(t, err)
	for _, path := range []string{"/rest/api/unproven", "/rest/doc/website"} {
		req := httptest.NewRequest("GET", path, nil)
		w := httptest.NewRecorder()
		New(42, "fake-r13b-password").ServeHTTP(w, req)
		require.Equal(t, 404, w.Code)
	}
}

func TestMockRequiresEstablishedSession(t *testing.T) {
	handler := New(42, "fake-r13b-password")
	req := httptest.NewRequest("GET", "/rest/api/website", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Auth-Token", "fake-hillstone-waf-42")
	req.Header.Set("X-Auth-Username", "demo")
	req.Header.Set("X-Auth-Role", "admin")
	req.Header.Set("X-Auth-VsysId", "0")
	req.Header.Set("X-Auth-Fromrootvsys", "true")
	req.Header.Set("Cookie", "PHPSESSID=fake-hillstone-php-42; username=demo; token=fake-hillstone-waf-42; vsysId=0; role=admin; fromrootvsys=true")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	require.Equal(t, 401, w.Code, "authentication must precede the predictable fixture session")
}
