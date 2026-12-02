package lease_test

import (
	"context"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/lease"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLeaseSerializesAndRenewsPastExpiry(t *testing.T)         { exercise(t, testutil.Setup(t)) }
func TestPostgresLeaseSerializesAndRenewsPastExpiry(t *testing.T) { exercise(t, testutil.Postgres(t)) }
func exercise(t *testing.T, f testutil.Metadata) {
	var active, max atomic.Int32
	var group sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			errs <- lease.With(context.Background(), f.DB, "device:42", 120*time.Millisecond, func(ctx context.Context) error {
				v := active.Add(1)
				if v > max.Load() {
					max.Store(v)
				}
				defer active.Add(-1)
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(350 * time.Millisecond):
					return nil
				}
			})
		}()
	}
	group.Wait()
	close(errs)
	for e := range errs {
		require.NoError(t, e)
	}
	require.EqualValues(t, 1, max.Load())
	require.NoError(t, f.DB.Create(&model.Lease{Name: "device:42", Holder: "expired-test", ExpiresAt: time.Now().UTC().Add(-time.Second)}).Error)
	ok, e := lease.Acquire(context.Background(), f.DB, "device:42", "new-holder", time.Second)
	require.NoError(t, e)
	require.True(t, ok)
}
