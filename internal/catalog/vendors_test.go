package catalog

import (
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"testing"
)

const vendorFixture = `groups:
- id: security
  title: {zh: 安全厂商, en: Security vendors}
  order: 1
vendors:
- id: fixture
  title: {zh: 示例（Fixture）, en: Fixture}
  group: security
  rank: 10
  sourceRefs: [first-party]
`

func TestR16aVendorRegistryRejectsUnknownAndInconsistentTitles(t *testing.T) {
	registry, err := ParseVendorRegistry([]byte(vendorFixture))
	require.NoError(t, err)
	_, _, err = registry.Resolve(pkgspec.CatalogIdentity{ID: "unknown"})
	require.ErrorContains(t, err, "unregistered")
	_, _, err = registry.Resolve(pkgspec.CatalogIdentity{ID: "fixture", Title: pkgspec.Localized{"zh": "示例", "en": "Fixture"}})
	require.ErrorContains(t, err, "title")
	vendor, group, err := registry.Resolve(pkgspec.CatalogIdentity{ID: "fixture", Title: pkgspec.Localized{"zh": "示例（Fixture）", "en": "Fixture"}})
	require.NoError(t, err)
	require.Equal(t, 10, vendor.Rank)
	require.Equal(t, "security", group.ID)
}
func TestR16aVendorRegistryRejectsInvalidDefinitions(t *testing.T) {
	for _, raw := range []string{
		"{}",
		vendorFixture + "- id: fixture\n  title: {zh: 示例, en: Fixture}\n  group: security\n  rank: 20\n",
		"groups: [{id: security, title: {zh: 安全, en: Security}, order: 1}]\nvendors: [{id: fixture, title: {zh: 示例, en: Fixture}, group: missing, rank: 1}]",
		"groups: [{id: security, title: {zh: 安全, en: Security}, order: 1}]\nvendors: [{id: fixture, title: {en: Fixture}, group: security, rank: 1}]",
		"groups: [{id: security, title: {zh: 安全, en: Security}, order: 1}]\nvendors: [{id: fixture, title: {zh: 示例, en: Fixture}, group: security, rank: 0}]",
	} {
		_, err := ParseVendorRegistry([]byte(raw))
		require.Error(t, err, raw)
	}
}
