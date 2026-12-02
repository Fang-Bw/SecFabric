package audit_test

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
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// Run against an explicitly supplied PostgreSQL URL. A private schema is created
// and removed, leaving all pre-existing schemas and rows untouched.
func TestPostgresAuditMultiEventTransactions(t *testing.T) {
	dsn := os.Getenv("SF_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("SF_TEST_POSTGRES_DSN is not set")
	}
	parsed, err := url.Parse(dsn)
	require.NoError(t, err)
	require.Contains(t, []string{"postgres", "postgresql"}, parsed.Scheme)
	admin, err := dal.Open(dal.Config{Dialect: "postgres", DSN: dsn, DisableMigrations: true})
	require.NoError(t, err)
	adminPool, err := admin.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, adminPool.Close()) })
	schema := fmt.Sprintf("sf_audit_test_%d", time.Now().UnixNano())
	require.NoError(t, admin.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() { require.NoError(t, admin.Exec("DROP SCHEMA "+schema+" CASCADE").Error) })
	parameters := parsed.Query()
	parameters.Set("search_path", schema)
	parsed.RawQuery = parameters.Encode()
	db, err := dal.Open(dal.Config{Dialect: "postgres", DSN: parsed.String()})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	pool.SetMaxOpenConns(8)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	require.NoError(t, rbac.SyncBuiltinRoles(t.Context(), db))
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	service := audit.New(db)
	var wg sync.WaitGroup
	failures := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ev := event()
			ev.Detail["reading"] = 1e-7
			failures <- db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				if err := service.RecordTx(ctx, tx, ev); err != nil {
					return err
				}
				return service.RecordTx(ctx, tx, ev)
			})
		}()
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		require.NoError(t, err)
	}
	verified, err := service.Verify(ctx)
	require.NoError(t, err)
	require.Equal(t, audit.Verification{OK: true, Checked: 40}, verified)
	version, err := dal.Migrate(db, "down")
	require.NoError(t, err)
	require.Zero(t, version.Version)
	require.False(t, db.Migrator().HasTable("sf_user"))
	version, err = dal.Migrate(db, "up")
	require.NoError(t, err)
	require.EqualValues(t, 9, version.Version)
}
