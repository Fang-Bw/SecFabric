package catalog_test

import (
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/stretchr/testify/require"
)

func TestR22aTicketPackagesArePublishedInOperations(t *testing.T) {
	entries, err := catalog.Entries()
	require.NoError(t, err)
	want := map[string]string{"servicenow-itsm": "servicenow", "jira-cloud-v3": "atlassian", "jira-dc-v2": "atlassian"}
	found := 0
	for _, entry := range entries {
		vendor, ok := want[entry.Name]
		if !ok {
			continue
		}
		found++
		require.Equal(t, vendor, entry.Vendor.ID)
		require.Equal(t, "itsm", entry.Category)
		require.Equal(t, "operations", entry.Group.ID)
		require.Equal(t, 4, entry.Group.Order)
		require.Equal(t, "运维与流程（CMDB / ITSM）", entry.Group.Title["zh"])
		require.Equal(t, "Operations (CMDB / ITSM)", entry.Group.Title["en"])
		require.Equal(t, "ITSM / 工单", entry.TagTitles["itsm"]["zh"])
		require.True(t, entry.Installable)
		for _, capability := range []string{"ticket.create", "ticket.read", "ticket.comment", "ticket.update", "ticket.close"} {
			require.Contains(t, entry.Capabilities, capability)
		}
		require.Len(t, entry.Datasets, 1)
		require.Equal(t, "incident", entry.Datasets[0].Kind)
		require.Equal(t, "vendor-docs", entry.Datasets[0].FieldSource)
		require.Contains(t, entry.Datasets[0].Pushdown, "updated_time")
		require.False(t, entry.Datasets[0].TimePushdown)
	}
	require.Equal(t, len(want), found)
}
