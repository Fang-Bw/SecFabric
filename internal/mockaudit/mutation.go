package mockaudit

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func (s *session) mutation(ctx context.Context, check *Check, c pkgspec.TestCase) error {
	check.Phases = []Phase{{"plan", "not_run"}, {"execute", "not_run"}, {"verify", "not_run"}, {"rollback", "not_run"}}
	r := runner.New(s.exec)
	_, err := r.Plan(ctx, s.device, check.ID, c.Input)
	if err != nil {
		check.Phases[0].Status = "failed"
		return err
	}
	check.Phases[0].Status = "ok"
	state, err := r.Apply(ctx, s.device, check.ID, c.Input, nil)
	b, _ := runner.Binding(s.device.PackageRef, check.ID)
	check.Phases[1].Status = s.writePhase(state.Steps, "apply", len(b.Steps))
	check.Phases[2].Status = VerificationPhase(b, state)
	check.Phases[3].Status = s.writePhase(state.RollbackSteps, "rollback", len(b.Rollback))
	if err != nil {
		return err
	}
	if len(b.Rollback) == 0 {
		check.Status, check.Reason = "blocked", "rollback_unavailable"
		check.Note = executor.Redact(b.Irreversible["zh"], s.device.Secret).(string)
		if check.Note == "" {
			check.Note = "绑定未声明 rollback，不能以模拟恢复代替设备能力。"
		}
		return nil
	}
	rolled, err := r.Rollback(ctx, s.device, check.ID, state, nil)
	check.Phases[3].Status = s.writePhase(rolled.RollbackSteps, "rollback", len(b.Rollback))
	if err != nil {
		return err
	}
	switch {
	case b.Verify == nil:
		check.Status, check.Reason = "blocked", "verify_unavailable"
	case check.Phases[1].Status == "not_exercised":
		check.Status, check.Reason = "gap", "write_not_exercised"
	case check.Phases[3].Status == "not_exercised":
		check.Status, check.Reason = "gap", "rollback_not_exercised"
	}
	return nil
}

// VerificationPhase classifies persisted runner evidence without returning values.
func VerificationPhase(b pkgspec.Binding, state runner.MutationState) string {
	if b.Verify == nil {
		return "unavailable"
	}
	if state.Verified {
		return "ok"
	}
	for _, step := range state.Steps {
		if step.Phase == "verify" {
			return "failed"
		}
	}
	return "not_run"
}
func (s *session) writePhase(steps []runner.StepRecord, phase string, expected int) string {
	return WritePhase(s.device.PackageRef, steps, phase, expected)
}

// WritePhase requires actual mutation evidence, including every declared step.
func WritePhase(p *pkgspec.Package, steps []runner.StepRecord, phase string, expected int) string {
	if expected == 0 {
		return "unavailable"
	}
	count, writes := 0, 0
	for _, step := range steps {
		if step.Phase != phase {
			continue
		}
		count++
		if step.Status == "failed" {
			return "failed"
		}
		op, _ := p.Operation(step.Operation)
		if op.Kind == "mutation" && step.Status == "succeeded" {
			writes++
		}
	}
	if count == 0 {
		return "not_run"
	}
	if count != expected {
		return "failed"
	}
	if writes == 0 {
		return "not_exercised"
	}
	return "ok"
}
