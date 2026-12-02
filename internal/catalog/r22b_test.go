package catalog_test

import (
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestR22bTicketPackagesArePublishedInOperations(t *testing.T) {
	entries, err := catalog.Entries()
	require.NoError(t, err)
	want := map[string]string{"zentao-v1": "zentao", "glpi-v11": "glpi-project", "blueking-itsm": "blueking", "itop-itsm-v3": "combodo"}
	found := 0
	for _, entry := range entries {
		vendor, ok := want[entry.Name]
		if !ok {
			continue
		}
		found++
		require.Equal(t, vendor, entry.Vendor.ID)
		require.Equal(t, "operations", entry.Group.ID)
		require.Equal(t, "itsm", entry.Category)
		require.True(t, entry.Installable)
		require.Contains(t, entry.Capabilities, "ticket.create")
		require.Contains(t, entry.Capabilities, "ticket.read")
		require.Len(t, entry.Datasets, 1)
		require.Equal(t, "incident", entry.Datasets[0].Kind)
		require.Equal(t, "vendor-docs", entry.Datasets[0].FieldSource)
		require.False(t, entry.Datasets[0].TimePushdown)
	}
	require.Equal(t, len(want), found)
}
