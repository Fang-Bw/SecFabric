package audit_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/audit"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func auditDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := dal.Open(dal.Config{DSN: filepath.Join(t.TempDir(), "audit.db")})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	return db
}

func event() audit.Event {
	return audit.Event{TS: time.Date(2026, 1, 2, 3, 4, 5, 123456000, time.UTC), ActorKind: "session", ActorID: 7, ActorName: "fixture", Action: "user.create", ResourceKind: "user", ResourceID: "9", Result: "success", Detail: map[string]any{"z": true, "a": 1}, IP: "203.0.113.10", RequestID: "fixture-request"}
}

func TestAuditCanonicalGoldenAndTamperDetection(t *testing.T) {
	db := auditDB(t)
	service := audit.New(db)
	ctx := context.Background()
	empty, err := service.Verify(ctx)
	require.NoError(t, err)
	require.Equal(t, audit.Verification{OK: true}, empty)
	for i := 0; i < 3; i++ {
		require.NoError(t, service.Record(ctx, event()))
	}
	var first model.AuditLog
	require.NoError(t, db.Order("id").First(&first).Error)
	require.Equal(t, "", first.PrevHash)
	require.Equal(t, `{"a":1,"z":true}`, first.Detail)
	require.Equal(t, "b87eb4d77489aeef26465602bb5f07f49e8e658c949e553248b26e6bdc19749d", first.Hash)
	verified, err := service.Verify(ctx)
	require.NoError(t, err)
	require.Equal(t, audit.Verification{OK: true, Checked: 3}, verified)
	require.NoError(t, db.Exec("UPDATE sf_audit_log SET action = 'tampered' WHERE id = 2").Error)
	verified, err = service.Verify(ctx)
	require.NoError(t, err)
	require.False(t, verified.OK)
	require.EqualValues(t, 2, verified.BrokenAt)
}

func TestAuditConcurrentWritersAndTransactionalRollback(t *testing.T) {
	db := auditDB(t)
	services := []*audit.Service{audit.New(db), audit.New(db)}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	failures := make(chan error, 40)
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ev := event()
			ev.ResourceID = fmt.Sprint(i)
			if i%2 == 0 {
				failures <- services[0].Record(ctx, ev)
				return
			}
			failures <- db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return services[1].RecordTx(ctx, tx, ev) })
		}(i)
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		require.NoError(t, err)
	}
	verified, err := services[0].Verify(ctx)
	require.NoError(t, err)
	require.Equal(t, audit.Verification{OK: true, Checked: 40}, verified)
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("INSERT INTO sf_user(username, password_hash) VALUES ('rollback-fixture', 'fake-hash')").Error; err != nil {
			return err
		}
		if err := services[0].RecordTx(ctx, tx, event()); err != nil {
			return err
		}
		return errors.New("fixture rollback")
	})
	require.EqualError(t, err, "fixture rollback")
	var count int64
	require.NoError(t, db.Table("sf_user").Where("username = ?", "rollback-fixture").Count(&count).Error)
	require.Zero(t, count)
	verified, err = services[0].Verify(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 40, verified.Checked)
	require.Error(t, services[0].RecordTx(ctx, db, event()), "RecordTx requires a real transaction")
}

func TestAuditRedactsNestedCredentialsAndNormalizesTimestamp(t *testing.T) {
	db := auditDB(t)
	service := audit.New(db)
	ev := event()
	ev.TS = time.Date(2026, 1, 2, 11, 4, 5, 123456789, time.FixedZone("fixture", 8*3600))
	ev.Detail = map[string]any{"password": "fake-password", "nested": []any{map[string]any{"secret.apiKey": "fake-secret", "token": "fake-token"}}, "count": 3}
	require.NoError(t, service.Record(t.Context(), ev))
	var row model.AuditLog
	require.NoError(t, db.First(&row).Error)
	require.NotContains(t, row.Detail, "fake-password")
	require.NotContains(t, row.Detail, "fake-secret")
	require.NotContains(t, row.Detail, "fake-token")
	require.Contains(t, row.Detail, `"count":3`)
	require.Equal(t, "2026-01-02T03:04:05.123456Z", row.TS.UTC().Format(time.RFC3339Nano))
	verified, err := service.Verify(t.Context())
	require.NoError(t, err)
	require.True(t, verified.OK)
	ev.Detail = map[string]any{"invalid": make(chan int)}
	require.Error(t, service.Record(t.Context(), ev))
	ev = event()
	ev.Action = ""
	require.Error(t, service.Record(t.Context(), ev))
}

func TestAuditDetectsDeletedHeadAndCanonicalizesStoredJSON(t *testing.T) {
	db := auditDB(t)
	service := audit.New(db)
	require.NoError(t, service.Record(t.Context(), event()))
	require.NoError(t, db.Exec(`UPDATE sf_audit_log SET detail = '{"z":true, "a":1}'`).Error)
	verified, err := service.Verify(t.Context())
	require.NoError(t, err)
	require.True(t, verified.OK, "Postgres JSONB may reorder object keys and whitespace")
	require.NoError(t, service.Record(t.Context(), event()))
	require.NoError(t, db.Exec("DELETE FROM sf_audit_log WHERE id = 1").Error)
	verified, err = service.Verify(t.Context())
	require.NoError(t, err)
	require.False(t, verified.OK)
	require.EqualValues(t, 2, verified.BrokenAt)
}

func TestAuditDetectsObjectChangedToNull(t *testing.T) {
	db := auditDB(t)
	service := audit.New(db)
	ev := event()
	ev.Detail = nil
	require.NoError(t, service.Record(t.Context(), ev))
	require.NoError(t, db.Exec("UPDATE sf_audit_log SET detail = 'null'").Error)
	verified, err := service.Verify(t.Context())
	require.NoError(t, err)
	require.False(t, verified.OK, "JSON null and an empty object are distinct event contents")
}

func TestAuditChainSurvivesEquivalentJSONBNumbers(t *testing.T) {
	db := auditDB(t)
	service := audit.New(db)
	ev := event()
	ev.Detail = map[string]any{"reading": 1e-7, "nested": []any{json.Number("123.4500e+5"), json.Number("-0.0")}, "large": json.Number("9007199254740993")}
	require.NoError(t, service.Record(t.Context(), ev))
	require.NoError(t, db.Exec(`UPDATE sf_audit_log SET detail = '{"reading":0.0000001,"nested":[12345000,0.000],"large":9007199254740993.000}'`).Error)
	verified, err := service.Verify(t.Context())
	require.NoError(t, err)
	require.True(t, verified.OK, "JSONB number spelling must not break the chain")
	require.NoError(t, db.Exec(`UPDATE sf_audit_log SET detail = '{"reading":0.0000001,"nested":[12345000,0.000],"large":9007199254740992.000}'`).Error)
	verified, err = service.Verify(t.Context())
	require.NoError(t, err)
	require.False(t, verified.OK, "distinct integers above float64 precision must remain tamper-evident")
}
