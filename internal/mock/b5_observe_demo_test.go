package mock_test

import (
	"context"
	"encoding/json"
	"maps"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
	"github.com/stretchr/testify/require"
)

// Missing opt-in or a profile/auth mismatch must fail before a demo is advertised.
func TestB5ObserveDemoProfilesProbeWithSuppliedCredentials(t *testing.T) {
	definitions := map[string]mock.Definition{}
	for _, definition := range mock.List() {
		definitions[definition.ID] = definition
	}
	for service, path := range b5ObservePackages(t) {
		t.Run(service, func(t *testing.T) {
			p, report := pkgspec.Load(path)
			require.Empty(t, report.Errors)
			d := definitions[p.Catalog.Mock]
			require.NotNil(t, d.Demo, "B5 readonly demo is missing its opt-in specification")
			require.True(t, d.Demo.Probe)
			require.Equal(t, "b5-observe-demo", d.Demo.Labels["site"])
			require.NotEmpty(t, d.Demo.Name(p))
			exerciseB5DemoProfile(t, p, d, "fake-b5-first-generated-credential")
			exerciseB5DemoProfile(t, p, d, "fake-b5-rotated-generated-credential")
		})
	}
}

func exerciseB5DemoProfile(t *testing.T, p *pkgspec.Package, definition mock.Definition, credential string) {
	t.Helper()
	handler, err := mock.New(definition.ID, mock.Options{Seed: 42, Credential: credential})
	require.NoError(t, err)
	server := httptest.NewServer(handler)
	defer server.Close()
	address, err := url.Parse(server.URL)
	require.NoError(t, err)
	require.NotContains(t, []string{"8080", "8081", "8082", "8083"}, address.Port())
	config, secrets := definition.Demo.Credentials(p, server.URL, credential)
	public, err := json.Marshal(config)
	require.NoError(t, err)
	require.NotContains(t, string(public), credential, "generated secrets must stay out of public config")
	combined := maps.Clone(config)
	maps.Copy(combined, secrets)
	value, err := schema.Defaults(p.Connector.Credentials, combined)
	require.NoError(t, err)
	compiled, err := schema.Compile(p.Connector.Credentials)
	require.NoError(t, err)
	require.NoError(t, compiled.Validate(value))
	op, found := p.Operation(p.Probe.Operation)
	require.True(t, found)
	require.Equal(t, "readonly", op.Kind)
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: definition.ID, PackageRef: p, Config: config, Secret: secrets}
	result, err := e.Invoke(context.Background(), d, p.Probe.Operation, p.Probe.Input, executor.WithLimit(1))
	require.NoError(t, err)
	require.GreaterOrEqual(t, result.Status, 200)
	require.Less(t, result.Status, 300)
}
