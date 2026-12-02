package cmd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestConvertCommandsValidateAndNeverOverwriteByDefault(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "flocks")
	text, err := execute(t, "", "convert", "flocks", "../internal/convert/flocks/testdata/hub/chaitin_safeline_waf_v1_0_0", "-o", out)
	require.NoError(t, err)
	require.Contains(t, text, "2/2")
	_, validation := pkgspec.Load(out)
	require.Empty(t, validation.Errors)
	sentinel := filepath.Join(out, "sentinel")
	require.NoError(t, os.WriteFile(sentinel, []byte("keep"), 0600))
	_, err = execute(t, "", "convert", "flocks", "../internal/convert/flocks/testdata/hub/chaitin_safeline_waf_v1_0_0", "-o", out)
	require.Error(t, err)
	require.FileExists(t, sentinel)
	_, err = execute(t, "", "convert", "flocks", "../internal/convert/flocks/testdata/hub/chaitin_safeline_waf_v1_0_0", "-o", out, "--force")
	require.NoError(t, err)
	require.NoFileExists(t, sentinel)
	apiOut := filepath.Join(root, "openapi")
	_, err = execute(t, "", "convert", "openapi", "../internal/convert/openapi/testdata/api.yaml", "--name", "cli-openapi", "--vendor", "demo", "--product", "device", "-o", apiOut)
	require.NoError(t, err)
	_, validation = pkgspec.Load(apiOut)
	require.Empty(t, validation.Errors)
	bad := filepath.Join(root, "bad.yaml")
	require.NoError(t, os.WriteFile(bad, []byte("not an OpenAPI"), 0600))
	failed := filepath.Join(root, "failed")
	_, err = execute(t, "", "convert", "openapi", bad, "--name", "cli-bad", "-o", failed)
	require.Error(t, err)
	require.NoDirExists(t, failed)
}
func TestConvertOctobusGroupsAndTokenEnv(t *testing.T) {
	fixture, err := os.ReadFile("../internal/convert/octobus/testdata/demo.yaml")
	require.NoError(t, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/capsets/demo/openapi.json", r.URL.Path)
		require.Equal(t, "Bearer fake-cli-token", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()
	t.Setenv("SF_TEST_FAKE_CONVERT_TOKEN", "fake-cli-token")
	out := filepath.Join(t.TempDir(), "services")
	_, err = execute(t, "", "convert", "octobus", "--url", server.URL, "--capset", "demo", "--token-env", "SF_TEST_FAKE_CONVERT_TOKEN", "-o", out)
	require.NoError(t, err)
	dirs, err := os.ReadDir(out)
	require.NoError(t, err)
	require.Len(t, dirs, 2)
	for _, d := range dirs {
		p, v := pkgspec.Load(filepath.Join(out, d.Name()))
		require.Empty(t, v.Errors)
		require.False(t, p.Metadata.Redistributable)
		for _, b := range p.Files {
			require.NotContains(t, string(b), "fake-cli-token")
		}
	}
}

func TestFlocksConversionReportIsExplicitAndSeparate(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "package")
	report := filepath.Join(root, "summary.json")
	source := "../internal/convert/flocks/testdata/hub/chaitin_safeline_waf_v1_0_0"
	_, err := execute(t, "", "convert", "flocks", source, "-o", out, "--report", report)
	require.NoError(t, err)
	data, err := os.ReadFile(report)
	require.NoError(t, err)
	require.Contains(t, string(data), `"sourceEntries": 2`)
	require.Contains(t, string(data), `"sources"`)
	require.NotContains(t, string(data), "SOURCE_TEXT_SENTINEL")
	require.NotContains(t, string(data), `"reason"`)
	for _, bad := range []string{filepath.Join(root, "other", "report.json"), "../packages/r15-report-test.json"} {
		target := filepath.Join(root, "other")
		_, err = execute(t, "", "convert", "flocks", source, "-o", target, "--report", bad)
		require.Error(t, err)
		require.NoDirExists(t, target)
	}
}
