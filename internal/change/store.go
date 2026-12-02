package change

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/notification"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"gorm.io/gorm"
)

func decode[T any](raw string) T { var out T; _ = json.Unmarshal([]byte(raw), &out); return out }
func (s *Service) scoped(tx *gorm.DB, p *rbac.Principal, id int64) (model.Change, error) {
	var row model.Change
	if id <= 0 {
		return row, auth.NotFound()
	}
	if err := tx.First(&row, id).Error; err != nil {
		return row, metastore.Lookup(err)
	}
	if p.Scope.All {
		return row, nil
	}
	seen := map[int64]bool{}
	deviceIDs := []int64{}
	for _, target := range decode[[]PlanTarget](row.Plan) {
		if target.DeviceID > 0 && !seen[target.DeviceID] {
			seen[target.DeviceID] = true
			deviceIDs = append(deviceIDs, target.DeviceID)
		}
	}
	var persisted []model.ChangeTarget
	if err := tx.Select("device_id").Where("change_id = ?", row.ID).Find(&persisted).Error; err != nil {
		return row, err
	}
	for _, target := range persisted {
		if target.DeviceID > 0 && !seen[target.DeviceID] {
			seen[target.DeviceID] = true
			deviceIDs = append(deviceIDs, target.DeviceID)
		}
	}
	if len(deviceIDs) == 0 {
		return model.Change{}, auth.NotFound()
	}
	var devices []model.Device
	if err := tx.Select("id", "labels").Where("id IN ?", deviceIDs).Find(&devices).Error; err != nil {
		return row, err
	}
	if len(devices) != len(deviceIDs) {
		return model.Change{}, auth.NotFound()
	}
	for _, d := range devices {
		if !p.Scope.Matches(decode[map[string]string](d.Labels)) {
			return model.Change{}, auth.NotFound()
		}
	}
	return row, nil
}
func state(row model.ChangeTarget) runner.MutationState {
	return runner.MutationState{Cap: decode[map[string]any](row.CapInput), ApplySteps: decode[map[string]any](row.ApplySteps), RollbackResults: decode[map[string]any](row.RollbackResults), Steps: decode[[]runner.StepRecord](row.Steps), RollbackSteps: decode[[]runner.StepRecord](row.RollbackSteps), Before: decode[any](row.Before), After: decode[any](row.After), Output: decode[any](row.Output), Verified: row.Verified, Status: row.Status, ErrorCode: row.Error, Applied: row.Applied, Drift: row.Drift}
}
func detail(tx *gorm.DB, row model.Change, p *rbac.Principal) (Detail, error) {
	out := Detail{ID: row.ID, Capability: row.Capability, Input: decode[map[string]any](row.Input), Reason: row.Reason, Risk: row.Risk, Status: row.Status, RequesterName: row.RequesterName, RequesterUserID: row.RequesterUserID, ApprovalsRequired: row.ApprovalsRequired, ApprovedBy: row.ApprovedBy, ExpireAt: row.ExpireAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, Drift: row.Drift, Error: row.Error, Plan: decode[[]PlanTarget](row.Plan), Timeline: decode[[]Timeline](row.Timeline), Targets: []Target{}, Approvals: []Approval{}, Guards: guardsFor(row.Capability)}
	if row.ExpireAt != nil {
		out.TTL = row.ExpireAt.Sub(row.CreatedAt).String()
	}
	def, _, err := registry.LookupCapability(tx, row.Capability)
	if err != nil {
		return out, err
	}
	out.CapabilityTitle = def.Title
	if capability.IsCollaboration(row.Capability) {
		out.Effect = "collaboration"
	} else {
		out.TargetValues, _ = targetsFor(def, out.Input, nil)
	}
	var targets []model.ChangeTarget
	if err := tx.Where("change_id = ?", row.ID).Order("id").Find(&targets).Error; err != nil {
		return out, err
	}
	for _, r := range targets {
		out.Targets = append(out.Targets, Target{r.ID, r.DeviceID, r.DeviceName, state(r), r.Attempts})
	}
	var approvals []model.Approval
	if err := tx.Where("change_id = ?", row.ID).Order("id").Find(&approvals).Error; err != nil {
		return out, err
	}
	names, err := approvalNames(tx, approvals)
	if err != nil {
		return out, err
	}
	for _, r := range approvals {
		out.Approvals = append(out.Approvals, Approval{r.ApproverID, names[r.ApproverID], r.Decision, r.Comment, r.CreatedAt})
	}
	out.Rollbacks, err = rollbackRecords(tx, row.ID)
	if err != nil {
		return out, err
	}

	c, err := settings(tx)
	if err != nil {
		return out, err
	}
	out.CanApprove = row.Status == "pending_approval" && eligible(p, row, c)
	for _, vote := range approvals {
		if vote.ApproverID == p.UserID {
			out.CanApprove = false
		}
	}
	return out, nil
}

func approvalNames(tx *gorm.DB, approvals []model.Approval) (map[int64]string, error) {
	names := make(map[int64]string, len(approvals))
	ids := make([]int64, 0, len(approvals))
	for _, approval := range approvals {
		ids = append(ids, approval.ApproverID)
	}
	if len(ids) == 0 {
		return names, nil
	}
	var users []model.User
	if err := tx.Select("id", "username", "display_name").Where("id IN ?", ids).Find(&users).Error; err != nil {
		return nil, err
	}
	for _, user := range users {
		name := strings.TrimSpace(user.DisplayName)
		if name == "" {
			name = user.Username
		}
		names[user.ID] = name
	}
	return names, nil
}

// Read only the rollback fields from the change's existing audit trail. The
// caller has already passed change scope checks; unrelated audit data is never
// exposed through this view.
func rollbackRecords(tx *gorm.DB, id int64) ([]RollbackRecord, error) {
	var events []model.AuditLog
	err := tx.Where("resource_kind = ? AND resource_id = ? AND action IN ?", "change", strconv.FormatInt(id, 10), []string{"change.rollback_requested", "change.rolling_back"}).Order("id").Find(&events).Error
	if err != nil {
		return nil, err
	}
	out := make([]RollbackRecord, 0, len(events))
	manualRequested := false
	for _, event := range events {
		if event.Action == "change.rolling_back" {
			// A persisted transition without a manual request is evidence of
			// automatic recovery. Its exact trigger was not recorded historically;
			// do not invent a TTL reason, requester, or timestamp.
			if !manualRequested {
				out = append(out, RollbackRecord{ActorKind: event.ActorKind, ActorName: event.ActorName, At: event.TS, Reason: "automatic_recovery"})
			}
			manualRequested = false
			continue
		}
		manualRequested = true
		var info struct {
			Reason string `json:"reason"`
			Retry  bool   `json:"retry"`
		}
		if err := json.Unmarshal([]byte(event.Detail), &info); err != nil {
			return nil, err
		}
		out = append(out, RollbackRecord{ActorKind: event.ActorKind, ActorName: event.ActorName, At: event.TS, Reason: info.Reason, Retry: info.Retry})
	}
	return out, nil
}
func (s *Service) readFor(ctx context.Context, id int64, permission string) (Detail, error) {
	var out Detail
	err := s.auth.WithActor(ctx, permission, false, func(tx *gorm.DB, p *rbac.Principal) error {
		row, e := s.scoped(tx, p, id)
		if e != nil {
			return e
		}
		out, e = detail(tx, row, p)
		return e
	})
	return out, err
}
func (s *Service) Get(ctx context.Context, id int64) (Detail, error) {
	return s.readFor(ctx, id, rbac.ChangeRead)
}
func (s *Service) List(ctx context.Context, f Filter) (metastore.Page[Detail], error) {
	out := []Detail{}
	err := s.auth.WithActor(ctx, rbac.ChangeRead, false, func(tx *gorm.DB, p *rbac.Principal) error {
		q := tx.Order("id DESC")
		if f.Status != "" {
			q = q.Where("status = ?", f.Status)
		}
		if f.Risk != "" {
			q = q.Where("risk = ?", f.Risk)
		}
		if f.Capability != "" {
			q = q.Where("capability = ?", f.Capability)
		}
		if f.Requester != "" {
			q = q.Where("requester_name = ?", f.Requester)
		}
		if f.Drift != nil {
			q = q.Where("drift = ?", *f.Drift)
		}
		var rows []model.Change
		if e := q.Find(&rows).Error; e != nil {
			return e
		}
		var err error
		out, err = s.visibleDetails(tx, p, rows, false)
		return err
	})
	if err != nil {
		return metastore.Page[Detail]{}, err
	}
	return metastore.Paginate(out, f.Page, f.PageSize)
}
func (s *Service) visibleDetails(tx *gorm.DB, p *rbac.Principal, rows []model.Change, approvalsOnly bool) ([]Detail, error) {
	out := []Detail{}
	for _, row := range rows {
		_, err := s.scoped(tx, p, row.ID)
		if isNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		d, err := detail(tx, row, p)
		if err != nil {
			return nil, err
		}
		if approvalsOnly && !d.CanApprove {
			continue
		}
		out = append(out, d)
	}
	return out, nil
}
func isNotFound(err error) bool { e, ok := err.(*auth.Error); return ok && e.Status == 404 }
func (s *Service) transition(ctx context.Context, tx *gorm.DB, p *rbac.Principal, row *model.Change, status string) error {
	row.Status = status
	row.UpdatedAt = s.now()
	timeline := decode[[]Timeline](row.Timeline)
	row.Timeline = metastore.JSON(append(timeline, Timeline{status, s.now()}))
	if row.Risk == "L2" && !strings.HasPrefix(row.Capability, "ticket.") {
		row.DispatchPending = true
	}
	if terminal(status) {
		at := s.now()
		row.FinishedAt = &at
	}
	if err := tx.Save(row).Error; err != nil {
		return err
	}
	if err := metastore.Audit(ctx, tx, p, "change."+status, "change", row.ID, "success", map[string]any{"status": status, "risk": row.Risk, "drift": row.Drift}); err != nil {
		return err
	}
	return notification.Enqueue(tx, "change."+status, map[string]any{"id": row.ID, "capability": row.Capability, "status": status, "risk": row.Risk, "drift": row.Drift}, s.now())
}
func terminal(status string) bool {
	switch status {
	case "succeeded", "partially_failed", "failed", "rejected", "canceled", "rolled_back", "rollback_failed":
		return true
	}
	return false
}
func (s *Service) saveTarget(ctx context.Context, id int64, state runner.MutationState) error {
	q := s.db.WithContext(ctx).Model(&model.ChangeTarget{}).Where("id = ?", id).Updates(map[string]any{"status": state.Status, "steps": metastore.JSON(state.Steps), "before": metastore.JSON(state.Before), "after": metastore.JSON(state.After), "output": metastore.JSON(state.Output), "verified": state.Verified, "cap_input": metastore.JSON(state.Cap), "apply_steps": metastore.JSON(state.ApplySteps), "rollback_results": metastore.JSON(state.RollbackResults), "rollback_steps": metastore.JSON(state.RollbackSteps), "error": state.ErrorCode, "applied": state.Applied, "drift": state.Drift, "updated_at": s.now()})
	return q.Error
}
func (s *Service) finish(ctx context.Context, id int64, rollback bool) error {
	return s.auth.Transaction(ctx, func(tx *gorm.DB) error {
		var row model.Change
		if e := tx.First(&row, id).Error; e != nil {
			return e
		}
		var targets []model.ChangeTarget
		if e := tx.Where("change_id = ?", id).Find(&targets).Error; e != nil {
			return e
		}
		status, drift := summarize(targets, rollback)
		row.Drift = drift
		return s.transition(ctx, tx, nil, &row, status)
	})
}

func summarize(targets []model.ChangeTarget, rollback bool) (string, bool) {
	good, bad := 0, 0
	rollbackFailed := false
	drift := false
	for _, t := range targets {
		drift = drift || t.Drift
		rollbackFailed = rollbackFailed || t.Status == "rollback_failed"
		if rollback && !t.Applied && t.Status != "rollback_failed" {
			continue
		}
		if (!rollback && t.Status == "succeeded") || (rollback && t.Status == "rolled_back") {
			good++
		} else {
			bad++
		}
	}
	status := "succeeded"
	if good == 0 {
		status = "failed"
	} else if bad > 0 {
		status = "partially_failed"
	}
	if rollback {
		status = "rolled_back"
		if bad > 0 {
			status = "rollback_failed"
			drift = true
		}
	}
	if rollbackFailed {
		status = "rollback_failed"
		drift = true
	}
	return status, drift
}
