package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/lease"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

// dispatchMutation is the shared governed write path for lifecycle links. The
// source ID and status are metadata, not part of the external event payload.
func (s *Service) dispatchMutation(ctx context.Context, r Rule, m Match, key string, sourceID int64, status string) (Match, error) {
	var out Match
	err := lease.With(ctx, s.db, gateName(r, m)+":mutation", 30*time.Second, func(ctx context.Context) error {
		var row model.DispatchRecord
		duplicate := false
		err := s.withDispatcher(ctx, func(tx *gorm.DB, p *rbac.Principal) error {
			if sourceID > 0 {
				var source model.Change
				if err := tx.First(&source, sourceID).Error; err != nil {
					return err
				}
				if err := authorizeApprovalReservation(tx, p, source, []approvalLink{{rule: r, match: m}}); err != nil {
					return err
				}
			}
			requestKey := requestHash(r, m, p, key)
			e := tx.Where("rule_id = ? AND request_key = ?", r.ID, requestKey).First(&row).Error
			if e == nil {
				duplicate = true
				if row.Result == "blocked" {
					row.Result = "pending"
					row.FailureCode = ""
					return tx.Save(&row).Error
				}
				return nil
			}
			if !errors.Is(e, gorm.ErrRecordNotFound) {
				return e
			}
			row = newRecord(s.now(), p, r, m, requestKey)
			row.SourceChangeID = sourceID
			row.EventStatus = status
			return tx.Create(&row).Error
		})
		if err != nil {
			return err
		}
		if duplicate && row.Result != "pending" {
			out = replayedMatch(m, row)
			return nil
		}
		out, err = s.executeReserved(ctx, r, m, row)
		return err
	})
	return out, err
}
func (s *Service) executeReserved(ctx context.Context, r Rule, m Match, row model.DispatchRecord) (Match, error) {
	// Recheck explicit scope even for a reserved record after a process restart.
	capabilityID := "ticket.create"
	if row.TicketID != "" {
		capabilityID = "ticket.comment"
	}
	devices, err := s.targetDevices(ctx, query.Selector{DeviceIDs: []int64{m.DeviceID}}, capabilityID)
	if err != nil || len(devices) != 1 {
		return m, auth.Forbidden()
	}
	key := "dispatch:" + row.RequestKey
	existing, found, err := s.existingChange(ctx, row)
	if err != nil {
		return m, err
	}
	if found {
		return s.finishRecord(ctx, m, row, existing)
	}
	input := maps.Clone(m.Ticket)
	reason, _ := input["reason"].(string)
	if utf8.RuneCountInString(strings.TrimSpace(reason)) < 4 {
		reason = "Dispatch rule: " + r.Name
	}
	delete(input, "reason")
	if row.TicketID != "" {
		input = map[string]any{"ticket_id": row.TicketID, "body": m.Ticket["description"], "visibility": "internal"}
	}
	detail, err := s.changes.Create(ctx, change.Request{DispatchGenerated: true, BatchSize: m.batchSize, Capability: capabilityID, Selector: query.Selector{DeviceIDs: []int64{m.DeviceID}}, Input: input, Reason: reason, IdempotencyKey: key})
	if err != nil {
		var denied *auth.Error
		if errors.As(err, &denied) && (denied.Status == 401 || denied.Status == 403 || denied.Status == 404) {
			return m, err
		}
		// A committed change is authoritative even when its HTTP caller was canceled.
		recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		saved, ok, e := s.existingChange(recovery, row)
		if e != nil {
			return m, e
		}
		if ok {
			return s.finishRecord(recovery, m, row, saved)
		}
		row.Result = "failed"
		row.FailureCode = errorFailureCode(err)
		row.UpdatedAt = s.now()
		if e = s.persistRecord(recovery, row); e != nil {
			return m, e
		}
		return recordMatch(m, row), nil
	}
	return s.finishRecord(ctx, m, row, detail)
}
func (s *Service) existingChange(ctx context.Context, reservation model.DispatchRecord) (change.Detail, bool, error) {
	var row model.Change
	actorID := reservation.ActorUserID
	if reservation.ActorKind == rbac.KindToken {
		actorID = reservation.ActorID
	}
	err := s.db.WithContext(ctx).Where("idempotency_key = ? AND requester_kind = ? AND requester_user_id = ? AND requester_id = ?", "dispatch:"+reservation.RequestKey, reservation.ActorKind, reservation.ActorUserID, actorID).Order("id DESC").First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return change.Detail{}, false, nil
	}
	if err != nil {
		return change.Detail{}, false, err
	}
	var targets []model.ChangeTarget
	if err = s.db.WithContext(ctx).Where("change_id = ?", row.ID).Find(&targets).Error; err != nil {
		return change.Detail{}, false, err
	}
	expected := "ticket.create"
	if reservation.TicketID != "" {
		expected = "ticket.comment"
	}
	if row.Capability != expected || len(targets) != 1 || targets[0].DeviceID != reservation.DeviceID {
		return change.Detail{}, false, auth.Conflict("Dispatch idempotency key belongs to a different governed request")
	}
	detail := change.Detail{ID: row.ID, Status: row.Status, Error: row.Error}
	for _, target := range targets {
		t := change.Target{DeviceID: target.DeviceID}
		t.ErrorCode = target.Error
		if err = json.Unmarshal([]byte(target.Output), &t.Output); err != nil {
			return change.Detail{}, false, err
		}
		detail.Targets = append(detail.Targets, t)
	}
	return detail, true, nil
}
func (s *Service) finishRecord(ctx context.Context, m Match, row model.DispatchRecord, d change.Detail) (Match, error) {
	row.ChangeID = d.ID
	row.UpdatedAt = s.now()
	switch d.Status {
	case "succeeded":
		row.Result = "commented"
		if row.TicketID == "" {
			row.Result = "created"
			applyTicketReference(&row, d)
		}
		if row.TicketID == "" {
			row.Result = "failed"
		}
	case "created", "prechecked", "planned", "pending_approval", "approved", "applying", "verifying":
		row.Result = "pending"
	default:
		row.Result = "failed"
	}
	if row.Result == "failed" {
		row.FailureCode = detailFailureCode(d)
	}
	if err := s.persistRecord(ctx, row); err != nil {
		return m, err
	}
	return recordMatch(m, row), nil
}
func applyTicketReference(row *model.DispatchRecord, d change.Detail) {
	for _, target := range d.Targets {
		if target.DeviceID != row.DeviceID {
			continue
		}
		output, ok := target.Output.(map[string]any)
		if !ok {
			continue
		}
		row.TicketID, _ = output["ticket_id"].(string)
		row.TicketNumber, _ = output["number"].(string)
		row.TicketURL, _ = output["url"].(string)
	}
}
