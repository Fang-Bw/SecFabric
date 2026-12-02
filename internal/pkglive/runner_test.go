package pkglive

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func liveFixture() *pkgspec.Package {
	return &pkgspec.Package{Metadata: pkgspec.Metadata{Name: "fake-vendor"}, Connector: pkgspec.Connector{HTTP: pkgspec.HTTP{BaseURL: "${config.base_url}"}, Auth: pkgspec.Auth{Type: "none"}}, Operations: []pkgspec.Operation{{ID: "rows.list", Kind: "readonly", Request: pkgspec.Request{Method: "GET", Path: "/rows"}, Response: pkgspec.Response{Items: "resp.body.rows", Total: "resp.body.total"}, Pagination: &pkgspec.Pagination{Type: "offset", OffsetParam: "page", LimitParam: "size", PageSize: 100}}}, Files: map[string][]byte{"tests/live/read.yaml": []byte(`{"live":[{"operation":"rows.list","expect":{"fields":{"name":"string"},"allowEmpty":false}}]}`)}}
}

func TestLiveReportContainsOnlyDeclaredStructureAndBoundedCounts(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		require.Equal(t, "5", r.URL.Query().Get("size"))
		_ = json.NewEncoder(w).Encode(map[string]any{"rows": []any{map[string]any{"name": "private-host", "private-key": "private-value"}}, "total": 100000})
	}))
	defer s.Close()
	p := liveFixture()
	report, err := Run(context.Background(), p, executor.Device{Config: map[string]any{"base_url": s.URL}}, "1.2.3")
	require.NoError(t, err)
	require.True(t, report.Success)
	require.Equal(t, 1, calls)
	b, err := json.Marshal(report)
	require.NoError(t, err)
	for _, private := range []string{s.URL, "private-host", "private-key", "private-value", "100000"} {
		require.NotContains(t, string(b), private)
	}
	require.Contains(t, string(b), "name")
}

func TestLivePreflightsAllCasesAndNeverCallsMutation(t *testing.T) {
	p := liveFixture()
	p.Operations = append(p.Operations, pkgspec.Operation{ID: "rows.refresh", Kind: "mutation"})
	p.Files["tests/live/write.yaml"] = []byte(`{"live":[{"operation":"rows.refresh","expect":{"allowEmpty":true}}]}`)
	_, err := Run(context.Background(), p, executor.Device{}, "1.2.3")
	require.ErrorContains(t, err, "readonly")
}

func TestLiveMissingFieldsAndUpstreamErrorsNeverLeakValues(t *testing.T) {
	for _, payload := range []string{`{"rows":[{"name":42}],"total":1}`, `{"rows":[{}],"total":1}`, `{"error":"secret-host"}`} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(payload)) }))
		p := liveFixture()
		report, err := Run(context.Background(), p, executor.Device{Config: map[string]any{"base_url": s.URL}}, "1.2.3")
		require.NoError(t, err)
		require.False(t, report.Success)
		b, _ := json.Marshal(report)
		require.NotContains(t, string(b), "secret-host")
		s.Close()
	}
}

func TestLiveOptionalFieldsStillEnforceTypesWhenPresent(t *testing.T) {
	p := liveFixture()
	p.Files["tests/live/read.yaml"] = []byte(`{"live":[{"operation":"rows.list","expect":{"optionalFields":{"name":"string"},"allowEmpty":true}}]}`)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"rows":[{"name":42}],"total":1}`))
	}))
	defer s.Close()
	report, err := Run(context.Background(), p, executor.Device{Config: map[string]any{"base_url": s.URL}}, "1.2.3")
	require.NoError(t, err)
	require.False(t, report.Success)
}

func TestLiveCapabilityReferencesArePreflighted(t *testing.T) {
	p := liveFixture()
	p.Bindings = []pkgspec.Binding{{Capability: "device.health", Steps: []pkgspec.Step{{Operation: "rows.list"}}}}
	p.Files["tests/live/read.yaml"] = []byte(`{"live":[{"capability":"device.health","inputFrom":{"host":{"case":99,"field":"name"}},"expect":{"allowEmpty":true}}]}`)
	_, err := Cases(p)
	require.Error(t, err)
}

func TestLiveEnvironmentIsDataNotShellAndErrorsAreOpaque(t *testing.T) {
	p := filepath.Join(t.TempDir(), "device.env")
	require.NoError(t, os.WriteFile(p, []byte("SF_CONFIG_BASE_URL=http://127.0.0.1:54321\nSF_SECRET_PASSWORD='fake-$(exit 1)'\nSF_CONFIG_TLS_VERIFY=false\n"), 0600))
	d, err := ReadEnvironment(p)
	require.NoError(t, err)
	require.Equal(t, "fake-$(exit 1)", d.Secret["password"])
	require.Equal(t, false, d.Config["tls_verify"])
	require.NoError(t, os.WriteFile(p, []byte("SF_CONFIG_BASE_URL=http://127.0.0.1:8082\n"), 0600))
	_, err = ReadEnvironment(p)
	require.Error(t, err)
	require.False(t, strings.Contains(err.Error(), "8082"))
}

func TestLiveScalarOperationUsesDataWithAnEmptyItemsSlice(t *testing.T) {
	p := liveFixture()
	p.Operations[0].Pagination = nil
	p.Operations[0].Response = pkgspec.Response{Data: "{'httpStatus': resp.status}"}
	p.Files["tests/live/read.yaml"] = []byte(`{"live":[{"operation":"rows.list","expect":{"fields":{"httpStatus":"number"},"allowEmpty":false}}]}`)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{}`)) }))
	defer s.Close()
	report, err := Run(context.Background(), p, executor.Device{Config: map[string]any{"base_url": s.URL}}, "1.2.3")
	require.NoError(t, err)
	require.True(t, report.Success)
}
