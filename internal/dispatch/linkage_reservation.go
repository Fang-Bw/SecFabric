package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

// Reserve the entire matched set in one transaction before the first external
// write. The presence of initial records then represents a complete target set,
// including targets whose governed change has not yet been submitted.
func (s *Service) reserveApprovalLinks(ctx context.Context, source model.Change, links []approvalLink) error {
	if len(links) == 0 {
		return nil
	}
	var timeline []change.Timeline
	if err := json.Unmarshal([]byte(source.Timeline), &timeline); err != nil {
		return auth.SafeError(err)
	}
	return s.withDispatcher(ctx, func(tx *gorm.DB, p *rbac.Principal) error {
		if err := authorizeApprovalReservation(tx, p, source, links); err != nil {
			return err
		}
		key := approvalEventKey(source.ID, approvalStart(timeline), "pending_approval")
		records := make([]model.DispatchRecord, 0, len(links))
		for _, link := range links {
			record := newRecord(s.now(), p, link.rule, link.match, requestHash(link.rule, link.match, p, key))
			record.SourceChangeID, record.EventStatus = source.ID, "pending_approval"
			records = append(records, record)
		}
		return tx.CreateInBatches(records, 100).Error
	})
}

func authorizeApprovalReservation(tx *gorm.DB, p *rbac.Principal, source model.Change, links []approvalLink) error {
	var plan []change.PlanTarget
	if err := json.Unmarshal([]byte(source.Plan), &plan); err != nil {
		return err
	}
	ids := make([]int64, 0, len(plan)+len(links))
	for _, target := range plan {
		ids = append(ids, target.DeviceID)
	}
	for _, link := range links {
		ids = append(ids, link.match.DeviceID)
	}
	devices, err := query.Select(tx, p.Scope, query.Selector{DeviceIDs: ids})
	if err != nil {
		return err
	}
	for _, capabilityID := range []string{"ticket.create", "ticket.comment"} {
		supported, err := capableDevices(tx, devices, capabilityID)
		if err != nil {
			return err
		}
		if !approvalTargetsSupported(links, supported) {
			return auth.Invalid("Approval ticket targets must support creation and comments")
		}
	}
	return nil
}

func approvalTargetsSupported(links []approvalLink, devices []model.Device) bool {
	available := make(map[int64]bool, len(devices))
	for _, device := range devices {
		available[device.ID] = true
	}
	for _, link := range links {
		if !available[link.match.DeviceID] {
			return false
		}
	}
	return true
}

func (s *Service) restoreApprovalLink(ctx context.Context, source model.Change, event map[string]any, record model.DispatchRecord) (approvalLink, error) {
	rule := Rule{ID: record.RuleID, Name: "Change approval", Type: "change_approval", Kind: "event", TicketType: "change", Template: Template{Title: "Approval: ${action}", Description: "${detail}", Priority: "p3"}, DedupKeyTemplate: "${object}"}
	link := approvalLink{rule: rule, match: Match{RuleID: record.RuleID, DeviceID: record.DeviceID, DedupKey: record.DedupKey, EnrichmentError: record.EnrichmentError, EnrichmentMethod: record.EnrichmentMethod}}
	// A committed mutation is authoritative. Do not make recovery depend on a
	// modified template or repeat any lookup when only its outcome is needed.
	committed := record.Result != "pending" && record.Result != "blocked"
	var err error
	link.rule, err = s.restoreApprovalRule(ctx, rule)
	if err != nil {
		return link, err
	}
	if !committed {
		_, committed, err = s.existingChange(ctx, record)
		if err != nil {
			return link, err
		}
	}
	if committed {
		// Keep the current name for the governed reason, but committed work must
		// remain recoverable after a template is edited or becomes invalid.
		name := link.rule.Name
		link.rule = rule
		link.rule.Name = name
	}
	if !committed {
		event = maps.Clone(event)
		link.match.EnrichmentMethod, link.match.EnrichmentError = s.enrich(ctx, link.rule, event)
	}
	link.match.RuleName = link.rule.Name
	link.match.Ticket, err = renderApprovalTicket(source, link.rule, event)
	return link, err
}

func (s *Service) restoreApprovalRule(ctx context.Context, fallback Rule) (Rule, error) {
	var row model.DispatchRule
	err := s.db.WithContext(ctx).First(&row, fallback.ID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fallback, nil
	}
	if err != nil {
		return Rule{}, auth.SafeError(err)
	}
	return decodeRule(row)
}

func renderApprovalTicket(source model.Change, rule Rule, event map[string]any) (map[string]any, error) {
	ticket, _, err := renderTicket(rule, event)
	if err != nil {
		return nil, err
	}
	ticket["type"] = "change"
	ticket["external_ref"] = fmt.Sprintf("secfabric:change:%d", source.ID)
	summary := event["detail"].(string)
	description := ticket["description"].(string)
	if !strings.Contains(description, summary) {
		description += "\n\n" + summary
	}
	if len(description) > 65536 {
		return nil, auth.Invalid("Approval ticket description is too long after the required plan summary")
	}
	ticket["description"] = description
	return ticket, nil
}
