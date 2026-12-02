package dispatch

import (
	"context"
	"errors"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/lease"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

func (s *Service) dispatchEvent(ctx context.Context, r Rule, m Match, key string) (Match, error) {
	var out Match
	err := lease.With(ctx, s.db, gateName(r, m), 30*time.Second, func(ctx context.Context) error {
		var row model.DispatchRecord
		var duplicate bool
		err := s.withDispatcher(ctx, func(tx *gorm.DB, p *rbac.Principal) error {
			var e error
			row, duplicate, e = s.reserveEvent(tx, p, r, m, key)
			return e
		})
		if err != nil {
			return err
		}
		if duplicate && row.Result != "pending" {
			out = replayedMatch(m, row)
			return nil
		}
		if row.Result == "suppressed" {
			out = recordMatch(m, row)
			return nil
		}
		out, err = s.executeReserved(ctx, r, m, row)
		return err
	})
	return out, err
}
func (s *Service) reserveEvent(tx *gorm.DB, p *rbac.Principal, r Rule, m Match, key string) (model.DispatchRecord, bool, error) {
	requestKey := requestHash(r, m, p, key)
	var row model.DispatchRecord
	err := tx.Where("rule_id = ? AND request_key = ?", r.ID, requestKey).First(&row).Error
	if err == nil {
		return row, true, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return row, false, err
	}
	row = newRecord(s.now(), p, r, m, requestKey)
	if err = s.applyFloodGate(tx, r, &row); err != nil {
		return row, false, err
	}
	err = tx.Create(&row).Error
	return row, false, err
}
func (s *Service) applyFloodGate(tx *gorm.DB, r Rule, row *model.DispatchRecord) error {
	var records []model.DispatchRecord
	// Retain the anchored window even if the previous comment occurred later.
	err := tx.Where("rule_id = ? AND device_id = ? AND dedup_key = ? AND source_change_id = 0 AND (window_started_at > ? OR suppressed_until > ?)", r.ID, row.DeviceID, row.DedupKey, s.now().Add(-time.Duration(r.WindowSeconds)*time.Second), s.now()).Order("id").Find(&records).Error
	if err != nil {
		return err
	}
	var count int
	var lastSuppressed int64
	for _, previous := range records {
		if previous.Result == "failed" || previous.Result == "blocked" {
			continue
		}
		if previous.SuppressedCount > lastSuppressed {
			lastSuppressed = previous.SuppressedCount
		}
		if previous.SuppressedUntil != nil && previous.SuppressedUntil.After(s.now()) {
			row.SuppressedUntil = previous.SuppressedUntil
			row.WindowStartedAt = previous.WindowStartedAt
		}
		if previous.Result == "suppressed" {
			continue
		}
		if previous.Result == "pending" && previous.TicketID == "" {
			return auth.Conflict("An earlier dispatch is awaiting its ticket result; retry that submission first")
		}
		count++
		row.WindowStartedAt = previous.WindowStartedAt
		if previous.TicketID != "" {
			row.TicketID = previous.TicketID
			row.TicketNumber = previous.TicketNumber
			row.TicketURL = previous.TicketURL
		}
	}
	if row.SuppressedUntil == nil && count < r.WindowLimit {
		return nil
	}
	row.Result = "suppressed"
	row.SuppressedCount = lastSuppressed + 1
	if row.SuppressedUntil == nil && r.SuppressionSeconds > 0 {
		until := s.now().Add(time.Duration(r.SuppressionSeconds) * time.Second)
		row.SuppressedUntil = &until
	}
	return nil
}
func newRecord(now time.Time, p *rbac.Principal, r Rule, m Match, key string) model.DispatchRecord {
	return model.DispatchRecord{RuleID: r.ID, DedupKey: m.DedupKey, RequestKey: key, ActorKind: p.Kind, ActorID: principalID(p), ActorUserID: p.UserID, DeviceID: m.DeviceID, TicketID: m.TicketID, TicketNumber: m.TicketNumber, TicketURL: m.TicketURL, Result: "pending", EnrichmentError: m.EnrichmentError, EnrichmentMethod: m.EnrichmentMethod, WindowStartedAt: now, CreatedAt: now, UpdatedAt: now}
}
func recordMatch(m Match, row model.DispatchRecord) Match {
	m.Result = row.Result
	m.ChangeID = row.ChangeID
	m.TicketID = row.TicketID
	m.TicketNumber = row.TicketNumber
	m.TicketURL = row.TicketURL
	m.SuppressedCount = row.SuppressedCount
	m.EnrichmentError = row.EnrichmentError
	m.EnrichmentMethod = row.EnrichmentMethod
	m.FailureCode = recordFailureCode(row)
	m.FailureMessage = failureMessage(m.FailureCode)
	return m
}
func (s *Service) persistRecord(ctx context.Context, row model.DispatchRecord) error {
	// The remote operation may already have completed when the HTTP caller leaves.
	persist, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.auth.Transaction(persist, func(tx *gorm.DB) error {
		if err := tx.Save(&row).Error; err != nil {
			return err
		}
		return metastore.Audit(persist, tx, nil, "dispatch."+row.Result, "dispatch_record", row.ID, row.Result, map[string]any{"ruleId": row.RuleID, "deviceId": row.DeviceID, "changeId": row.ChangeID, "sourceChangeId": row.SourceChangeID, "enrichmentError": row.EnrichmentError})
	})
}

func replayedMatch(m Match, row model.DispatchRecord) Match {
	m = recordMatch(m, row)
	if row.Result == "created" || row.Result == "commented" {
		m.Result = "duplicate"
	}
	return m
}
