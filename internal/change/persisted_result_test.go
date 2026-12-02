package change_test

import (
	"testing"

	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/demo/firewall"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestPersistedMutationVerificationAndOutput(t *testing.T) {
	exercisePersistedResult(t, testutil.Setup(t))
}

func TestPostgresPersistedMutationVerificationAndOutput(t *testing.T) {
	exercisePersistedResult(t, testutil.Postgres(t))
}

func exercisePersistedResult(t *testing.T, metadata testutil.Metadata) {
	f := setup(t, metadata)
	created, err := f.s.Create(f.Context, f.request("192.0.2.151"))
	require.NoError(t, err)
	require.Equal(t, "succeeded", created.Status)
	require.True(t, created.Targets[0].Verified)
	require.Equal(t, map[string]any{"applied": true}, created.Targets[0].Output)
	// Read through a fresh domain service: no in-memory runner result is available.
	restarted := change.New(f.DB, f.Auth, f.devices, f.exec, change.Options{})
	reloaded, err := restarted.Get(f.Context, created.ID)
	require.NoError(t, err)
	require.True(t, reloaded.Targets[0].Verified)
	require.Equal(t, created.Targets[0].Output, reloaded.Targets[0].Output)
	rolled, err := restarted.Rollback(f.Context, created.ID, "Restore persisted result fixture", false)
	require.NoError(t, err)
	require.Equal(t, "rolled_back", rolled.Status)
	require.False(t, f.exists(t, "192.0.2.151"))
	// A failed assertion must never become verified merely because readback ran.
	f.fw.SetFaults(firewall.Faults{HideWrites: true})
	failed, err := restarted.Create(f.Context, f.request("192.0.2.152"))
	require.NoError(t, err)
	require.Equal(t, "failed", failed.Status)
	require.False(t, failed.Targets[0].Verified)
	require.Nil(t, failed.Targets[0].Output)
}
