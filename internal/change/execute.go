package change

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/lease"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

func (s *Service) apply(ctx context.Context, id int64) error {
	defer s.notifyLifecycle(ctx, id)
	return lease.With(ctx, s.db, fmt.Sprintf("change:%d", id), s.options.LeaseTTL, func(ctx context.Context) error {
		return s.applyLeased(ctx, id)
	})
}
func (s *Service) applyLeased(ctx context.Context, id int64) error {
	if err := s.authorizeApply(ctx, id); err != nil {
		return err
	}
	claimed, err := s.claimApply(ctx, id)
	if err != nil || !claimed {
		return err
	}
	if err = s.executeTargets(ctx, id, false, false); err != nil {
		return err
	}
	if err = s.transitionID(ctx, id, "verifying"); err != nil {
		return err
	}
	return s.finish(ctx, id, false)
}
func (s *Service) claimApply(ctx context.Context, id int64) (bool, error) {
	claimed := false
	err := s.auth.Transaction(ctx, func(tx *gorm.DB) error {
		var row model.Change
		if err := tx.First(&row, id).Error; err != nil {
			return err
		}
		if row.Status != "approved" {
			return nil
		}
		if denial := s.executionGuard(tx, row); denial != nil {
			return s.rejectExecution(ctx, tx, &row, denial)
		}
		claimed = true
		return s.transition(ctx, tx, nil, &row, "applying")
	})
	return claimed, err
}
func (s *Service) rejectExecution(ctx context.Context, tx *gorm.DB, row *model.Change, denial error) error {
	row.Error = device.Error(denial).Code
	if err := metastore.Audit(ctx, tx, nil, "change.guard_rejected", "change", row.ID, "denied", map[string]any{"code": row.Error}); err != nil {
		return err
	}
	if err := tx.Model(&model.ChangeTarget{}).Where("change_id = ?", row.ID).Updates(map[string]any{"status": "precheck_failed", "error": row.Error}).Error; err != nil {
		return err
	}
	return s.transition(ctx, tx, nil, row, "failed")
}
func (s *Service) transitionID(ctx context.Context, id int64, status string) error {
	return s.auth.Transaction(ctx, func(tx *gorm.DB) error {
		var row model.Change
		if err := tx.First(&row, id).Error; err != nil {
			return err
		}
		return s.transition(ctx, tx, nil, &row, status)
	})
}
func (s *Service) executeTargets(ctx context.Context, id int64, rollback, retry bool) error {
	var row model.Change
	if e := s.db.WithContext(ctx).First(&row, id).Error; e != nil {
		return e
	}
	var targets []model.ChangeTarget
	q := s.db.WithContext(ctx).Where("change_id = ?", id)
	if rollback {
		if retry {
			q = q.Where("status = ?", "rollback_failed")
		} else {
			q = q.Where("applied = ? AND status = ?", true, "succeeded")
		}
	}
	if e := q.Order("id").Find(&targets).Error; e != nil {
		return e
	}
	c, e := settings(s.db.WithContext(ctx))
	if e != nil {
		return e
	}
	slots := make(chan struct{}, c.Concurrency)
	failures := make(chan error, len(targets))
	var wg sync.WaitGroup
	for _, target := range targets {
		wg.Add(1)
		go func(t model.ChangeTarget) {
			defer wg.Done()
			failures <- s.executeLimited(ctx, slots, row, t, rollback)
		}(target)
	}
	wg.Wait()
	close(failures)
	for e := range failures {
		if e != nil {
			return e
		}
	}
	return nil
}
func (s *Service) executeLimited(ctx context.Context, slots chan struct{}, row model.Change, target model.ChangeTarget, rollback bool) error {
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	return s.executeTarget(ctx, row, target, rollback)
}
func (s *Service) executeTarget(ctx context.Context, row model.Change, target model.ChangeTarget, rollback bool) error {
	if !rollback && target.Status == "precheck_failed" {
		return nil
	}
	err := lease.With(ctx, s.db, fmt.Sprintf("device:%d", target.DeviceID), s.options.LeaseTTL, func(ctx context.Context) error {
		return s.executeLeased(ctx, row, target, rollback)
	})
	if err == nil {
		return nil
	}
	persist, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	// Preserve the latest checkpoint rather than overwriting it with the preview.
	var latest model.ChangeTarget
	if e := s.db.WithContext(persist).First(&latest, target.ID).Error; e != nil {
		return e
	}
	st := state(latest)
	st.Drift = true
	st.Status = "unknown"
	st.ErrorCode = "SF_LEASE_LOST"
	if rollback {
		st.Status = "rollback_failed"
	}
	return s.saveTarget(persist, target.ID, st)
}
func (s *Service) executeLeased(ctx context.Context, row model.Change, target model.ChangeTarget, rollback bool) error {
	ctx, cancel := context.WithTimeout(ctx, s.options.DeviceTimeout)
	defer cancel()
	st := state(target)
	var d model.Device
	if e := s.db.WithContext(ctx).First(&d, target.DeviceID).Error; e != nil {
		return e
	}
	if d.PackageName != target.PackageName || d.PackageVersion != target.PackageVersion || (!rollback && !d.UpdatedAt.Equal(target.DeviceRevision)) {
		st.Status = "failed"
		st.ErrorCode = "SF_DEVICE_CHANGED"
		if rollback {
			st.Status = "rollback_failed"
			st.Drift = true
		}
		return s.saveTarget(ctx, target.ID, st)
	}
	execution, e := s.devices.Execution(ctx, d)
	if e != nil {
		st.Status = "failed"
		st.ErrorCode = device.Error(e).Code
		if rollback {
			st.Status = "rollback_failed"
			st.Drift = true
		}
		return s.saveTarget(ctx, target.ID, st)
	}
	if e = s.db.WithContext(ctx).Model(&model.ChangeTarget{}).Where("id = ?", target.ID).Update("attempts", gorm.Expr("attempts + 1")).Error; e != nil {
		return e
	}
	save := func(st runner.MutationState) error { return s.saveTarget(ctx, target.ID, st) }
	if rollback {
		st, e = s.runner.Rollback(ctx, execution, row.Capability, st, save)
	} else {
		st, e = s.runner.Apply(ctx, execution, row.Capability, st.Cap, save)
	}
	if e != nil && st.ErrorCode == "" {
		st.Status = "unknown"
		st.Drift = true
		st.ErrorCode = "SF_EXECUTION_INTERRUPTED"
		if rollback {
			st.Status = "rollback_failed"
		}
	}
	// The outcome is already redacted. A canceled I/O context must not discard
	// the durable uncertainty marker used for recovery and drift alerts.
	persist, cancelPersist := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelPersist()
	return s.saveTarget(persist, target.ID, st)
}
func (s *Service) Rollback(ctx context.Context, id int64, reason string, retry bool) (Detail, error) {
	if len([]rune(strings.TrimSpace(reason))) < 4 {
		return Detail{}, guard("SF_GUARD_REASON", "Rollback reason must contain at least four characters")
	}
	err := s.auth.WithActor(ctx, rbac.ChangeRollback, false, func(tx *gorm.DB, p *rbac.Principal) error {
		row, e := s.scoped(tx, p, id)
		if e != nil {
			return e
		}
		if !rollbackAllowed(row.Status, retry) {
			return auth.Conflict("Change cannot be rolled back in its current state")
		}
		for _, target := range decode[[]PlanTarget](row.Plan) {
			if target.Excluded == "" && len(target.Irreversible) > 0 {
				return guard("SF_ROLLBACK_UNAVAILABLE", "This plan includes an irreversible capability")
			}
		}
		return metastore.Audit(ctx, tx, p, "change.rollback_requested", "change", id, "success", map[string]any{"retry": retry, "reason": strings.TrimSpace(reason)})
	})
	if err != nil {
		return Detail{}, err
	}
	if err = s.rollback(ctx, id, retry); err != nil {
		return Detail{}, auth.SafeError(err)
	}
	return s.readFor(ctx, id, rbac.ChangeRollback)
}
func rollbackAllowed(status string, retry bool) bool {
	if retry {
		return status == "rollback_failed"
	}
	return status == "succeeded" || status == "partially_failed"
}
func (s *Service) rollback(ctx context.Context, id int64, retry bool) error {
	defer s.notifyLifecycle(ctx, id)
	return lease.With(ctx, s.db, fmt.Sprintf("change:%d", id), s.options.LeaseTTL, func(ctx context.Context) error {
		return s.rollbackLeased(ctx, id, retry)
	})
}
func (s *Service) rollbackLeased(ctx context.Context, id int64, retry bool) error {
	claimed, err := s.claimRollback(ctx, id, retry)
	if err != nil || !claimed {
		return err
	}
	if err = s.executeTargets(ctx, id, true, retry); err != nil {
		return err
	}
	return s.finish(ctx, id, true)
}
func (s *Service) claimRollback(ctx context.Context, id int64, retry bool) (bool, error) {
	claimed := false
	err := s.auth.Transaction(ctx, func(tx *gorm.DB) error {
		var row model.Change
		if err := tx.First(&row, id).Error; err != nil {
			return err
		}
		if !rollbackAllowed(row.Status, retry) {
			return nil
		}
		claimed = true
		return s.transition(ctx, tx, nil, &row, "rolling_back")
	})
	return claimed, err
}
func (s *Service) Run(ctx context.Context) {
	// Track both loops through this parent worker so shutdown waits for each.
	done := make(chan struct{})
	go func() { defer close(done); s.runScheduler(ctx, s.RunCollaborationOnce) }()
	defer func() { <-done }()
	s.runScheduler(ctx, s.RunOnce)
}
func (s *Service) runScheduler(ctx context.Context, run func(context.Context) error) {
	ticker := time.NewTicker(s.options.Interval)
	defer ticker.Stop()
	for {
		if err := run(ctx); err != nil && ctx.Err() == nil {
			logx.Error("Change recovery scan failed (SF_CHANGE_SCHEDULER); retrying next interval")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func (s *Service) RunOnce(ctx context.Context) error {
	err := lease.With(ctx, s.db, "scheduler:ttl", s.options.LeaseTTL, func(ctx context.Context) error {
		return s.scan(ctx, false)
	})
	return errors.Join(err, s.recoverLifecycle(ctx))
}

// RunCollaborationOnce recovers external collaboration writes independently of
// security/TTL recovery. Neither loop waits on the other's scheduler lease.
func (s *Service) RunCollaborationOnce(ctx context.Context) error {
	return lease.With(ctx, s.db, "scheduler:collaboration", s.options.LeaseTTL, func(ctx context.Context) error { return s.scan(ctx, true) })
}
func (s *Service) scan(ctx context.Context, collaboration bool) error {
	var rows []model.Change
	ids := []string{}
	for _, definition := range capability.List() {
		if capability.IsCollaboration(definition.ID) {
			ids = append(ids, definition.ID)
		}
	}
	statuses := []string{"approved", "applying", "verifying", "rolling_back"}
	scope := s.db.WithContext(ctx)
	if collaboration {
		if len(ids) == 0 {
			return nil
		}
		scope = scope.Where("capability IN ? AND status IN ?", ids, statuses)
	} else {
		dueCond := "(status IN ? OR (status IN ? AND expire_at IS NOT NULL AND expire_at <= ?))"
		if len(ids) > 0 {
			scope = scope.Where("capability NOT IN ? AND "+dueCond, ids, statuses, []string{"succeeded", "partially_failed"}, s.now())
		} else {
			scope = scope.Where(dueCond, statuses, []string{"succeeded", "partially_failed"}, s.now())
		}
	}
	if e := scope.Order("id").Find(&rows).Error; e != nil {
		return e
	}
	var failures []error
	for _, row := range rows {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e := s.resume(ctx, row); e != nil {
			failures = append(failures, e)
		}
	}
	return errors.Join(failures...)
}
func (s *Service) resume(ctx context.Context, row model.Change) error {
	if row.Status == "approved" {
		return s.apply(ctx, row.ID)
	}
	if (row.Status == "succeeded" || row.Status == "partially_failed") && row.ExpireAt != nil && !row.ExpireAt.After(s.now()) {
		return s.rollback(ctx, row.ID, false)
	}
	if row.Status == "applying" || row.Status == "verifying" || row.Status == "rolling_back" {
		return s.recoverInterrupted(ctx, row)
	}
	return nil
}
func (s *Service) recoverInterrupted(ctx context.Context, row model.Change) error {
	defer s.notifyLifecycle(ctx, row.ID)
	// Only an expired owner can be recovered. Ambiguous writes are never replayed.
	name := fmt.Sprintf("change:%d", row.ID)
	var count int64
	if e := s.db.WithContext(ctx).Model(&model.Lease{}).Where("name = ? AND expires_at > ?", name, s.now()).Count(&count).Error; e != nil || count > 0 {
		return e
	}
	return lease.With(ctx, s.db, name, s.options.LeaseTTL, func(ctx context.Context) error {
		var current model.Change
		if e := s.db.WithContext(ctx).First(&current, row.ID).Error; e != nil {
			return e
		}
		if current.Status != row.Status {
			return nil
		}
		status := "unknown"
		if current.Status == "rolling_back" {
			status = "rollback_failed"
		}
		if e := s.db.WithContext(ctx).Model(&model.ChangeTarget{}).Where("change_id = ? AND status IN ?", row.ID, []string{"planned", "applying", "verifying", "rolling_back"}).Updates(map[string]any{"status": status, "drift": true, "error": "SF_EXECUTION_INTERRUPTED", "updated_at": s.now()}).Error; e != nil {
			return e
		}
		return s.finish(ctx, row.ID, current.Status == "rolling_back")
	})
}

func (s *Service) executionGuard(tx *gorm.DB, row model.Change) error {
	if capability.IsCollaboration(row.Capability) {
		return nil
	}
	if row.ExpireAt != nil && !row.ExpireAt.After(s.now()) {
		return guard("SF_GUARD_TTL", "Change expired before execution")
	}
	def, _, err := registry.LookupCapability(tx, row.Capability)
	if err != nil {
		return err
	}
	targets, err := targetsFor(def, decode[map[string]any](row.Input), nil)
	if err != nil {
		return err
	}
	config, err := settings(tx)
	if err != nil {
		return err
	}
	reasons, err := targetRisk(targets, config.Guards)
	if err != nil {
		return err
	}
	if row.Risk == "L1" && len(reasons) > 0 {
		return guard("SF_GUARD_RISK_CHANGED", "Target now requires approval; create a new change")
	}
	return protected(tx, targets)
}
