package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Record denied background delivery without impersonating a privileged actor.
// Only fixed error codes and routing metadata are stored, never event contents.
func (s *Service) recordApprovalBlocked(ctx context.Context, source model.Change, cause error, only *approvalLink) error {
	var denied *auth.Error
	if !errors.As(cause, &denied) || (denied.Status != 401 && denied.Status != 403 && denied.Status != 404) {
		return nil
	}
	persist, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.auth.Transaction(persist, func(tx *gorm.DB) error {
		var timeline []change.Timeline
		if err := json.Unmarshal([]byte(source.Timeline), &timeline); err != nil {
			return err
		}
		var records []model.DispatchRecord
		if err := tx.Where("source_change_id = ?", source.ID).Find(&records).Error; err != nil {
			return err
		}
		links := []model.DispatchRecord{}
		existing := map[string]model.DispatchRecord{}
		for _, record := range records {
			existing[record.RequestKey] = record
			if record.RuleID > 0 && record.EventStatus == "pending_approval" {
				links = append(links, record)
			}
		}
		if only != nil {
			links = []model.DispatchRecord{deniedApprovalLink(links, *only)}
		} else if len(links) == 0 {
			links = append(links, model.DispatchRecord{DedupKey: fmt.Sprintf("change:%d", source.ID)})
		}
		p, _ := rbac.PrincipalFromContext(approvalActor(persist, source))
		for _, link := range links {
			if err := s.blockFirstUndelivered(persist, tx, p, source, link, timeline, existing, denied.Code); err != nil {
				return err
			}
		}
		return nil
	})
}
func (s *Service) blockFirstUndelivered(ctx context.Context, tx *gorm.DB, p *rbac.Principal, source model.Change, link model.DispatchRecord, timeline []change.Timeline, existing map[string]model.DispatchRecord, code string) error {
	rule := Rule{ID: link.RuleID}
	match := Match{RuleID: link.RuleID, DeviceID: link.DeviceID, DedupKey: link.DedupKey, TicketID: link.TicketID, TicketNumber: link.TicketNumber, TicketURL: link.TicketURL}
	for index, event := range timeline {
		if !approvalStatus(event.Status) {
			continue
		}
		key := requestHash(rule, match, p, approvalEventKey(source.ID, index, event.Status))
		previous := existing[key]
		if previous.Result == "created" || previous.Result == "commented" {
			continue
		}
		if previous.Result == "failed" || (previous.Result == "blocked" && previous.FailureCode == code) {
			return nil
		}
		row := newRecord(s.now(), p, rule, match, key)
		row.SourceChangeID = source.ID
		row.EventStatus = event.Status
		row.Result = "blocked"
		row.FailureCode = code
		// Repeated scans update one denial record; restoring access can retry it only
		// after normal authorization succeeds in dispatchMutation.
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "rule_id"}, {Name: "request_key"}}, DoUpdates: clause.AssignmentColumns([]string{"result", "failure_code", "updated_at"})}).Create(&row).Error; err != nil {
			return err
		}
		return metastore.Audit(ctx, tx, nil, "dispatch.blocked", "change", source.ID, "blocked", map[string]any{"ruleId": link.RuleID, "deviceId": link.DeviceID, "actorKind": p.Kind, "actorUserId": p.UserID, "failureCode": code})
	}
	return nil
}

func deniedApprovalLink(links []model.DispatchRecord, only approvalLink) model.DispatchRecord {
	// Retain the first created ticket's routing reference when a later comment is
	// denied before its own reservation exists. A retry must remain a comment.
	for _, link := range links {
		if link.RuleID == only.rule.ID && link.DeviceID == only.match.DeviceID {
			return link
		}
	}
	return model.DispatchRecord{RuleID: only.rule.ID, DeviceID: only.match.DeviceID, DedupKey: only.match.DedupKey, TicketID: only.match.TicketID, TicketNumber: only.match.TicketNumber, TicketURL: only.match.TicketURL}
}
