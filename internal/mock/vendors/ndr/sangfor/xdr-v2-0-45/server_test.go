package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestPackageContract(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-v2-0-45")
	require.Empty(t, report.Errors)
	require.GreaterOrEqual(t, len(p.Operations), 13)
	require.GreaterOrEqual(t, len(p.Interfaces), 13)
}

func TestMockRejectsMissingAuthentication(t *testing.T) {
	w := httptest.NewRecorder()
	New(42, "fake-test-key").ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/unrecognized", nil))
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestSignedPackageRequestsAgainstIndependentMock(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-v2-0-45")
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

func TestUnicodeSignatureRejectsTamperedBody(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-v2-0-45")
	require.Empty(t, report.Errors)
	good := New(13, "fake-sangfor-key")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = io.NopCloser(strings.NewReader(`{"name":"tampered"}`))
		good.ServeHTTP(w, r)
	}))
	defer server.Close()
	ex := executor.New(executor.Options{})
	defer ex.Close()
	_, err := ex.Invoke(context.Background(), executor.Device{ID: "tamper", PackageRef: p, Config: map[string]any{"base_url": server.URL, "access_key": "fake-access", "tls_verify": true}, Secret: map[string]any{"secret_key": "fake-sangfor-key"}}, "asset.list", map[string]any{"filters": map[string]any{"name": "中文 空格", "value": "😀"}})
	require.ErrorContains(t, err, "SF_UPSTREAM_FORBIDDEN")
}

func TestUnicodeAndEscapedPathSignatures(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/sangfor-xdr-v2-0-45")
	require.Empty(t, report.Errors)
	server := httptest.NewServer(New(13, "fake-sangfor-key"))
	defer server.Close()
	ex := executor.New(executor.Options{})
	defer ex.Close()
	device := executor.Device{ID: "unicode", PackageRef: p, Config: map[string]any{"base_url": server.URL, "access_key": "fake-access", "tls_verify": true}, Secret: map[string]any{"secret_key": "fake-sangfor-key"}}
	_, err := ex.Invoke(context.Background(), device, "asset.list", map[string]any{"filters": map[string]any{"name": "中文 空格 😀🔒", "numbers": []any{1, 2, 3}}})
	require.NoError(t, err)
	_, err = ex.Invoke(context.Background(), device, "alert_context.get", map[string]any{"uuid": "fixture/id 中文"})
	require.NoError(t, err)
}
