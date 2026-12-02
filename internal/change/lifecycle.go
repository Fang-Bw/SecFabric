package change

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
)

// SetLifecycleHook registers a downstream observer of durable change timelines.
// The observer runs after metadata transactions and execution leases have been
// released, so it may safely create governed changes of its own.
func (s *Service) SetLifecycleHook(hook func(context.Context, int64) error) {
	s.hookMu.Lock()
	defer s.hookMu.Unlock()
	s.lifecycleHook = hook
}

// SetLifecycleRecoveryHook adds recovery of downstream durable events to the
// existing scheduler. The callback runs outside the scheduler lease.
func (s *Service) SetLifecycleRecoveryHook(hook func(context.Context) error) {
	s.hookMu.Lock()
	defer s.hookMu.Unlock()
	s.lifecycleRecoveryHook = hook
}

func (s *Service) recoverLifecycle(ctx context.Context) error {
	s.hookMu.RLock()
	hook := s.lifecycleRecoveryHook
	s.hookMu.RUnlock()
	if hook == nil {
		return nil
	}
	return hook(ctx)
}

func (s *Service) notifyLifecycle(ctx context.Context, id int64) {
	s.hookMu.RLock()
	hook := s.lifecycleHook
	s.hookMu.RUnlock()
	if hook == nil || id == 0 {
		return
	}
	if err := hook(ctx, id); err != nil {
		// A downstream outage must never undo or misreport an already committed
		// security action. The observer recovers from the persisted timeline.
		logx.Error("Change lifecycle observer failed (SF_CHANGE_OBSERVER); pending events remain available for recovery")
	}
}

// SetApplyGuard adds a metadata-only authorization check immediately before a
// durable change can execute, including independent approval and crash recovery.
// It must not perform downstream network I/O.
func (s *Service) SetApplyGuard(guard func(context.Context, int64) error) {
	s.hookMu.Lock()
	defer s.hookMu.Unlock()
	s.applyGuard = guard
}
func (s *Service) authorizeApply(ctx context.Context, id int64) error {
	s.hookMu.RLock()
	guard := s.applyGuard
	s.hookMu.RUnlock()
	if guard == nil {
		return nil
	}
	return guard(ctx, id)
}
