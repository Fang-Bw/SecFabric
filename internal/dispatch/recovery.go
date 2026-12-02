package dispatch

import (
	"context"
	"errors"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/zeromicro/go-zero/core/logx"
)

const recoveryBatchSize = 100

// QueueChange is the production lifecycle callback. It never performs network
// I/O. The transaction's dispatch_pending marker survives a lost wake or restart.
func (s *Service) QueueChange(ctx context.Context, _ int64) error { return s.QueueRecovery(ctx) }
func (s *Service) QueueRecovery(context.Context) error {
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return nil
}

// Run is independent of the change/TTL scheduler: slow ticket delivery cannot
// delay any security action, including another source's automatic rollback.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		if err := s.ReplayChanges(ctx); err != nil && ctx.Err() == nil {
			logx.Error("Dispatch recovery incomplete (SF_DISPATCH_RECOVERY); inspect dispatch records")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-s.wake:
		}
	}
}

// ReplayChanges reads at most one indexed batch of dirty source IDs. A rotating
// cursor prevents permanently blocked sources from starving higher IDs. Completed
// sources are excluded by the index until a new transition marks them dirty.
func (s *Service) ReplayChanges(ctx context.Context) error {
	s.replayMu.Lock()
	defer s.replayMu.Unlock()
	ids, err := s.pendingSources(ctx, s.replayAfter)
	if err != nil {
		return auth.SafeError(err)
	}
	if len(ids) == 0 && s.replayAfter != 0 {
		s.replayAfter = 0
		ids, err = s.pendingSources(ctx, 0)
	}
	if err != nil {
		return auth.SafeError(err)
	}
	var failures []error
	for _, id := range ids {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		s.replayAfter = id
		if err := s.OnChange(ctx, id); err != nil {
			failures = append(failures, auth.SafeError(err))
		}
	}
	return errors.Join(failures...)
}
func (s *Service) pendingSources(ctx context.Context, after int64) ([]int64, error) {
	var ids []int64
	err := s.db.WithContext(ctx).Model(&model.Change{}).Where("dispatch_pending = ? AND id > ?", true, after).Order("id").Limit(recoveryBatchSize).Pluck("id", &ids).Error
	return ids, err
}
