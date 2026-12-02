package mock

import (
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestDemoNamesUseOneVendorAndConsistentMockSuffix(t *testing.T) {
	p := &pkgspec.Package{Catalog: &pkgspec.CatalogMetadata{}}
	p.Metadata.Name = "fake-itsm"
	p.Metadata.DisplayName = map[string]string{"zh": "示例厂商 工单", "en": "Example ITSM"}
	p.Catalog.Vendor.Title = map[string]string{"zh": "示例厂商", "en": "Example"}
	for _, definition := range List() {
		if definition.Demo == nil {
			continue
		}
		t.Run(definition.ID, func(t *testing.T) {
			require.Equal(t, "示例厂商 工单（模拟）", definition.Demo.Name(p))
		})
	}
}
