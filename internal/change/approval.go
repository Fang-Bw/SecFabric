package change

import (
	"context"
	"strings"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

func eligible(p *rbac.Principal, row model.Change, c Settings) bool {
	return p.Permissions.Has(rbac.ChangeApprove) && (c.AllowSelfApproval || p.UserID != row.RequesterUserID)
}
func (s *Service) Approvals(ctx context.Context, status string) ([]Detail, error) {
	out := []Detail{}
	if status != "" && status != "pending" {
		return out, auth.Invalid("Only pending approvals are supported")
	}
	err := s.auth.WithActor(ctx, rbac.ChangeApprove, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var rows []model.Change
		if err := tx.Where("status = ?", "pending_approval").Order("id DESC").Find(&rows).Error; err != nil {
			return err
		}
		var err error
		out, err = s.visibleDetails(tx, p, rows, true)
		return err
	})
	return out, err
}
func (s *Service) Decide(ctx context.Context, id int64, decision, comment string) (Detail, error) {
	comment = strings.TrimSpace(comment)
	if comment == "" || len(comment) > 4096 {
		return Detail{}, auth.Invalid("An approval or rejection comment is required")
	}
	if decision != "approve" && decision != "reject" {
		return Detail{}, auth.Invalid("Invalid approval decision")
	}
	execute := false
	err := s.auth.WithActor(ctx, rbac.ChangeApprove, false, func(tx *gorm.DB, p *rbac.Principal) error {
		row, e := s.scoped(tx, p, id)
		if e != nil {
			return e
		}
		if row.Status != "pending_approval" {
			return auth.Conflict("Change is not awaiting approval")
		}
		c, e := settings(tx)
		if e != nil {
			return e
		}
		if !eligible(p, row, c) {
			return metastore.Error(403, "SF_SELF_APPROVAL", "Requester cannot approve their own change")
		}
		var count int64
		if e = tx.Model(&model.Approval{}).Where("change_id = ? AND approver_id = ?", id, p.UserID).Count(&count).Error; e != nil {
			return e
		}
		if count > 0 {
			return auth.Conflict("Approver has already voted")
		}
		vote := model.Approval{ChangeID: id, ApproverID: p.UserID, Decision: decision, Comment: comment, CreatedAt: s.now()}
		if e = tx.Create(&vote).Error; e != nil {
			return e
		}
		if e = auditSelfApproval(ctx, tx, p, row, decision); e != nil {
			return e
		}
		if e = metastore.Audit(ctx, tx, p, "change.vote", "change", id, "success", map[string]any{"decision": decision}); e != nil {
			return e
		}
		if decision == "reject" {
			return s.transition(ctx, tx, p, &row, "rejected")
		}
		if e = tx.Model(&model.Approval{}).Where("change_id = ? AND decision = ?", id, "approve").Count(&count).Error; e != nil {
			return e
		}
		if count < row.ApprovalsRequired {
			return nil
		}
		row.ApprovedBy = "reviewers"
		execute = true
		return s.transition(ctx, tx, p, &row, "approved")
	})
	if err != nil {
		return Detail{}, err
	}
	if execute {
		if err = s.apply(ctx, id); err != nil {
			return Detail{}, auth.SafeError(err)
		}
	} else {
		s.notifyLifecycle(ctx, id)
	}
	return s.readFor(ctx, id, rbac.ChangeApprove)
}
func (s *Service) Cancel(ctx context.Context, id int64, comment string) (Detail, error) {
	err := s.auth.WithActor(ctx, "", false, func(tx *gorm.DB, p *rbac.Principal) error {
		row, e := s.scoped(tx, p, id)
		if e != nil {
			return e
		}
		if row.Status != "pending_approval" {
			return auth.Conflict("Only pending changes can be canceled")
		}
		if p.UserID != row.RequesterUserID {
			if !p.Permissions.Has(rbac.ChangeApprove) {
				return auth.Forbidden()
			}
			if _, e := s.scoped(tx, p.WithScope(p.ScopeFor(rbac.ChangeApprove)), id); e != nil {
				return e
			}
		}
		if e = metastore.Audit(ctx, tx, p, "change.cancel_requested", "change", id, "success", map[string]any{"comment": strings.TrimSpace(comment)}); e != nil {
			return e
		}
		return s.transition(ctx, tx, p, &row, "canceled")
	})
	if err != nil {
		return Detail{}, err
	}
	s.notifyLifecycle(ctx, id)
	return s.readFor(ctx, id, "")
}

func auditSelfApproval(ctx context.Context, tx *gorm.DB, p *rbac.Principal, row model.Change, decision string) error {
	if decision != "approve" || p.UserID != row.RequesterUserID {
		return nil
	}
	return metastore.Audit(ctx, tx, p, "change.self_approved", "change", row.ID, "success", nil)
}
