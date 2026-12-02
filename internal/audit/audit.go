// Package audit appends and verifies the platform's tamper-evident event chain.
package audit

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"gorm.io/gorm"
)

type Event struct {
	TS           time.Time
	ActorKind    string
	ActorID      int64
	ActorName    string
	Action       string
	ResourceKind string
	ResourceID   string
	Result       string
	Detail       map[string]any
	IP           string
	RequestID    string
}

type Verification struct {
	OK       bool  `json:"ok"`
	Checked  int64 `json:"checked"`
	BrokenAt int64 `json:"brokenAt"`
}

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

var databaseLocks sync.Map

// Record appends one event atomically. Begin the transaction before acquiring
// the append mutex: SQLite has a single connection, which may already belong
// to a caller of RecordTx.
func (s *Service) Record(ctx context.Context, event Event) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return s.RecordTx(ctx, tx, event) })
}

// RecordTx appends within the caller's existing transaction. The caller must
// roll back on error and commit on success. Never call Record from a transaction.
// PostgreSQL's advisory lock remains held until that transaction ends.
func (s *Service) RecordTx(ctx context.Context, tx *gorm.DB, event Event) error {
	if _, ok := tx.Statement.ConnPool.(gorm.TxCommitter); !ok {
		return errors.New("audit RecordTx requires an active database transaction")
	}
	row, err := eventRow(event)
	if err != nil {
		return err
	}
	// Acquire the transaction lock before the process mutex: another transaction
	// may already own the advisory lock and append a second event before commit.
	if err := lockTransaction(tx.WithContext(ctx)); err != nil {
		return err
	}
	lock, err := s.appendLock()
	if err != nil {
		return err
	}
	lock.Lock()
	defer lock.Unlock()
	return appendRow(tx.WithContext(ctx), row)
}

func (s *Service) appendLock() (*sync.Mutex, error) {
	pool, err := s.db.DB()
	if err != nil {
		return nil, err
	}
	lock, _ := databaseLocks.LoadOrStore(pool, new(sync.Mutex))
	return lock.(*sync.Mutex), nil
}

func lockTransaction(tx *gorm.DB) error {
	if tx.Dialector.Name() == "postgres" {
		// Stable application-specific key; protects the empty-chain case too.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", int64(0x53464155444954)).Error; err != nil {
			return err
		}
	}
	return nil
}

func appendRow(tx *gorm.DB, row *model.AuditLog) error {
	var previous model.AuditLog
	err := tx.Select("hash").Order("id DESC").First(&previous).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	row.PrevHash = previous.Hash
	row.Hash, err = recordHash(row)
	if err != nil {
		return err
	}
	return tx.Create(row).Error
}

// Verify reads a single ordered snapshot and reports the first inconsistent row.
// A hash chain detects edits and interior deletions; an external checkpoint is
// required to prove that the entire chain or its tail has not been removed.
func (s *Service) Verify(ctx context.Context) (Verification, error) {
	result, _, err := s.verifySnapshot(ctx, nil)
	return result, err
}

func (s *Service) verifySnapshot(ctx context.Context, anchor *Checkpoint) (Verification, Checkpoint, error) {
	db := s.db.WithContext(ctx)
	rows, err := db.Model(&model.AuditLog{}).Order("id ASC").Rows()
	if err != nil {
		return Verification{}, Checkpoint{}, err
	}
	defer rows.Close()
	result := Verification{OK: true}
	tail := Checkpoint{}
	found := anchor == nil || anchor.ID == 0
	previous := ""
	for rows.Next() {
		var row model.AuditLog
		if err := db.ScanRows(rows, &row); err != nil {
			return Verification{}, Checkpoint{}, err
		}
		result.Checked++
		hash, err := recordHash(&row)
		if err != nil || row.PrevHash != previous || row.Hash != hash {
			result.OK, result.BrokenAt = false, row.ID
			return result, tail, nil
		}
		tail = Checkpoint{ID: row.ID, Hash: row.Hash, TS: row.TS.UTC()}
		if anchor != nil && row.ID == anchor.ID {
			found = row.Hash == anchor.Hash && row.TS.Equal(anchor.TS)
		}
		previous = row.Hash
	}
	if !found {
		result.OK, result.BrokenAt = false, anchor.ID
	}
	return result, tail, rows.Err()
}

func eventRow(event Event) (*model.AuditLog, error) {
	if event.ActorKind == "" || event.Action == "" || event.Result == "" {
		return nil, errors.New("audit actor kind, action and result are required")
	}
	detail, err := eventDetail(event.Detail)
	if err != nil {
		return nil, err
	}
	ts := event.TS
	if ts.IsZero() {
		ts = time.Now()
	}
	return &model.AuditLog{
		TS: ts.UTC().Truncate(time.Microsecond), ActorKind: event.ActorKind, ActorID: event.ActorID, ActorName: event.ActorName,
		Action: event.Action, ResourceKind: event.ResourceKind, ResourceID: event.ResourceID, Result: event.Result,
		Detail: string(detail), IP: event.IP, RequestID: event.RequestID,
	}, nil
}
