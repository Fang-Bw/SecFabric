package dal_test

import (
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal"
	"github.com/stretchr/testify/require"
)

func TestPostgresMigrationsRoundTrip(t *testing.T) {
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
	schema := fmt.Sprintf("sf_migration_test_%d", time.Now().UnixNano())
	require.NoError(t, root.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() { require.NoError(t, root.Exec("DROP SCHEMA "+schema+" CASCADE").Error) })
	params := parsed.Query()
	params.Set("search_path", schema)
	parsed.RawQuery = params.Encode()
	db, err := dal.Open(dal.Config{Dialect: "postgres", DSN: parsed.String(), DisableMigrations: true})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })

	tables := []string{"sf_user", "sf_role", "sf_role_binding", "sf_session", "sf_api_token", "sf_audit_log", "sf_setting", "sf_lease", "sf_package", "sf_package_operation", "sf_package_binding", "sf_device", "sf_protected_target", "sf_change", "sf_change_target", "sf_approval", "sf_webhook", "sf_webhook_delivery", "sf_dispatch_rule", "sf_dispatch_record"}
	for _, direction := range []string{"up", "up", "down", "up"} {
		version, err := dal.Migrate(db, direction)
		require.NoError(t, err, direction)
		require.False(t, version.Dirty)
		exists := direction == "up"
		if exists {
			require.EqualValues(t, 9, version.Version)
		} else {
			require.Zero(t, version.Version)
		}
		for _, table := range tables {
			require.Equal(t, exists, db.Migrator().HasTable(table), "%s: %s", direction, table)
		}
	}
	// The restored schema must enforce both uniqueness and foreign keys.
	require.NoError(t, db.Exec("INSERT INTO sf_user(username, password_hash) VALUES (?, ?)", "roundtrip", "fake-test-hash").Error)
	require.Error(t, db.Exec("INSERT INTO sf_user(username, password_hash) VALUES (?, ?)", "roundtrip", "fake-test-hash").Error)
	require.Error(t, db.Exec("INSERT INTO sf_role_binding(user_id, role_id) VALUES (999, 999)").Error)
}
