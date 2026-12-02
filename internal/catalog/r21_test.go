package catalog_test

import (
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	packagedata "github.com/JimWen/secfabric/packages"
	"github.com/stretchr/testify/require"
)

func TestCMDBCatalogGroupVendorsAndTrailingTags(t *testing.T) {
	r, err := catalog.ParseVendorRegistry(packagedata.VendorSource())
	require.NoError(t, err)
	require.Len(t, r.Groups, 6)
	require.Equal(t, "operations", r.Groups[3].ID)
	require.Equal(t, 4, r.Groups[3].Order)
	require.Equal(t, "运维与流程（CMDB / ITSM）", r.Groups[3].Title["zh"])
	require.Equal(t, "Operations (CMDB / ITSM)", r.Groups[3].Title["en"])
	require.Equal(t, 5, r.Groups[4].Order)
	require.Equal(t, 6, r.Groups[5].Order)
	ids := []string{}
	for _, v := range r.Vendors {
		if v.Group == "operations" {
			ids = append(ids, v.ID)
		}
	}
	// The operations group also hosts ITSM vendors added by later rounds; the CMDB vendors must stay present.
	require.Subset(t, ids, []string{"servicenow", "blueking", "netbox", "combodo"})
	tags, err := catalog.ParseTagRegistry(packagedata.TagSource())
	require.NoError(t, err)
	titles, err := tags.Resolve([]string{"cmdb", "itsm"})
	require.NoError(t, err)
	require.Equal(t, "CMDB", titles["cmdb"]["zh"])
	require.Equal(t, "ITSM / 工单", titles["itsm"]["zh"])
	require.Contains(t, string(packagedata.TagSource()), "  - id: cmdb\n    title: {zh: CMDB, en: CMDB}\n  - id: itsm\n    title: {zh: ITSM / 工单, en: ITSM / Tickets}\n")
}
