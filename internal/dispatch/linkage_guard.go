package dispatch

import (
	"context"
	"errors"
	"strings"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

// AuthorizeChange protects an already persisted linked ticket when its own
// approval or crash recovery later executes it. The approver is never the
// delivery identity. This hook performs metadata reads only, never ITSM I/O.
func (s *Service) AuthorizeChange(ctx context.Context, id int64) error {
	var child model.Change
	if err := s.db.WithContext(ctx).First(&child, id).Error; err != nil {
		return auth.SafeError(err)
	}
	if child.Status != "approved" || !strings.HasPrefix(child.IdempotencyKey, "dispatch:") {
		return nil
	}
	var record model.DispatchRecord
	err := s.db.WithContext(ctx).Where("request_key = ? AND source_change_id > 0", strings.TrimPrefix(child.IdempotencyKey, "dispatch:")).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return auth.SafeError(err)
	}
	actorID := record.ActorUserID
	if record.ActorKind == rbac.KindToken {
		actorID = record.ActorID
	}
	if child.RequesterKind != record.ActorKind || child.RequesterUserID != record.ActorUserID || child.RequesterID != actorID {
		return nil
	}
	var source model.Change
	if err := s.db.WithContext(ctx).First(&source, record.SourceChangeID).Error; err != nil {
		return auth.SafeError(err)
	}
	actor := approvalActor(ctx, source)
	link := approvalLink{rule: Rule{ID: record.RuleID}, match: Match{RuleID: record.RuleID, DeviceID: record.DeviceID, DedupKey: record.DedupKey}}
	err = s.withDispatcher(actor, func(tx *gorm.DB, p *rbac.Principal) error {
		return authorizeApprovalReservation(tx, p, source, []approvalLink{link})
	})
	if err != nil {
		return errors.Join(err, s.recordApprovalBlocked(actor, source, err, &link))
	}
	return nil
}
