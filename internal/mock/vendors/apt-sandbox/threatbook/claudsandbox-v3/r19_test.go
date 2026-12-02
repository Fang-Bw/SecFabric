package mockvendor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
	"github.com/stretchr/testify/require"
)

func TestR19SandboxEnvironmentOptionalForCredentialsAndDataset(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/apt-sandbox/threatbook-claudsandbox-v3")
	require.Empty(t, report.Errors, report.String())
	credentials := map[string]any{"base_url": "https://sandbox.example.invalid", "api_key": "fake-r19-key"}
	compiled, err := schema.Compile(p.Connector.Credentials)
	require.NoError(t, err)
	require.NoError(t, compiled.Validate(credentials), "API key and base URL are sufficient")
	dataset, ok := p.Dataset("intel-file-report")
	require.True(t, ok)
	require.Empty(t, dataset.MissingConfig(credentials), "dataset must not require a sandbox environment")
}

func TestR19SandboxEnvironmentRequestSelection(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/apt-sandbox/threatbook-claudsandbox-v3")
	require.Empty(t, report.Errors, report.String())
	for _, tc := range []struct{ name, config, input, want string }{
		{name: "omitted"},
		{name: "configured", config: "ubuntu_1704_x64", want: "ubuntu_1704_x64"},
		{name: "input override", config: "ubuntu_1704_x64", input: "centos_7_x64", want: "centos_7_x64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := make(chan url.Values, 1)
			fixture := New(19, "fake-r19-key")
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests <- r.URL.Query()
				fixture.ServeHTTP(w, r)
			}))
			defer server.Close()
			config := map[string]any{"base_url": server.URL}
			if tc.config != "" {
				config["sandbox_type"] = tc.config
			}
			input := map[string]any{"resource": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}
			if tc.input != "" {
				input["sandbox_type"] = tc.input
			}
			e := executor.New(executor.Options{})
			defer e.Close()
			result, err := e.Invoke(context.Background(), executor.Device{ID: "r19-sandbox", PackageRef: p, Config: config, Secret: map[string]any{"api_key": "fake-r19-key"}}, "file.report", input)
			require.NoError(t, err)
			require.Len(t, result.Items, 1)
			query := <-requests
			require.Equal(t, tc.want != "", query.Has("sandbox_type"), "absent environment must omit the query key")
			require.Equal(t, tc.want, query.Get("sandbox_type"))
		})
	}
}
