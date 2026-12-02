package change_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

type lifecycleSetter interface {
	SetLifecycleHook(func(context.Context, int64) error)
}

type lifecycleRecoverySetter interface {
	SetLifecycleRecoveryHook(func(context.Context) error)
}

func TestLifecycleHookObservesCommittedTransitionsWithoutHoldingTransaction(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	config := change.DefaultSettings()
	config.AllowSelfApproval = true
	require.NoError(t, f.s.UpdateSettings(f.Context, config))
	setter, ok := any(f.s).(lifecycleSetter)
	require.True(t, ok, "change service must expose its post-commit lifecycle hook")
	var statuses []string
	setter.SetLifecycleHook(func(ctx context.Context, id int64) error {
		read, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		var row model.Change
		require.NoError(t, f.DB.WithContext(read).First(&row, id).Error)
		statuses = append(statuses, row.Status)
		return nil
	})
	r := f.request("198.51.100.0/23")
	c, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Equal(t, "pending_approval", c.Status)
	require.Equal(t, []string{"pending_approval"}, statuses)
	c, err = f.s.Decide(f.Context, c.ID, "approve", "reviewed for lifecycle test")
	require.NoError(t, err)
	require.Equal(t, "succeeded", c.Status)
	require.Equal(t, []string{"pending_approval", "succeeded"}, statuses)
	c, err = f.s.Rollback(f.Context, c.ID, "restore lifecycle test", false)
	require.NoError(t, err)
	require.Equal(t, "rolled_back", c.Status)
	require.Equal(t, []string{"pending_approval", "succeeded", "rolled_back"}, statuses)
}

func TestLifecycleHookFailureDoesNotUndoChangeOrApproval(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	setter, ok := any(f.s).(lifecycleSetter)
	require.True(t, ok, "change service must expose its post-commit lifecycle hook")
	setter.SetLifecycleHook(func(context.Context, int64) error { return errors.New("fake downstream outage") })
	c, err := f.s.Create(f.Context, f.request("198.51.100.0/23"))
	require.NoError(t, err)
	require.Equal(t, "pending_approval", c.Status)
	c, err = f.s.Decide(other(t, f, nil), c.ID, "reject", "not required for investigation")
	require.NoError(t, err)
	require.Equal(t, "rejected", c.Status)
}

func TestLifecycleRecoveryRunsAfterSchedulerLeaseRelease(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	setter, ok := any(f.s).(lifecycleRecoverySetter)
	require.True(t, ok, "scheduler must recover persisted observer work")
	calls := 0
	setter.SetLifecycleRecoveryHook(func(ctx context.Context) error {
		var count int64
		require.NoError(t, f.DB.WithContext(ctx).Model(&model.Lease{}).Where("name = ?", "scheduler:ttl").Count(&count).Error)
		require.Zero(t, count, "downstream work must run after releasing the scheduler lease")
		calls++
		return nil
	})
	require.NoError(t, f.s.RunOnce(context.Background()))
	require.Equal(t, 1, calls)
}
