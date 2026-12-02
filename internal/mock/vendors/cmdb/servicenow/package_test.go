package servicenow

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

const packagePath = "../../../../../packages/cmdb/servicenow-cmdb"

func TestPackageOfflineContracts(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	result := pkgtest.Run(context.Background(), p, "")
	require.GreaterOrEqual(t, len(result.Cases), 10)
	for _, c := range result.Cases {
		require.Equal(t, "PASS", c.Status, c.Name+": "+c.Message)
	}
}

func TestMissingOptionalReferencesRemainUnknown(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	dataset, ok := p.Dataset("asset-server")
	require.True(t, ok)
	row, err := dataset.Normalize(context.Background(), map[string]any{
		"sys_id":         map[string]any{"value": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		"sys_class_name": map[string]any{"value": "cmdb_ci_server"},
		"name":           map[string]any{"value": "restricted-server"},
	})
	require.NoError(t, err)
	require.Empty(t, row["owner"])
	require.Nil(t, row["host_ip"])
	require.Nil(t, row["updated_time"])
}
