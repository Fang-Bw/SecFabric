package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/lease"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"gorm.io/gorm"
)

type approvalLink struct {
	rule  Rule
	match Match
}

// OnChange delivers the relevant entries of a committed change timeline. The
// per-source lease and durable mutation keys preserve order across concurrent
// callbacks and process restarts without replaying uncertain external writes.
func (s *Service) OnChange(ctx context.Context, id int64) error {
	var source model.Change
	if err := s.db.WithContext(ctx).First(&source, id).Error; err != nil {
		return auth.SafeError(err)
	}
	if source.Risk != "L2" || strings.HasPrefix(source.Capability, "ticket.") {
		return nil
	}
	return lease.With(ctx, s.db, fmt.Sprintf("dispatch:change:%d", id), 30*time.Second, func(ctx context.Context) error {
		if err := s.db.WithContext(ctx).First(&source, id).Error; err != nil {
			return err
		}
		if err := s.linkApproval(ctx, source); err != nil {
			return err
		}
		// Do not clear a newer transition committed while this delivery was running.
		return s.db.WithContext(ctx).Model(&model.Change{}).Where("id = ? AND timeline = ?", source.ID, source.Timeline).Update("dispatch_pending", false).Error
	})
}

func (s *Service) linkApproval(ctx context.Context, source model.Change) error {
	ctx = withAssetRequest(ctx)
	var timeline []change.Timeline
	if err := json.Unmarshal([]byte(source.Timeline), &timeline); err != nil {
		return auth.SafeError(err)
	}
	start := approvalStart(timeline)
	if start < 0 {
		return nil
	}
	ctx = approvalActor(ctx, source)
	complete, err := s.approvalDeliveryComplete(ctx, source, timeline, start)
	if err != nil || complete {
		return err
	}
	plan, err := s.authorizeApproval(ctx, source)
	if err != nil {
		return errors.Join(err, s.recordApprovalBlocked(ctx, source, err, nil))
	}
	definition, _, err := registry.LookupCapability(s.db.WithContext(ctx), source.Capability)
	if err != nil {
		return err
	}
	source.RequesterName, err = s.linkageUserName(ctx, source.RequesterUserID, source.RequesterName, source.RequesterName)
	if err != nil {
		return err
	}
	event := approvalEvent(source, plan, definition)
	links, err := s.approvalLinks(ctx, source, event)
	if err != nil {
		return errors.Join(err, s.recordApprovalBlocked(ctx, source, err, nil))
	}
	setApprovalBatchSize(links)
	var failures []error
	for _, link := range links {
		if err := s.deliverApproval(ctx, source, timeline, start, link); err != nil {
			failures = append(failures, err, s.recordApprovalBlocked(ctx, source, err, &link))
		}
	}
	return errors.Join(failures...)
}

func setApprovalBatchSize(links []approvalLink) {
	devices := make(map[int64]bool, len(links))
	for _, link := range links {
		devices[link.match.DeviceID] = true
	}
	for index := range links {
		links[index].match.batchSize = len(devices)
	}
}

func (s *Service) approvalDeliveryComplete(ctx context.Context, source model.Change, timeline []change.Timeline, start int) (bool, error) {
	var records []model.DispatchRecord
	err := s.db.WithContext(ctx).Where("source_change_id = ?", source.ID).Find(&records).Error
	if err != nil {
		return false, auth.SafeError(err)
	}
	if len(records) == 0 {
		var count int64
		err := s.db.WithContext(ctx).Model(&model.DispatchRule{}).Where("rule_type = ? AND enabled = ? AND created_at <= ?", "change_approval", true, source.CreatedAt).Count(&count).Error
		return count == 0, auth.SafeError(err)
	}
	p, _ := rbac.PrincipalFromContext(ctx)
	completed := map[string]bool{}
	links := []model.DispatchRecord{}
	for _, record := range records {
		completed[record.RequestKey] = record.Result == "created" || record.Result == "commented"
		if record.EventStatus == "pending_approval" && record.RuleID > 0 {
			links = append(links, record)
		}
	}
	for _, link := range links {
		if !approvalTimelineComplete(p, link, timeline, start, completed) {
			return false, nil
		}
	}
	return len(links) > 0, nil
}

func approvalTimelineComplete(p *rbac.Principal, link model.DispatchRecord, timeline []change.Timeline, start int, completed map[string]bool) bool {
	for index := start; index < len(timeline); index++ {
		if !approvalStatus(timeline[index].Status) {
			continue
		}
		match := Match{DeviceID: link.DeviceID, DedupKey: link.DedupKey}
		key := approvalEventKey(link.SourceChangeID, index, timeline[index].Status)
		if !completed[requestHash(Rule{ID: link.RuleID}, match, p, key)] {
			return false
		}
	}
	return true
}

func approvalActor(ctx context.Context, source model.Change) context.Context {
	if source.RequesterKind == rbac.KindSession || source.RequesterKind == rbac.KindUser {
		return auth.WithWorkflowUser(ctx, source.RequesterUserID)
	}
	p := &rbac.Principal{Kind: source.RequesterKind, UserID: source.RequesterUserID}
	if source.RequesterKind == rbac.KindToken {
		p.TokenID = source.RequesterID
	}
	return rbac.WithPrincipal(ctx, p)
}

func (s *Service) authorizeApproval(ctx context.Context, source model.Change) ([]change.PlanTarget, error) {
	var plan []change.PlanTarget
	if err := json.Unmarshal([]byte(source.Plan), &plan); err != nil {
		return nil, auth.SafeError(err)
	}
	err := s.auth.WithActor(ctx, rbac.DispatchExecute, false, func(tx *gorm.DB, p *rbac.Principal) error {
		if !p.Permissions.Has(rbac.ChangeCreate) {
			return auth.Forbidden()
		}
		ids := make([]int64, 0, len(plan))
		for _, target := range plan {
			ids = append(ids, target.DeviceID)
		}
		_, err := query.Select(tx, p.Scope, query.Selector{DeviceIDs: ids})
		return err
	})
	return plan, err
}

func (s *Service) approvalLinks(ctx context.Context, source model.Change, event map[string]any) ([]approvalLink, error) {
	var records []model.DispatchRecord
	err := s.db.WithContext(ctx).Where("source_change_id = ? AND event_status = ? AND rule_id > 0", source.ID, "pending_approval").Order("id").Find(&records).Error
	if err != nil {
		return nil, auth.SafeError(err)
	}
	if len(records) > 0 {
		links := make([]approvalLink, 0, len(records))
		for _, record := range records {
			link, err := s.restoreApprovalLink(ctx, source, event, record)
			if err != nil {
				return nil, err
			}
			links = append(links, link)
		}
		return links, nil
	}
	links, err := s.newApprovalLinks(ctx, source, event)
	if err != nil {
		return nil, err
	}
	if err := s.reserveApprovalLinks(ctx, source, links); err != nil {
		return nil, err
	}
	return links, nil
}

func (s *Service) newApprovalLinks(ctx context.Context, source model.Change, event map[string]any) ([]approvalLink, error) {
	var rows []model.DispatchRule
	// A newly installed rule must not create tickets for historical changes.
	err := s.db.WithContext(ctx).Where("rule_type = ? AND enabled = ? AND created_at <= ?", "change_approval", true, source.CreatedAt).Order("sort_order, id").Find(&rows).Error
	if err != nil {
		return nil, auth.SafeError(err)
	}
	links := []approvalLink{}
	for _, row := range rows {
		rule, err := decodeRule(row)
		if err != nil {
			return nil, err
		}
		selected, err := s.matchApprovalRule(ctx, source, rule, event)
		if err != nil {
			return nil, err
		}
		links = append(links, selected...)
		if len(selected) > 0 && !rule.ContinueMatching {
			break
		}
	}
	return links, nil
}

func (s *Service) matchApprovalRule(ctx context.Context, source model.Change, rule Rule, event map[string]any) ([]approvalLink, error) {
	event = maps.Clone(event)
	enrichmentMethod, enrichmentError := s.enrich(ctx, rule, event)
	matcher, err := filter.Compile(rule.Filter, ruleFields(rule.Kind))
	if err != nil {
		return nil, auth.Invalid("Invalid approval dispatch filter")
	}
	if !matcher.Match(event) {
		return nil, nil
	}
	ticket, err := renderApprovalTicket(source, rule, event)
	if err != nil {
		return nil, err
	}
	devices, err := s.targetDevices(ctx, rule.Target, "ticket.create")
	if err != nil {
		return nil, err
	}
	links := make([]approvalLink, 0, len(devices))
	for _, device := range devices {
		links = append(links, approvalLink{rule: rule, match: Match{RuleID: rule.ID, RuleName: rule.Name, DeviceID: device.ID, DedupKey: fmt.Sprintf("change:%d", source.ID), Ticket: ticket, EnrichmentError: enrichmentError, EnrichmentMethod: enrichmentMethod}})
	}
	return links, nil
}

func (s *Service) deliverApproval(ctx context.Context, source model.Change, timeline []change.Timeline, start int, link approvalLink) error {
	devices, err := s.targetDevices(ctx, query.Selector{DeviceIDs: []int64{link.match.DeviceID}}, "ticket.comment")
	if err != nil {
		return err
	}
	if len(devices) != 1 {
		return auth.Invalid("Approval ticket target must support comments")
	}
	match := link.match
	for index := start; index < len(timeline); index++ {
		event := timeline[index]
		if !approvalStatus(event.Status) {
			continue
		}
		if index > start {
			comment, err := s.approvalComment(ctx, source, event)
			if err != nil {
				return err
			}
			match.Ticket = map[string]any{"description": comment}
		}
		key := approvalEventKey(source.ID, index, event.Status)
		result, err := s.dispatchMutation(ctx, link.rule, match, key, source.ID, event.Status)
		if err != nil {
			return err
		}
		if result.TicketID == "" || result.Result == "failed" || result.Result == "pending" {
			return auth.Conflict("Approval ticket delivery is incomplete; later status comments remain queued")
		}
		match = result
	}
	return nil
}

func approvalEventKey(id int64, index int, status string) string {
	return fmt.Sprintf("change:%d:timeline:%d:%s", id, index, status)
}

func approvalStart(timeline []change.Timeline) int {
	for index, event := range timeline {
		if event.Status == "pending_approval" {
			return index
		}
	}
	return -1
}

func approvalStatus(status string) bool {
	switch status {
	case "pending_approval", "approved", "rejected", "canceled", "succeeded", "partially_failed", "failed", "rolled_back", "rollback_failed":
		return true
	}
	return false
}
