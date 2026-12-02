package restful

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/demo/firewall"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func upload(t *testing.T, f *fixture, archive []byte, csrf bool, token string) (int, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "demo.sfpkg")
	require.NoError(t, err)
	_, err = part.Write(archive)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	req, err := http.NewRequest("POST", f.server.URL+"/api/v1/packages/import", &body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if csrf {
		req.Header.Set("X-SF-CSRF", "1")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := f.client.Do(req)
	require.NoError(t, err)
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	var result map[string]any
	require.NoError(t, json.Unmarshal(data, &result), string(data))
	return response.StatusCode, result
}
func TestHTTPPackageMultipartCSRFTokenAndSizeBoundaries(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	path := filepath.Join(t.TempDir(), "demo.sfpkg")
	require.NoError(t, pkgspec.Pack(testutil.PackagePath(t), path))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	status, result := upload(t, f, data, false, "")
	require.Equal(t, 403, status)
	require.Equal(t, "SF_CSRF_REQUIRED", result["code"])
	status, result = upload(t, f, data, true, "")
	require.Equal(t, 200, status)
	require.True(t, result["testsRun"].(bool))
	require.True(t, result["tests"].(map[string]any)["success"].(bool))
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"import","scopes":["package:import"]}`, 200)
	status, result = upload(t, f, data, false, token["secret"].(string))
	require.Equal(t, 200, status)
	require.Equal(t, true, result["existing"])
	status, result = upload(t, f, bytes.Repeat([]byte("x"), 21<<20), true, "")
	require.Equal(t, 413, status)
	require.Equal(t, "SF_REQUEST_TOO_LARGE", result["code"])
	f.request("POST", "/api/v1/users", `{"username":"`+strings.Repeat("x", 70<<10)+`"}`, 413)
}
func TestHTTPDevicesReadonlyQueryAndSecretBoundary(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	path := filepath.Join(t.TempDir(), "demo.sfpkg")
	require.NoError(t, pkgspec.Pack(testutil.PackagePath(t), path))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	status, _ := upload(t, f, data, true, "")
	require.Equal(t, 200, status)
	fw := httptest.NewServer(firewall.New(firewall.Options{Username: "demo", Password: "fake-http-device-password"}))
	defer fw.Close()
	body := `{"name":"http-device","packageName":"demo-firewall","packageVersion":"` + testutil.PackageVersion(t) + `","labels":{"zone":"boundary"},"config":{"base_url":"` + fw.URL + `","username":"demo"},"secrets":{"password":"fake-http-device-password"}}`
	d, _ := f.request("POST", "/api/v1/devices", body, 200)
	encoded, _ := json.Marshal(d)
	require.NotContains(t, string(encoded), "fake-http-device-password")
	require.Equal(t, "set", d["secrets"].(map[string]any)["password"])
	id := idPath(d["id"])
	f.request("POST", "/api/v1/devices/"+id+"/probe", `{}`, 200)
	result, _ := f.request("POST", "/api/v1/devices/"+id+"/operations/system.info/invoke", `{"input":{}}`, 200)
	require.Equal(t, "1.0.0-demo", result["data"].(map[string]any)["version"])
	failure, _ := f.request("POST", "/api/v1/devices/"+id+"/operations/blocklist.add/invoke", `{"input":{"ip":"192.0.2.1"}}`, 409)
	require.Equal(t, "SF_MUTATION_REQUIRES_CHANGE", failure["code"])
	result, _ = f.request("POST", "/api/v1/query/capability", `{"capability":"device.health","selector":{"labels":{"zone":"boundary"},"deviceIds":[],"deviceTypes":["firewall"]},"input":{}}`, 200)
	require.EqualValues(t, 1, result["summary"].(map[string]any)["ok"])
	f.request("GET", "/api/v1/capabilities", "", 200)
}

func TestHTTPSecretReferencePolicyUsesConfiguredPrefix(t *testing.T) {
	f := newFixture(t, func(c *Config) { c.Security.SecretEnvPrefix = "ACME_DEVICE_" })
	f.loginAndChange()
	path := filepath.Join(t.TempDir(), "demo.sfpkg")
	require.NoError(t, pkgspec.Pack(testutil.PackagePath(t), path))
	archive, err := os.ReadFile(path)
	require.NoError(t, err)
	status, _ := upload(t, f, archive, true, "")
	require.Equal(t, 200, status)
	fw := httptest.NewServer(firewall.New(firewall.Options{Username: "demo", Password: "fake-allowed-password"}))
	t.Cleanup(fw.Close)
	t.Setenv("ACME_DEVICE_TEST_PASSWORD", "fake-allowed-password")
	body := func(ref string) string {
		data, err := json.Marshal(map[string]any{"name": "prefix-test", "packageName": "demo-firewall", "packageVersion": testutil.PackageVersion(t), "config": map[string]any{"base_url": fw.URL, "username": "demo"}, "secrets": map[string]any{"password": ref}})
		require.NoError(t, err)
		return string(data)
	}
	for _, ref := range []string{"env:SF_MASTER_KEY", "env:SF_META_DSN", "env:HOME", "env:AWS_SECRET_ACCESS_KEY", "env:SF_DEVICE_SECRET_DEFAULT_PASSWORD"} {
		result, _ := f.request("POST", "/api/v1/devices", body(ref), 400)
		require.Equal(t, "SF_SECRET_REF_DENIED", result["code"])
		probe := map[string]any{}
		require.NoError(t, json.Unmarshal([]byte(body(ref)), &probe))
		delete(probe, "name")
		data, err := json.Marshal(probe)
		require.NoError(t, err)
		result, _ = f.request("POST", "/api/v1/devices/probe", string(data), 400)
		require.Equal(t, "SF_SECRET_REF_DENIED", result["code"])
	}
	saved, _ := f.request("POST", "/api/v1/devices", body("env:ACME_DEVICE_TEST_PASSWORD"), 200)
	probe, _ := f.request("POST", "/api/v1/devices/"+idPath(saved["id"])+"/probe", `{}`, 200)
	require.Equal(t, true, probe["success"])
	denied, _ := f.request("PATCH", "/api/v1/devices/"+idPath(saved["id"]), `{"secrets":{"password":"env:SF_MASTER_KEY"}}`, 400)
	require.Equal(t, "SF_SECRET_REF_DENIED", denied["code"])
}
