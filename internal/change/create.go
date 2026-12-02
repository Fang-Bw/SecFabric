package change

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"gorm.io/gorm"
)

type prepared struct {
	excludedScope int
	request       Request
	rows          []model.Device
	settings      Settings
	principal     *rbac.Principal
	key           string
	duplicate     int64
}

func (s *Service) prepare(tx *gorm.DB, p *rbac.Principal, r Request) (prepared, error) {
	out := prepared{principal: p}
	if r.DispatchGenerated && (!p.Permissions.Has(rbac.DispatchExecute) || (r.Capability != "ticket.create" && r.Capability != "ticket.comment")) {
		return out, auth.Forbidden()
	}
	var err error
	out.settings, err = settings(tx)
	if err != nil {
		return out, err
	}
	out.request, err = s.normalize(tx, p, r, out.settings)
	if err != nil {
		return out, err
	}
	out.rows, err = query.Select(tx, p.Scope, r.Selector)
	if err != nil {
		return out, err
	}
	if len(out.rows) == 0 {
		return out, auth.Invalid("No enabled devices match the selector")
	}
	if err = normalizeRollbackTTL(tx, &out, r); err != nil {
		return out, err
	}
	if r.DryRun && !p.Scope.All {
		all, e := query.Select(tx, rbac.Scope{All: true}, r.Selector)
		if e != nil {
			return out, e
		}
		out.excludedScope = len(all) - len(out.rows)
	}
	out.key = idempotency(out.request, out.rows)
	if !r.DryRun {
		var existing model.Change
		err = tx.Where("requester_kind = ? AND requester_id = ? AND idempotency_key = ? AND dispatch_generated = ? AND created_at >= ? AND status IN ?", p.Kind, actorID(p), out.key, r.DispatchGenerated, s.now().Add(-24*time.Hour), []string{"created", "prechecked", "planned", "pending_approval", "approved", "applying", "verifying", "succeeded"}).Order("id DESC").First(&existing).Error
		if err == nil {
			out.duplicate = existing.ID
			_, err = s.scoped(tx, p, existing.ID)
			return out, err
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return out, err
		}
	}
	return out, s.rate(tx, p, r.Capability, r.DispatchGenerated, out.settings)
}

// An irreversible binding cannot promise expiry. Check the selected versions,
// not the dictionary default: other vendors may implement the same capability
// with a working inverse. An explicit TTL must never be silently ignored.
func normalizeRollbackTTL(tx *gorm.DB, p *prepared, original Request) error {
	if capability.IsCollaboration(original.Capability) {
		return nil
	}
	packages, err := query.Packages(tx)
	if err != nil {
		return err
	}
	checked := map[string]bool{}
	for _, row := range p.rows {
		key := row.PackageName + "@" + row.PackageVersion
		if checked[key] {
			continue
		}
		checked[key] = true
		pkg, e := registry.Decode(packages[key])
		if e != nil {
			return e
		}
		b, ok := runner.Binding(pkg, original.Capability)
		if !ok || len(b.Irreversible) == 0 {
			continue
		}
		if original.TTL != "" || original.Input["ttl"] != nil {
			return guard("SF_GUARD_TTL", "Selected capability is irreversible; automatic rollback TTL is unavailable")
		}
		p.request.TTL = ""
		delete(p.request.Input, "ttl")
	}
	return nil
}
func (s *Service) Create(ctx context.Context, r Request) (Detail, error) {
	var prep prepared
	err := s.auth.WithActor(ctx, rbac.ChangeCreate, false, func(tx *gorm.DB, p *rbac.Principal) error { var e error; prep, e = s.prepare(tx, p, r); return e })
	if err != nil {
		return Detail{}, s.denied(ctx, err)
	}
	if prep.duplicate != 0 {
		s.notifyLifecycle(ctx, prep.duplicate)
		out, e := s.readFor(ctx, prep.duplicate, rbac.ChangeCreate)
		out.Idempotent = true
		return out, e
	}
	plan, risk, err := s.plan(ctx, prep)
	if err != nil {
		return Detail{}, s.denied(ctx, err)
	}
	if r.DryRun {
		preview := Detail{Rollbacks: []RollbackRecord{}, DryRun: true, Status: "planned", Capability: r.Capability, Input: prep.request.Input, Reason: prep.request.Reason, Risk: risk, Plan: plan, Targets: []Target{}, Approvals: []Approval{}, Timeline: []Timeline{}, Guards: guardsFor(r.Capability)}
		if capability.IsCollaboration(r.Capability) {
			preview.Effect = "collaboration"
		}
		preview.TTL, preview.TargetValues, preview.ExcludedScope = prep.request.TTL, prep.request.targets, prep.excludedScope
		preview.ApprovalsRequired = int64(prep.settings.ApprovalsRequired)
		preview.CreatedAt = s.now()
		if preview.TTL != "" {
			ttl, _ := time.ParseDuration(preview.TTL)
			at := preview.CreatedAt.Add(ttl)
			preview.ExpireAt = &at
		}
		return preview, nil
	}
	var row model.Change
	duplicate := false
	err = s.auth.WithActor(ctx, rbac.ChangeCreate, false, func(tx *gorm.DB, p *rbac.Principal) error {
		current, e := s.prepare(tx, p, r)
		if e != nil {
			return e
		}
		if current.duplicate != 0 {
			row.ID = current.duplicate
			duplicate = true
			return nil
		}
		if metastore.JSON(current.rows) != metastore.JSON(prep.rows) || current.settings != prep.settings {
			return auth.Conflict("Device selection or guardrail settings changed; preview again")
		}
		row = model.Change{DispatchGenerated: r.DispatchGenerated, Capability: r.Capability, Input: metastore.JSON(prep.request.Input), Selector: metastore.JSON(r.Selector), Reason: prep.request.Reason, Risk: risk, Status: "created", RequesterKind: p.Kind, RequesterID: actorID(p), RequesterUserID: p.UserID, RequesterName: p.Username, IdempotencyKey: prep.key, ApprovalsRequired: int64(prep.settings.ApprovalsRequired), Plan: metastore.JSON(plan), Timeline: "[]", CreatedAt: s.now(), UpdatedAt: s.now()}
		if prep.request.TTL != "" {
			ttl, _ := time.ParseDuration(prep.request.TTL)
			at := row.CreatedAt.Add(ttl)
			row.ExpireAt = &at
		}
		if e = tx.Create(&row).Error; e != nil {
			return e
		}
		if e = s.persistPlan(ctx, tx, p, &row, plan); e != nil {
			return e
		}
		if risk == "L1" {
			row.ApprovedBy = "system"
			return s.transition(ctx, tx, p, &row, "approved")
		}
		return s.transition(ctx, tx, p, &row, "pending_approval")
	})
	if err != nil {
		return Detail{}, s.denied(ctx, err)
	}
	if !duplicate && row.Status == "approved" {
		if err = s.apply(ctx, row.ID); err != nil {
			return Detail{}, auth.SafeError(err)
		}
	}
	if duplicate || row.Status != "approved" {
		s.notifyLifecycle(ctx, row.ID)
	}
	out, err := s.readFor(ctx, row.ID, rbac.ChangeCreate)
	out.Idempotent = duplicate
	return out, err
}
func (s *Service) persistPlan(ctx context.Context, tx *gorm.DB, p *rbac.Principal, row *model.Change, plan []PlanTarget) error {
	for _, target := range plan {
		if target.Excluded != "" {
			continue
		}
		saved := model.ChangeTarget{ChangeID: row.ID, DeviceID: target.DeviceID, DeviceName: target.DeviceName, PackageName: target.PackageName, PackageVersion: target.PackageVersion, DeviceRevision: target.DeviceRevision, CapInput: row.Input, Before: metastore.JSON(target.Before), Status: target.Status, Error: target.ErrorCode, UpdatedAt: s.now()}
		if e := tx.Create(&saved).Error; e != nil {
			return e
		}
	}
	for _, status := range []string{"created", "prechecked", "planned"} {
		if e := s.transition(ctx, tx, p, row, status); e != nil {
			return e
		}
	}
	return nil
}
func (s *Service) plan(ctx context.Context, p prepared) ([]PlanTarget, string, error) {
	result := []PlanTarget{}
	risk := "L1"
	count := 0
	for _, row := range p.rows {
		target := PlanTarget{DeviceID: row.ID, DeviceName: row.Name, PackageName: row.PackageName, PackageVersion: row.PackageVersion, DeviceRevision: row.UpdatedAt, Risk: "L2", Status: "planned", Steps: []map[string]any{}}
		if row.HealthStatus == "down" {
			target.Excluded = "health_down"
			result = append(result, target)
			continue
		}
		d, err := s.devices.Execution(ctx, row)
		if err != nil {
			target.Status = "precheck_failed"
			target.ErrorCode = device.Error(err).Code
			result = append(result, target)
			risk = "L2"
			count++
			continue
		}
		b, ok := runner.Binding(d.PackageRef, p.request.Capability)
		if !ok {
			target.Excluded = "unsupported"
			result = append(result, target)
			continue
		}
		// Device control addresses themselves are protected regardless of list entries.
		if !capability.IsCollaboration(p.request.Capability) && controlAddressMatches(d.Config, p.request.targets) {
			return nil, risk, guard("SF_GUARD_TARGET", "Device control addresses cannot be response targets")
		}
		target.Irreversible = b.Irreversible
		target.Risk = b.Risk
		target.RiskReasons = append([]string{}, p.request.riskReasons...)
		if len(target.RiskReasons) > 0 {
			target.Risk = "L2"
		}
		def, _ := d.PackageRef.Capability(p.request.Capability)
		if def.Risk == "L2" {
			target.RiskReasons = append(target.RiskReasons, "capability_l2")
		}
		if b.Verify == nil && !capability.IsCollaboration(def.ID) {
			target.RiskReasons = append(target.RiskReasons, "missing_verify")
		}
		if len(b.Rollback) == 0 && !capability.IsCollaboration(def.ID) {
			target.RiskReasons = append(target.RiskReasons, "missing_rollback")
			if len(b.Irreversible) > 0 {
				target.RiskReasons = append(target.RiskReasons, "irreversible")
			}
		}
		if def.Risk == "L2" || !capability.IsCollaboration(def.ID) && (b.Verify == nil || len(b.Rollback) == 0) {
			target.Risk = "L2"
		}
		if target.Risk != "L1" {
			risk = "L2"
		}
		for _, step := range b.Steps {
			target.Steps = append(target.Steps, map[string]any{"id": step.ID, "operation": step.Operation, "skipIf": step.SkipIf})
		}
		target.RollbackSteps = []map[string]any{}
		for i := len(b.Rollback) - 1; i >= 0; i-- {
			step := b.Rollback[i]
			target.RollbackSteps = append(target.RollbackSteps, map[string]any{"id": step.ID, "operation": step.Operation, "skipIf": step.SkipIf})
		}
		planCtx, cancel := context.WithTimeout(ctx, s.options.DeviceTimeout)
		state, e := s.runner.Plan(planCtx, d, p.request.Capability, p.request.Input)
		cancel()
		target.Before = state.Before
		if e != nil {
			target.Status = "precheck_failed"
			target.ErrorCode = device.Error(e).Code
			target.Message = state.Message
		}
		result = append(result, target)
		count++
	}
	if count == 0 {
		return nil, risk, auth.Invalid("No eligible device supports this capability")
	}
	if max(count, p.request.BatchSize) > p.settings.BatchThreshold {
		risk = "L2"
		for i := range result {
			if result[i].Excluded == "" {
				result[i].Risk = "L2"
				result[i].RiskReasons = append(result[i].RiskReasons, "batch_size")
			}
		}
	}
	return result, risk, nil
}
func validAddress(value string) bool { _, e := prefix(value); return e == nil }
func (s *Service) denied(ctx context.Context, err error) error {
	var safe *auth.Error
	if !errors.As(err, &safe) || !strings.HasPrefix(safe.Code, "SF_GUARD_") {
		return err
	}
	auditErr := s.auth.WithActor(ctx, rbac.ChangeCreate, false, func(tx *gorm.DB, p *rbac.Principal) error {
		return metastore.Audit(ctx, tx, p, "change.guard_rejected", "change", 0, "denied", map[string]any{"code": safe.Code})
	})
	if auditErr != nil {
		return auditErr
	}
	return err
}

func controlAddressMatches(config map[string]any, targets []capability.Target) bool {
	raw, _ := config["base_url"].(string)
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return false
	}
	kind := "domain"
	if validAddress(u.Hostname()) {
		kind = "ip"
	}
	return protectedMatch(model.ProtectedTarget{Kind: kind, Value: strings.ToLower(u.Hostname())}, targets)
}
