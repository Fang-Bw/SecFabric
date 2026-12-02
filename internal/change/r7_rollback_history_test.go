package change_test

import (
	"context"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestR7AutomaticRollbackHistoryUsesPersistedAudit(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	preview := f.request("192.0.2.160")
	preview.DryRun = true
	plan, err := f.s.Create(f.Context, preview)
	require.NoError(t, err)
	if plan.Rollbacks == nil {
		t.Error("dry-run rollback history must be an empty array")
	}
	created, err := f.s.Create(f.Context, f.request("192.0.2.160"))
	require.NoError(t, err)
	f.now = f.now.Add(2 * time.Hour)
	require.NoError(t, f.s.RunOnce(context.Background()))
	restarted := change.New(f.DB, f.Auth, f.devices, f.exec, change.Options{})
	got, err := restarted.Get(f.Context, created.ID)
	require.NoError(t, err)
	require.Equal(t, "rolled_back", got.Status)
	require.Len(t, got.Rollbacks, 1)
	record := got.Rollbacks[0]
	require.Equal(t, "system", record.ActorKind)
	require.Empty(t, record.ActorName)
	require.Equal(t, "automatic_recovery", record.Reason)
	var event model.AuditLog
	require.NoError(t, f.DB.Where("resource_kind = ? AND resource_id = ? AND action = ?", "change", created.ID, "change.rolling_back").First(&event).Error)
	require.True(t, event.TS.Equal(record.At))
	scope := `{"labels":{"zone":["other"]}}`
	restricted := other(t, f, &scope)
	_, err = restarted.Get(restricted, created.ID)
	require.Error(t, err)
}
