package octobus

import (
	"context"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/executor/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

var update = flag.Bool("update", false, "rewrite converter golden directories")

func TestOctobusServicesAndGolden(t *testing.T) {
	results, err := (Converter{}).ConvertAll(context.Background(), convert.Source{Path: "testdata/demo.yaml", Token: "fake-source-bearer"}, convert.Options{Capset: "demo"})
	require.NoError(t, err)
	require.Len(t, results, 2)
	p, r := results[0].Package, results[0].Report
	require.False(t, p.Metadata.Redistributable)
	require.Equal(t, "octobus", p.Metadata.Source.From)
	require.Equal(t, "GPL-3.0", p.Metadata.Source.UpstreamLicense)
	require.Equal(t, "bearer", p.Connector.Auth.Type)
	require.Equal(t, 3, r.Summary.SourceEntries)
	require.Contains(t, string(p.Files["README.md"]), "仅限本地使用，不得随 secfabric 分发")
	for _, op := range p.Operations {
		require.Contains(t, op.Request.Path, "${config.capset}/connect/${config.octobus_instance}/demo.v1.BlocklistService/")
		if strings.HasSuffix(op.Request.Path, "/List") {
			require.Equal(t, "readonly", op.Kind)
		} else {
			require.Equal(t, "mutation", op.Kind)
			require.Equal(t, "L2", op.Risk)
		}
	}
	for _, result := range results {
		for _, data := range result.Package.Files {
			require.NotContains(t, string(data), "fake-source-bearer")
		}
		golden(t, result.Package.Metadata.Name, result.Package.Files)
	}
	_, _, err = (Converter{}).Convert(context.Background(), convert.Source{Path: "testdata/demo.yaml"}, convert.Options{Capset: "demo"})
	require.ErrorContains(t, err, "service")
}

func TestOctobusFetchAndConnectError(t *testing.T) {
	fixture, err := os.ReadFile("testdata/demo.yaml")
	require.NoError(t, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/capsets/demo/openapi.json", r.URL.Path)
		require.Equal(t, "Bearer fake-source-token", r.Header.Get("Authorization"))
		_, _ = w.Write(fixture)
	}))
	defer server.Close()
	p, _, err := (Converter{}).Convert(context.Background(), convert.Source{URL: server.URL, Token: "fake-source-token"}, convert.Options{Capset: "demo", Service: "demo.v1.BlocklistService"})
	require.NoError(t, err)
	upstream := mock.New([]pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "POST", Path: "/capsets/configured/connect/device-2/demo.v1.BlocklistService/List", Headers: map[string]any{"Authorization": "Bearer fake-runtime-token"}}, Respond: pkgspec.MockResponse{Status: 403, Body: map[string]any{"code": "permission_denied", "message": "denied"}}}})
	defer upstream.Close()
	exec := executor.New(executor.Options{})
	defer exec.Close()
	_, err = exec.Invoke(context.Background(), executor.Device{ID: "demo", PackageRef: p, Config: map[string]any{"base_url": upstream.URL, "capset": "configured", "octobus_instance": "device-2"}, Secret: map[string]any{"token": "fake-runtime-token"}}, "blocklist.list", map[string]any{"body": map[string]any{}})
	var typed *executor.Error
	require.ErrorAs(t, err, &typed)
	require.Equal(t, "SF_UPSTREAM_FORBIDDEN", typed.Code)
	require.Equal(t, 403, typed.Details["status"])
	require.NotContains(t, typed.Details, "message")
	require.NoError(t, upstream.Verify())
}

func TestOctobusOptionalLiveIntegration(t *testing.T) {
	endpoint, capset := os.Getenv("SF_TEST_OCTOBUS_URL"), os.Getenv("SF_TEST_OCTOBUS_CAPSET")
	if endpoint == "" || capset == "" {
		t.Skip("SF_TEST_OCTOBUS_URL and SF_TEST_OCTOBUS_CAPSET are unset; live integration not executed")
	}
	results, err := (Converter{}).ConvertAll(context.Background(), convert.Source{URL: endpoint, Token: os.Getenv("SF_TEST_OCTOBUS_TOKEN")}, convert.Options{Capset: capset})
	require.NoError(t, err)
	require.NotEmpty(t, results)
}

func golden(t *testing.T, name string, files map[string][]byte) {
	t.Helper()
	root := filepath.Join("testdata", "golden", name)
	if *update {
		require.NoError(t, os.RemoveAll(root))
		for path, data := range files {
			require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0755))
			require.NoError(t, os.WriteFile(filepath.Join(root, path), data, 0644))
		}
	}
	actual := map[string][]byte{}
	require.NoError(t, filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		actual[filepath.ToSlash(rel)], err = os.ReadFile(path)
		return err
	}))
	require.Equal(t, actual, files)
}

func TestDuplicateInstanceRoutesNeverDisappearFromCoverage(t *testing.T) {
	data := `{"openapi":"3.0.3","info":{"title":"fictional","version":"1"},"paths":{"/capsets/demo/connect/one/demo.v1.Service/Get":{"post":{"responses":{"200":{"description":"ok"}}}},"/capsets/demo/connect/two/demo.v1.Service/Get":{"post":{"responses":{"200":{"description":"ok"}}}}}}`
	_, err := (Converter{}).ConvertAll(context.Background(), convert.Source{Data: []byte(data)}, convert.Options{Capset: "demo"})
	require.ErrorContains(t, err, "duplicate")
}

func TestRoutingParametersRemainConfigurationAndSourceIsPreserved(t *testing.T) {
	data := `{"openapi":"3.0.3","info":{"title":"fictional","version":"1"},"paths":{"/capsets/{capset}/connect/{instance}/demo.v1.My_Service/Get":{"parameters":[{"in":"path","name":"capset","required":true,"schema":{"type":"string"}},{"in":"path","name":"instance","required":true,"schema":{"type":"string"}}],"post":{"responses":{"200":{"description":"ok"}}}}}}`
	p, r, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(data)}, convert.Options{Capset: "configured"})
	require.NoError(t, err)
	require.Equal(t, "octobus-demo-v1-my-service", p.Metadata.Name)
	require.Equal(t, "none", p.Connector.Auth.Type)
	require.NotContains(t, p.Operations[0].Input["properties"], "path")
	require.Equal(t, "POST /capsets/{capset}/connect/{instance}/demo.v1.My_Service/Get", p.Operations[0].SourceRef)
	for _, entry := range r.Entries {
		require.Equal(t, "POST /capsets/{capset}/connect/{instance}/demo.v1.My_Service/Get", entry.Source)
	}
}
