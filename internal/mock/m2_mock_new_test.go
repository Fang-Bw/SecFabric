package mock_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/mock/protocol"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

var m2NewPackages = []struct {
	path, probePath, method, read, rowsKey string
}{
	{"hids/chaitin-muyun-v3", "/rpc", "POST", "host_asset.get_host_asset_list", "list"},
	{"vuln/chaitin-dongjian-v2-8", "/api/v2/project/", "GET", "template.get", "data"},
	{"firewall/qihoo360-firewall-v5-5", "/addressgroup", "GET", "addressobj.get", "data"},
	{"waf/qihoo360-waf-v5-5", "/rest/api/ad", "GET", "website.get", "result"},
}

func TestM2NewMocksAuthenticateAndExecuteProbeAndRepresentativeReads(t *testing.T) {
	for _, tc := range m2NewPackages {
		t.Run(tc.path, func(t *testing.T) {
			h, err := mock.New(tc.path, mock.Options{Seed: 42, Credential: "fake-m2-new-credential"})
			require.NoError(t, err)
			denied := httptest.NewRecorder()
			h.ServeHTTP(denied, httptest.NewRequest(tc.method, tc.probePath, strings.NewReader(`{}`)))
			require.Equal(t, http.StatusUnauthorized, denied.Code)
			require.NotContains(t, denied.Body.String(), "fake-m2-new-credential")
			p, report := pkgspec.Load(filepath.Join("../../packages", tc.path))
			require.Empty(t, report.Errors, report.String())
			require.Equal(t, tc.path, p.Catalog.Mock)
			require.Empty(t, p.Datasets, "raw payload fixtures must not invent normalized field evidence")
			require.Empty(t, p.Bindings, "raw mocks must not invent governed write capabilities")
			server := httptest.NewServer(h)
			defer server.Close()
			spec := m2NewDemo(t, tc.path)
			require.True(t, spec.Probe)
			require.Equal(t, "m2-mock-demo", spec.Labels["site"])
			config, secrets := spec.Credentials(p, server.URL, "fake-m2-new-credential")
			device := executor.Device{ID: tc.path, PackageRef: p, Config: config, Secret: secrets}
			e := executor.New(executor.Options{})
			defer e.Close()
			result, err := e.Invoke(context.Background(), device, p.Probe.Operation, p.Probe.Input)
			require.NoError(t, err)
			require.Equal(t, 200, result.Status)
			require.NotEmpty(t, result.Data)
			result, err = e.Invoke(context.Background(), device, tc.read, nil)
			require.NoError(t, err)
			data, ok := result.Data.(map[string]any)
			require.True(t, ok)
			rows, ok := data[tc.rowsKey].([]any)
			require.True(t, ok)
			require.Len(t, rows, 2)
			require.NotEqual(t, rows[0], rows[1])
			encoded, err := json.Marshal(data)
			require.NoError(t, err)
			require.NotContains(t, string(encoded), "203.0.113.66", "story targets are never seeded")
			require.NotContains(t, string(encoded), "fake-m2-new-credential")
			copyConfig, copySecrets := spec.Credentials(p, server.URL, "fake-m2-other-credential")
			copyConfig["base_url"] = "changed"
			copySecrets["token"] = "changed"
			require.Equal(t, server.URL, config["base_url"])
			wrong := executor.Device{ID: tc.path + "-wrong", PackageRef: p, Config: config, Secret: map[string]any{"api_token": "fake-wrong", "token": "fake-wrong", "username": "fake-wrong", "password": "fake-wrong"}}
			_, err = e.Invoke(context.Background(), wrong, p.Probe.Operation, p.Probe.Input)
			require.Error(t, err)
		})
	}
}

func TestM2NewMockDongjianPaginationAndDeterminism(t *testing.T) {
	p, report := pkgspec.Load("../../packages/vuln/chaitin-dongjian-v2-8")
	require.Empty(t, report.Errors)
	var all []any
	for attempt := 0; attempt < 2; attempt++ {
		h, err := mock.New("vuln/chaitin-dongjian-v2-8", mock.Options{Seed: 42, Credential: "fake-m2-key"})
		require.NoError(t, err)
		server := httptest.NewServer(h)
		defer server.Close()
		e := executor.New(executor.Options{})
		defer e.Close()
		d := executor.Device{ID: "dongjian", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": false}, Secret: map[string]any{"token": "fake-m2-key"}}
		pages := []any{}
		for offset := 0; offset < 3; offset++ {
			result, err := e.Invoke(context.Background(), d, "project.get", map[string]any{"query": map[string]any{"offset": offset, "limit": 1}})
			require.NoError(t, err)
			body := result.Data.(map[string]any)
			rows := body["data"].([]any)
			require.EqualValues(t, 2, body["total"])
			if offset == 2 {
				require.Empty(t, rows)
			} else {
				require.Len(t, rows, 1)
			}
			pages = append(pages, rows...)
		}
		require.Len(t, pages, 2)
		require.NotEqual(t, pages[0], pages[1])
		if attempt == 0 {
			all = pages
		} else {
			require.Equal(t, all, pages)
		}
	}
}

func TestM2NewPackagesOfflineCases(t *testing.T) {
	for _, tc := range m2NewPackages {
		t.Run(tc.path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", tc.path))
			require.Empty(t, report.Errors, report.String())
			manual := 0
			for _, c := range p.Cases {
				if strings.HasPrefix(c.Name, "m2-mock ") {
					manual++
				}
			}
			require.GreaterOrEqual(t, manual, 2, "probe and representative read require meaningful offline assertions")
			result := pkgtest.Run(context.Background(), p, "")
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

func m2NewDemo(t *testing.T, id string) *mock.DemoDeviceSpec {
	t.Helper()
	for _, d := range mock.List() {
		if d.ID == id {
			require.NotNil(t, d.Demo)
			return d.Demo
		}
	}
	t.Fatalf("missing mock definition %s", id)
	return nil
}

func TestM2NewMocksRejectUnimplementedAndMalformedRequests(t *testing.T) {
	for _, tc := range []struct {
		id, method, path, body string
		headers                map[string]string
		status                 int
		message                string
	}{
		{"hids/chaitin-muyun-v3", "POST", "/rpc", `{"jsonrpc":"2.0","id":"synthetic-id","method":"Unsupported.Method","params":{}}`, map[string]string{"Cookie": "API-Token=fake-m2-key"}, 200, "-32601"},
		{"hids/chaitin-muyun-v3", "POST", "/rpc", `{"jsonrpc":"2.0","id":"synthetic-id","method":"CloudwalkerSettingService.GetProductInfo","params":[]}`, map[string]string{"Cookie": "API-Token=fake-m2-key"}, 400, "invalid JSON-RPC"},
		{"hids/chaitin-muyun-v3", "GET", "/rpc", ``, map[string]string{"Cookie": "API-Token=fake-m2-key"}, 404, "unsupported mock"},
		{"vuln/chaitin-dongjian-v2-8", "GET", "/api/v2/unknown/", ``, map[string]string{"token": "fake-m2-key"}, 404, "unsupported mock"},
		{"vuln/chaitin-dongjian-v2-8", "POST", "/api/v2/project/", `{}`, map[string]string{"token": "fake-m2-key"}, 404, "unsupported mock"},
		{"firewall/qihoo360-firewall-v5-5", "DELETE", "/addressobj", `{}`, map[string]string{"Authorization": protocol.Token("fake-m2-key")}, 404, "unsupported mock"},
		{"firewall/qihoo360-firewall-v5-5", "GET", "/unknown", ``, map[string]string{"Authorization": protocol.Token("fake-m2-key")}, 404, "unsupported mock"},
		{"firewall/qihoo360-firewall-v5-5", "POST", "/login", `{"user":"fake-m2-user","pwd":"fake-wrong"}`, nil, 401, "authentication required"},
		{"waf/qihoo360-waf-v5-5", "GET", "/rest/api/website?query=invalid", ``, map[string]string{"Cookie": m2WAFCookie()}, 400, "query must be a JSON object"},
		{"waf/qihoo360-waf-v5-5", "DELETE", "/rest/api/website?query=%7B%7D", ``, map[string]string{"Cookie": m2WAFCookie()}, 404, "unsupported mock"},
		{"waf/qihoo360-waf-v5-5", "GET", "/rest/api/unknown?query=%7B%7D", ``, map[string]string{"Cookie": m2WAFCookie()}, 404, "unsupported mock"},
		{"waf/qihoo360-waf-v5-5", "GET", "/rest/api/website?query=%7B%7D", ``, map[string]string{"Cookie": "token=" + protocol.Token("fake-m2-key")}, 401, "authentication required"},
		{"waf/qihoo360-waf-v5-5", "POST", "/rest/api/login", `{}`, nil, 401, "authentication required"},
	} {
		t.Run(tc.id+tc.method+tc.path, func(t *testing.T) {
			h, err := mock.New(tc.id, mock.Options{Credential: "fake-m2-key"})
			require.NoError(t, err)
			request := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			for key, value := range tc.headers {
				request.Header.Set(key, value)
			}
			response := httptest.NewRecorder()
			h.ServeHTTP(response, request)
			require.Equal(t, tc.status, response.Code)
			require.Contains(t, response.Body.String(), tc.message)
			require.NotContains(t, response.Body.String(), "fake-m2-key")
		})
	}
}

func m2WAFCookie() string {
	return "username=fake-m2-user; token=" + protocol.Token("fake-m2-key") + "; fromrootvsys=1; role=admin; vsysId=0"
}
