package atrust

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestATrustEnumerableInventoryMappings(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/identity/sangfor-atrust-v3")
	require.Empty(t, report.Errors, report.String())
	for _, id := range []string{"asset-account", "asset-online-account", "asset-host", "config-group", "config-role", "config-resource", "config-resource-group", "config-user-directory"} {
		_, ok := p.Dataset(id)
		require.True(t, ok, "enumerable inventory dataset %s must be available", id)
	}
	for _, item := range p.Interfaces {
		require.Equal(t, "confirmed", item.Status, item.Operation)
	}
	result := pkgtest.Run(context.Background(), p, "")
	require.True(t, result.Success, "%+v", result.Cases)
}

func TestR12cAccountIdentityPreservesUniqueDeviceID(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/identity/sangfor-atrust-v3")
	require.Empty(t, report.Errors)
	for _, id := range []string{"asset-account", "asset-online-account"} {
		d, ok := p.Dataset(id)
		require.True(t, ok)
		record := map[string]any{"id": "fake-user", "name": "operator"}
		if id == "asset-online-account" {
			record["id"] = "fake-session"
			record["userId"] = "fake-user"
		}
		row, err := d.Normalize(context.Background(), record)
		require.NoError(t, err)
		require.Equal(t, "fake-user", row["account_id"])
	}
}
