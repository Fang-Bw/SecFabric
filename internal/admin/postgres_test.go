package admin

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/audit"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
)

// The opt-in test uses a private schema and multiple PostgreSQL connections to
// exercise the transaction-level identity lock across concurrent writers.
func TestPostgresConcurrentIdentityMutations(t *testing.T) {
	dsn := os.Getenv("SF_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("SF_TEST_POSTGRES_DSN is not set")
	}
	parsed, err := url.Parse(dsn)
	require.NoError(t, err)
	require.Contains(t, []string{"postgres", "postgresql"}, parsed.Scheme)
	root, err := dal.Open(dal.Config{Dialect: "postgres", DSN: dsn, DisableMigrations: true})
	require.NoError(t, err)
	rootPool, err := root.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, rootPool.Close()) })
	schema := fmt.Sprintf("sf_identity_test_%d", time.Now().UnixNano())
	require.NoError(t, root.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() { require.NoError(t, root.Exec("DROP SCHEMA "+schema+" CASCADE").Error) })
	params := parsed.Query()
	params.Set("search_path", schema)
	parsed.RawQuery = params.Encode()
	db, err := dal.Open(dal.Config{Dialect: "postgres", DSN: parsed.String()})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	pool.SetMaxOpenConns(8)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	f := setupWithDB(t, db)
	f.create(t, "lock-target")
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	// D17 raises the default account lock threshold to ten failures; concurrent
	// transactions must retain every failure rather than lose an increment.
	const attempts = 10
	errors := make(chan error, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := f.a.Login(ctx, "lock-target", "fake-wrong"); errors <- err }()
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		assertCode(t, err, "SF_UNAUTHENTICATED")
	}
	var user model.User
	require.NoError(t, db.Where("username = ?", "lock-target").First(&user).Error)
	require.EqualValues(t, attempts, user.FailedAttempts)
	require.NotNil(t, user.LockedUntil)
	checkConcurrentAdminRemoval(t, f)
	verified, err := audit.New(db).Verify(ctx)
	require.NoError(t, err)
	require.True(t, verified.OK)
}
