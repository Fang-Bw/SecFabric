package runner

import (
	"context"
	"errors"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
)

// MutationState contains only redacted results and can be persisted after every
// operation. Rollback restores this namespace even after a process restart.
type MutationState struct {
	Cap             map[string]any `json:"cap"`
	ApplySteps      map[string]any `json:"applySteps"`
	RollbackResults map[string]any `json:"rollbackResults"`
	Steps           []StepRecord   `json:"steps"`
	RollbackSteps   []StepRecord   `json:"rollbackSteps"`
	Before          any            `json:"before"`
	After           any            `json:"after"`
	Output          any            `json:"output"`
	Status          string         `json:"status"`
	ErrorCode       string         `json:"errorCode,omitempty"`
	Message         string         `json:"message,omitempty"`
	Verified        bool           `json:"verified"`
	Applied         bool           `json:"applied"`
	Drift           bool           `json:"drift"`
}
type StepRecord struct {
	// Missing evidence in older persisted records remains conservative.
	WriteNotApplied bool      `json:"writeNotApplied,omitempty"`
	ID              string    `json:"id"`
	Operation       string    `json:"operation"`
	Phase           string    `json:"phase"`
	StartedAt       time.Time `json:"startedAt"`
	FinishedAt      time.Time `json:"finishedAt"`
	Status          string    `json:"status"`
	ErrorCode       string    `json:"errorCode,omitempty"`
	Result          any       `json:"result,omitempty"`
}
type SaveState func(MutationState) error

func mutation(d executor.Device, id string) (pkgspec.Binding, error) {
	def, ok := d.PackageRef.Capability(id)
	if !ok || def.Kind != "mutation" {
		return pkgspec.Binding{}, failure("SF_CAPABILITY_UNSUPPORTED", "A mutation capability is required")
	}
	b, ok := Binding(d.PackageRef, id)
	if !ok {
		return b, failure("SF_CAPABILITY_UNSUPPORTED", "Package does not bind this capability")
	}
	if b.Snapshot != nil {
		op, found := d.PackageRef.Operation(b.Snapshot.Operation)
		if !found || op.Kind != "readonly" {
			return b, failure("SF_BINDING_INVALID", "Snapshot must be readonly")
		}
	}
	if b.Verify != nil {
		op, found := d.PackageRef.Operation(b.Verify.Operation)
		if !found || op.Kind != "readonly" {
			return b, failure("SF_BINDING_INVALID", "Verify must be readonly")
		}
	}
	return b, nil
}
func (r *Runner) namespace(d executor.Device, s *MutationState) map[string]any {
	steps := map[string]any{}
	for k, v := range s.ApplySteps {
		steps[k] = v
	}
	for k, v := range s.RollbackResults {
		steps[k] = v
	}
	return map[string]any{"cap": s.Cap, "config": d.Config, "steps": steps, "now": r.expressions.Now()}
}
func (r *Runner) predicate(ctx context.Context, stage expr.Stage, source string, values map[string]any) bool {
	p, err := r.expressions.Compile(stage, source)
	if err != nil {
		return false
	}
	value, err := p.Eval(ctx, values)
	return err == nil && value == true
}

// Plan performs only prechecks and the readonly snapshot. Apply rechecks these
// under the device lease so a preview never becomes stale write authority.
func (r *Runner) Plan(ctx context.Context, d executor.Device, id string, input map[string]any) (MutationState, error) {
	s := MutationState{Cap: input, ApplySteps: map[string]any{}, RollbackResults: map[string]any{}, Steps: []StepRecord{}, RollbackSteps: []StepRecord{}, Status: "planned"}
	b, err := mutation(d, id)
	if err != nil {
		return s, err
	}
	def, _ := d.PackageRef.Capability(id)
	normalized, err := Input(def, input)
	if err != nil {
		return s, err
	}
	s.Cap = normalized.(map[string]any)
	for _, pre := range b.Precheck {
		if !r.predicate(ctx, expr.Binding, pre.Expr, r.namespace(d, &s)) {
			s.Status = "precheck_failed"
			s.ErrorCode = "SF_PRECHECK_FAILED"
			s.Message = executor.Redact(pre.Message, d.Secret).(string)
			return s, failure(s.ErrorCode, s.Message)
		}
	}
	if b.Snapshot != nil {
		result, err := r.record(ctx, d, *b.Snapshot, "snapshot", &s, false)
		s.Before = mutationEvidence(d, b.Snapshot.Operation, result)
		if err == nil && result.Truncated {
			err = failure("SF_PRECHECK_FAILED", "Snapshot is incomplete; mutation is blocked")
		}
		if err != nil {
			s.Status = "precheck_failed"
			return s, err
		}
	}
	return s, nil
}

// Paginated Data is the final page's body. Keep the aggregated items and
// completeness metadata in persisted snapshots instead of losing earlier pages.
func mutationEvidence(d executor.Device, operation string, result executor.Result) any {
	op, _ := d.PackageRef.Operation(operation)
	if op.Pagination != nil {
		return Values(result)
	}
	return result.Data
}
func (r *Runner) record(ctx context.Context, d executor.Device, step pkgspec.Step, phase string, s *MutationState, rollback bool) (executor.Result, error) {
	row := StepRecord{ID: step.ID, Operation: step.Operation, Phase: phase, StartedAt: time.Now().UTC(), Status: "succeeded"}
	result, skip, err := r.step(ctx, d, step, r.namespace(d, s), 0)
	row.FinishedAt = time.Now().UTC()
	row.Result = Values(result)
	if skip {
		row.Status = "skipped"
	}
	if err != nil {
		row.Status = "failed"
		row.ErrorCode = errorCode(err)
		row.WriteNotApplied = !result.MayHaveWritten
	}
	if rollback {
		s.RollbackSteps = append(s.RollbackSteps, row)
	} else {
		s.Steps = append(s.Steps, row)
	}
	if !skip && err == nil && (phase == "apply" || rollback) {
		if rollback {
			s.RollbackResults[step.ID] = Values(result)
		} else {
			s.ApplySteps[step.ID] = Values(result)
		}
	}
	return result, err
}
func checkpoint(s MutationState, save SaveState) error {
	if save != nil {
		return save(s)
	}
	return nil
}
func errorCode(err error) string {
	var e *executor.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return "SF_EXECUTION_FAILED"
}
func (r *Runner) Apply(ctx context.Context, d executor.Device, id string, input map[string]any, save SaveState) (MutationState, error) {
	s, err := r.Plan(ctx, d, id, input)
	if err != nil {
		s.ErrorCode = errorCode(err)
		return s, err
	}
	b, _ := Binding(d.PackageRef, id)
	s.Status = "applying"
	if err = checkpoint(s, save); err != nil {
		return s, err
	}
	for _, step := range b.Steps {
		// Persist the pre-write namespace before every possible side effect.
		if err = checkpoint(s, save); err != nil {
			return s, err
		}
		_, err = r.record(ctx, d, step, "apply", &s, false)
		if err != nil {
			return r.applyFailure(ctx, d, id, b, s, err, save)
		}
		if err = checkpoint(s, save); err != nil {
			return s, err
		}
	}
	s.Status = "verifying"
	if err = checkpoint(s, save); err != nil {
		return s, err
	}
	if err = r.verify(ctx, d, b, &s); err != nil {
		return r.applyFailure(ctx, d, id, b, s, err, save)
	}
	def, _ := d.PackageRef.Capability(id)
	output, err := r.value(ctx, b.Output, r.namespace(d, &s))
	if err == nil {
		compiled, e := schema.Compile(def.Output)
		if e != nil || compiled.Validate(output) != nil {
			err = failure("SF_OUTPUT_SCHEMA", "Capability output failed schema validation")
		}
	}
	if err != nil {
		return r.applyFailure(ctx, d, id, b, s, err, save)
	}
	s.Output = output
	s.Status = "succeeded"
	s.Applied = true
	return s, checkpoint(s, save)
}
func (r *Runner) verify(ctx context.Context, d executor.Device, b pkgspec.Binding, s *MutationState) error {
	if b.Verify == nil {
		return nil
	}
	v := b.Verify
	result, err := r.record(ctx, d, pkgspec.Step{ID: "verify", Operation: v.Operation, Input: v.Input}, "verify", s, false)
	s.After = mutationEvidence(d, v.Operation, result)
	if err != nil {
		return err
	}
	values := r.namespace(d, s)
	values["result"] = Values(result)
	if !r.predicate(ctx, expr.Verification, v.Assert, values) {
		last := &s.Steps[len(s.Steps)-1]
		last.Status, last.ErrorCode = "failed", "SF_VERIFY_FAILED"
		return failure("SF_VERIFY_FAILED", "Device verification assertion failed")
	}
	s.Verified = true
	return nil
}
func (r *Runner) applyFailure(ctx context.Context, d executor.Device, id string, b pkgspec.Binding, s MutationState, cause error, save SaveState) (MutationState, error) {
	s.Status = "failed"
	s.ErrorCode = errorCode(cause)
	if !mayHaveWritten(d, s) {
		return s, cause
	}
	if s.ErrorCode == "SF_UPSTREAM_TIMEOUT" || ctx.Err() != nil {
		s.Status = "unknown"
		s.Drift = true
		if ctx.Err() == nil && b.Verify != nil && r.verify(ctx, d, b, &s) == nil {
			s.Status = "succeeded"
			s.Applied = true
			s.Drift = false
			return s, checkpoint(s, save)
		}
		return s, cause
	}
	if b.OnVerifyFail == "alert" || len(b.Rollback) == 0 {
		s.Drift = true
		return s, cause
	}
	rolled, err := r.Rollback(ctx, d, id, s, save)
	if err != nil {
		return rolled, err
	}
	rolled.Status = "failed"
	rolled.ErrorCode = errorCode(cause)
	return rolled, cause
}

func mayHaveWritten(d executor.Device, s MutationState) bool {
	for _, step := range s.Steps {
		op, ok := d.PackageRef.Operation(step.Operation)
		if step.Phase == "apply" && step.Status != "skipped" && !step.WriteNotApplied && ok && op.Kind == "mutation" {
			return true
		}
	}
	return false
}
func (r *Runner) Rollback(ctx context.Context, d executor.Device, id string, s MutationState, save SaveState) (MutationState, error) {
	b, err := mutation(d, id)
	if err != nil {
		return s, err
	}
	if len(b.Rollback) == 0 {
		s.Status = "rollback_failed"
		s.Drift = true
		return s, failure("SF_ROLLBACK_UNAVAILABLE", "Binding has no rollback")
	}
	if s.ApplySteps == nil {
		s.ApplySteps = map[string]any{}
	}
	// A retry restores both namespaces. Re-executed steps replace their own
	// results, while skipIf may consult compensation completed before a restart.
	if s.RollbackResults == nil {
		s.RollbackResults = map[string]any{}
	}
	s.Status = "rolling_back"
	for i := len(b.Rollback) - 1; i >= 0; i-- {
		if err = checkpoint(s, save); err != nil {
			return s, err
		}
		_, err = r.record(ctx, d, b.Rollback[i], "rollback", &s, true)
		if err != nil {
			s.Status = "rollback_failed"
			s.Drift = true
			s.ErrorCode = errorCode(err)
			return s, err
		}
		if err = checkpoint(s, save); err != nil {
			return s, err
		}
	}
	s.Status = "rolled_back"
	s.Drift = false
	s.ErrorCode = ""
	return s, checkpoint(s, save)
}
