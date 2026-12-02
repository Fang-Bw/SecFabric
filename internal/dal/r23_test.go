package dal_test

import (
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDispatchMigrationPersistsIdempotencyAndReverses(t *testing.T) {
	db := openDB(t, true)
	require.True(t, db.Migrator().HasTable("sf_dispatch_rule"))
	require.True(t, db.Migrator().HasTable("sf_dispatch_record"))
	require.True(t, db.Migrator().HasColumn("sf_dispatch_record", "failure_code"))
	require.True(t, db.Migrator().HasColumn("sf_dispatch_record", "enrichment_method"))
	require.True(t, db.Migrator().HasColumn("sf_change", "dispatch_pending"))
	require.True(t, db.Migrator().HasIndex("sf_change", "sf_change_dispatch_pending"))
	require.False(t, db.Migrator().HasColumn("sf_change", "requester_session_id"))
	require.NoError(t, db.Exec(`INSERT INTO sf_dispatch_record(rule_id,dedup_key,request_key,actor_kind,actor_id,actor_user_id,device_id,window_started_at,created_at,updated_at) VALUES(1,'key','request','session',1,1,1,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)`).Error)
	require.Error(t, db.Exec(`INSERT INTO sf_dispatch_record(rule_id,dedup_key,request_key,actor_kind,actor_id,actor_user_id,device_id,window_started_at,created_at,updated_at) VALUES(1,'key','request','session',1,1,1,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)`).Error)
	_, err := dal.Migrate(db, "down")
	require.NoError(t, err)
	require.False(t, db.Migrator().HasTable("sf_dispatch_record"))
	require.False(t, db.Migrator().HasTable("sf_dispatch_rule"))
	require.False(t, db.Migrator().HasColumn("sf_change", "dispatch_pending"))
}

func TestDispatchExecutionLookupUsesRequestKeyIndex(t *testing.T) {
	db := openDB(t, true)
	var plan []struct{ Detail string }
	require.NoError(t, db.Raw("EXPLAIN QUERY PLAN SELECT id FROM sf_dispatch_record WHERE request_key = ? AND source_change_id > 0", "fake-workflow-key").Scan(&plan).Error)
	require.Len(t, plan, 1)
	require.Contains(t, plan[0].Detail, "sf_dispatch_record_request_key")
}
