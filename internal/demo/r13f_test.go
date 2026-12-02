package demo

import (
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestVendorDemoSelectionRequiresExplicitSpecification(t *testing.T) {
	spec := &mock.DemoDeviceSpec{Probe: false}
	definitions := []mock.Definition{{ID: "intel/readable", Demo: spec}, {ID: "intel/standalone"}}
	entries := []catalog.Entry{
		{ID: "selected", CatalogMetadata: pkgspec.CatalogMetadata{Tier: "optional", Mock: "intel/readable", Tags: []string{"standalone-mock"}}},
		{ID: "same-mock-variant", CatalogMetadata: pkgspec.CatalogMetadata{Tier: "optional", Mock: "intel/readable"}},
		{ID: "no-spec", CatalogMetadata: pkgspec.CatalogMetadata{Tier: "optional", Mock: "intel/standalone"}},
		{ID: "unregistered", CatalogMetadata: pkgspec.CatalogMetadata{Tier: "optional", Mock: "intel/missing"}},
		{ID: "builtin", CatalogMetadata: pkgspec.CatalogMetadata{Tier: "builtin", Mock: "intel/readable"}},
	}
	selected := vendorDemos(entries, definitions)
	require.Len(t, selected, 2)
	require.Equal(t, "selected", selected[0].entry.ID)
	require.Equal(t, "same-mock-variant", selected[1].entry.ID)
	require.Same(t, spec, selected[0].spec, "probe support does not control inclusion")
}
