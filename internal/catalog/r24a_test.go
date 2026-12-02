package catalog_test

import (
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestR24aLaboratoryEvidenceReachesCatalogBindings(t *testing.T) {
	entries, err := catalog.Entries()
	require.NoError(t, err)
	versions := map[string]string{"glpi-v11": "11.0.11", "itop-itsm-v3": "3.2.2", "zentao-v1": "21.7.9"}
	counts := map[string]int{}
	for _, entry := range entries {
		version, ok := versions[entry.Name]
		if entry.Name == "blueking-cmdb-v3" || entry.Name == "blueking-itsm" {
			require.Equal(t, "vendor-docs", entry.Verification)
			require.Empty(t, entry.DeviceVersions)
		}
		if !ok {
			continue
		}
		for _, b := range entry.Support.Capabilities {
			if b.Kind != "mutation" {
				continue
			}
			counts[entry.Name]++
			require.Equal(t, "device", b.Verification)
			require.Equal(t, []string{version}, b.DeviceVersions)
			if !b.Reversible {
				require.NotEmpty(t, b.Irreversible)
			}
		}
	}
	require.Equal(t, map[string]int{"glpi-v11": 4, "itop-itsm-v3": 4, "zentao-v1": 3}, counts)
	docs, err := catalog.GeneratedFiles()
	require.NoError(t, err)
	require.Contains(t, string(docs["docs/catalog/capabilities.md"]), "device; 真机验证 / device verified: 11.0.11")
	require.Contains(t, string(docs["docs/catalog/capabilities.md"]), "不可回滚 / irreversible")
}
