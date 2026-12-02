package dal_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/dal"
	"github.com/stretchr/testify/require"
)

func TestR28aDispatchQuotaMigrationUpgradeAndRollback(t *testing.T) {
	db := openDB(t, false)
	// Materialize an actual pre-R28a schema and data before startup migration.
	files, err := filepath.Glob("../../deploy/migrations/sqlite/*.up.sql")
	require.NoError(t, err)
	for _, file := range files {
		if filepath.Base(file) > "0008_dispatch_enrichment.up.sql" {
			continue
		}
		sql, err := os.ReadFile(file)
		require.NoError(t, err)
		require.NoError(t, db.Exec(string(sql)).Error)
	}
	require.NoError(t, db.Exec(`CREATE TABLE sf_schema_migrations(version uint64, dirty bool); INSERT INTO sf_schema_migrations VALUES(8,false)`).Error)
	require.NoError(t, db.Exec(`INSERT INTO sf_change(capability,reason,risk,status,requester_kind,requester_id,requester_user_id,requester_name,idempotency_key,approvals_required) VALUES('ticket.create','Legacy request','L1','succeeded','token',1,1,'fake-user','legacy-key',1)`).Error)
	require.NoError(t, db.Exec(`INSERT INTO sf_setting(key,value) VALUES('governance','{"rateLimit":7}')`).Error)
	_, err = dal.Migrate(db, "up")
	require.NoError(t, err)
	require.True(t, db.Migrator().HasColumn("sf_change", "dispatch_generated"))
	require.True(t, db.Migrator().HasIndex("sf_change", "sf_change_rate_source"))
	var source bool
	require.NoError(t, db.Raw("SELECT dispatch_generated FROM sf_change").Scan(&source).Error)
	require.False(t, source)
	var value string
	require.NoError(t, db.Raw("SELECT value FROM sf_setting WHERE key = 'governance'").Scan(&value).Error)
	require.Equal(t, `{"rateLimit":7}`, value)
	var plan []struct{ Detail string }
	require.NoError(t, db.Raw(`EXPLAIN QUERY PLAN SELECT count(*) FROM sf_change WHERE requester_kind IN ('session','user') AND requester_id = 1 AND capability = 'ticket.create' AND dispatch_generated = true AND created_at > CURRENT_TIMESTAMP`).Scan(&plan).Error)
	require.True(t, strings.Contains(plan[0].Detail, "sf_change_rate_source"))
	sql, err := os.ReadFile("../../deploy/migrations/sqlite/0009_dispatch_quota.down.sql")
	require.NoError(t, err)
	require.NoError(t, db.Exec(string(sql)).Error)
	require.False(t, db.Migrator().HasColumn("sf_change", "dispatch_generated"))
	var count int64
	require.NoError(t, db.Table("sf_change").Count(&count).Error)
	require.Equal(t, int64(1), count)
}
