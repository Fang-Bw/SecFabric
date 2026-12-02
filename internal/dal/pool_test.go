package dal_test

import (
	"os"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal"
	"github.com/stretchr/testify/require"
)

func TestPoolLimitsDefaultsAndIdleBound(t *testing.T) {
	open, idle, lifetime := dal.Config{}.PoolLimits()
	require.Equal(t, dal.DefaultMaxOpenConns, open)
	require.Equal(t, dal.DefaultMaxIdleConns, idle)
	require.Equal(t, dal.DefaultConnMaxLifetime, lifetime)
	open, idle, lifetime = dal.Config{MaxOpenConns: 4, MaxIdleConns: 9, ConnMaxLifetime: time.Minute}.PoolLimits()
	require.Equal(t, 4, open)
	require.Equal(t, 4, idle, "idle connections never exceed the open limit")
	require.Equal(t, time.Minute, lifetime)
}

// An unbounded pool let a large vendor demo fleet exhaust PostgreSQL's default
// max_connections ("too many clients already"); the pool must be capped.
func TestPostgresPoolIsBounded(t *testing.T) {
	dsn := os.Getenv("SF_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("SF_TEST_POSTGRES_DSN is not set")
	}
	for _, config := range []dal.Config{{Dialect: "postgres", DSN: dsn, DisableMigrations: true}, {Dialect: "postgres", DSN: dsn, DisableMigrations: true, MaxOpenConns: 3}} {
		db, err := dal.Open(config)
		require.NoError(t, err)
		pool, err := db.DB()
		require.NoError(t, err)
		want, _, _ := config.PoolLimits()
		require.Equal(t, want, pool.Stats().MaxOpenConnections)
		require.NoError(t, pool.Close())
	}
}
