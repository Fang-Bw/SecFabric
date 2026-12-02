package auth

import (
	"context"
	"database/sql"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type countedTransactions struct {
	gorm.ConnPool
	starts atomic.Int64
}

func (c *countedTransactions) BeginTx(ctx context.Context, opts *sql.TxOptions) (gorm.ConnPool, error) {
	c.starts.Add(1)
	tx, err := c.ConnPool.(gorm.TxBeginner).BeginTx(ctx, opts)
	return tx, err
}

func TestSessionActivityThrottlesWritesAndTransactions(t *testing.T) {
	for _, idle := range []time.Duration{2 * time.Hour, 30 * time.Second} {
		t.Run(idle.String(), func(t *testing.T) {
			f := setup(t)
			f.bootstrap(t)
			_, login := f.login(t)
			f.s.config.SessionIdleTimeout = idle
			interval := min(time.Minute, idle/2)
			pool := &countedTransactions{ConnPool: f.db.Statement.ConnPool}
			f.db.Statement.ConnPool = pool
			var writes int
			require.NoError(t, f.db.Callback().Update().Before("gorm:update").Register("test:count", func(*gorm.DB) { writes++ }))
			start := f.now
			for _, elapsed := range []time.Duration{0, interval / 2, interval - time.Microsecond} {
				f.now = start.Add(elapsed)
				_, err := f.s.AuthenticateSession(context.Background(), login.SessionToken)
				require.NoError(t, err)
			}
			require.Zero(t, writes, "requests inside the activity interval must remain read-only")
			require.Zero(t, pool.starts.Load(), "the fast path must not open a write transaction")
			var session model.Session
			require.NoError(t, f.db.First(&session, login.SessionID).Error)
			require.Equal(t, start, session.LastSeenAt)
			f.now = start.Add(interval)
			_, err := f.s.AuthenticateSession(context.Background(), login.SessionToken)
			require.NoError(t, err)
			require.Equal(t, 1, writes)
			require.EqualValues(t, 1, pool.starts.Load())
			require.NoError(t, f.db.First(&session, login.SessionID).Error)
			require.Equal(t, f.now, session.LastSeenAt)
			f.now = session.LastSeenAt.Add(idle)
			_, err = f.s.AuthenticateSession(context.Background(), login.SessionToken)
			require.Error(t, err, "expiry must use the persisted timestamp")
			require.Equal(t, 1, writes, "expired sessions cannot be revived")
		})
	}
}
