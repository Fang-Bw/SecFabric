package mock

import (
	"encoding/json"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDemoSpecificationMetadataIsCallerOwned(t *testing.T) {
	old := entries
	t.Cleanup(func() { entries = old })
	spec := &DemoDeviceSpec{Name: func(*pkgspec.Package) string { return "fake-demo" }, Credentials: func(*pkgspec.Package, string, string) (map[string]any, map[string]any) { return nil, nil }, Labels: map[string]string{"scenario": "fake-test"}}
	Register(Definition{ID: "test/demo-spec", Demo: spec}, func(Options) http.Handler { return http.NotFoundHandler() })
	spec.Labels["scenario"] = "changed after registration"
	for _, definition := range List() {
		if definition.ID != "test/demo-spec" {
			continue
		}
		require.Equal(t, "fake-test", definition.Demo.Labels["scenario"])
		definition.Demo.Labels["scenario"] = "changed by reader"
		definition.Demo.Probe = true
	}
	for _, definition := range List() {
		if definition.ID != "test/demo-spec" {
			continue
		}
		require.Equal(t, "fake-test", definition.Demo.Labels["scenario"])
		require.False(t, definition.Demo.Probe)
	}
	raw, err := json.Marshal(List())
	require.NoError(t, err, "runtime credential builders must not enter CLI metadata")
	require.NotContains(t, string(raw), "fake-test")
}

func TestRegistrationRejectsIncompleteDemoSpecifications(t *testing.T) {
	build := func(Options) http.Handler { return http.NotFoundHandler() }
	require.Panics(t, func() { Register(Definition{ID: "test/incomplete-demo", Demo: &DemoDeviceSpec{}}, build) })
}
