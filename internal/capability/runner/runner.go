// Package runner composes readonly SFP bindings. Mutation governance belongs to
// the change pipeline; this entry point refuses every mutation, including steps.
package runner

import (
	"context"
	"time"

	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
)

type Runner struct {
	executor    *executor.Executor
	expressions *expr.Engine
}

func New(exec *executor.Executor) *Runner { return &Runner{exec, expr.New(expr.Options{})} }
func failure(code, message string) error {
	return &executor.Error{Code: code, Message: message, Details: map[string]any{}}
}
func Readonly(id string, definitions ...capability.Definition) (capability.Definition, error) {
	d, ok := capability.Resolve(id, definitions)
	if !ok {
		return d, failure("SF_CAPABILITY_NOT_FOUND", "Capability is not available")
	}
	if d.Kind != "readonly" {
		return d, failure("SF_MUTATION_REQUIRES_CHANGE", "Mutation requires the governed change workflow")
	}
	return d, nil
}
func Input(d capability.Definition, input map[string]any) (any, error) {
	if input == nil {
		input = map[string]any{}
	}
	normalized, err := schema.Defaults(d.Input, input)
	if err != nil {
		return nil, failure("SF_INPUT_INVALID", "Capability input is invalid")
	}
	compiled, err := schema.Compile(d.Input)
	if err != nil {
		return nil, failure("SF_INPUT_INVALID", "Capability input schema is invalid")
	}
	if err = compiled.Validate(normalized); err != nil {
		return nil, failure("SF_INPUT_INVALID", "Capability input failed schema validation")
	}
	return normalized, nil
}
func (r *Runner) Execute(ctx context.Context, d executor.Device, id string, input map[string]any, limit int) (result executor.Result, err error) {
	started := time.Now()
	defer func() { result.LatencyMs = time.Since(started).Milliseconds() }()
	local, _ := d.PackageRef.Capability(id)
	definition, err := Readonly(id, local)
	if err != nil {
		return result, err
	}
	normalized, err := Input(definition, input)
	if err != nil {
		return result, err
	}
	binding, ok := Binding(d.PackageRef, id)
	if !ok {
		return result, failure("SF_CAPABILITY_UNSUPPORTED", "Package does not bind this capability")
	}
	if err = checkSteps(d.PackageRef, binding); err != nil {
		return result, err
	}
	values := map[string]any{"cap": normalized, "config": d.Config, "steps": map[string]any{}, "now": r.expressions.Now()}
	for _, step := range binding.Steps {
		next, skip, stepErr := r.step(ctx, d, step, values, limit)
		result.Truncated = result.Truncated || next.Truncated
		result.Redacted = result.Redacted || next.Redacted
		result.InsecureTLS = result.InsecureTLS || next.InsecureTLS
		if stepErr != nil {
			return result, stepErr
		}
		if !skip {
			values["steps"].(map[string]any)[step.ID] = Values(next)
		}
	}
	output, err := r.value(ctx, binding.Output, values)
	if err != nil {
		return result, err
	}
	compiled, err := schema.Compile(definition.Output)
	if err != nil {
		return result, failure("SF_OUTPUT_SCHEMA", "Capability output schema is invalid")
	}
	if err = compiled.Validate(output); err != nil {
		return result, failure("SF_OUTPUT_SCHEMA", "Device result does not match the capability output schema")
	}
	result.Data = output
	result.Status = 200
	if object, ok := output.(map[string]any); ok {
		result.Items, _ = object["items"].([]any)
	}
	result.Total = int64(len(result.Items))
	if limit > 0 && len(result.Items) > limit {
		result.Items = result.Items[:limit]
		result.Data.(map[string]any)["items"] = result.Items
		result.Truncated = true
	}
	return result, nil
}
func Binding(p *pkgspec.Package, id string) (pkgspec.Binding, bool) {
	if p == nil {
		return pkgspec.Binding{}, false
	}
	for _, binding := range p.Bindings {
		if binding.Capability == id {
			return binding, true
		}
	}
	return pkgspec.Binding{}, false
}
func checkSteps(p *pkgspec.Package, b pkgspec.Binding) error {
	for _, step := range b.Steps {
		op, ok := p.Operation(step.Operation)
		if !ok {
			return failure("SF_OPERATION_NOT_FOUND", "Binding operation is unavailable")
		}
		if op.Kind != "readonly" {
			return failure("SF_MUTATION_REQUIRES_CHANGE", "Mutation requires the governed change workflow")
		}
	}
	return nil
}
func (r *Runner) step(ctx context.Context, d executor.Device, step pkgspec.Step, values map[string]any, limit int) (executor.Result, bool, error) {
	if step.SkipIf != "" {
		p, err := r.expressions.Compile(expr.Binding, step.SkipIf)
		if err != nil {
			return executor.Result{}, false, failure("SF_EXPR_EVAL", "Invalid step predicate")
		}
		value, err := p.Eval(ctx, values)
		if err != nil {
			return executor.Result{}, false, failure("SF_EXPR_EVAL", "Step predicate evaluation failed")
		}
		skip, ok := value.(bool)
		if !ok {
			return executor.Result{}, false, failure("SF_EXPR_EVAL", "Step predicate must be boolean")
		}
		if skip {
			return executor.Result{}, true, nil
		}
	}
	input := map[string]any{}
	if step.Input != nil {
		value, err := r.value(ctx, step.Input, values)
		if err != nil {
			return executor.Result{}, false, err
		}
		mapped, ok := value.(map[string]any)
		if !ok {
			return executor.Result{}, false, failure("SF_EXPR_EVAL", "Step input expression must produce an object")
		}
		input = mapped
	}
	result, err := r.executor.Invoke(ctx, d, step.Operation, input, executor.WithLimit(limit))
	return result, false, err
}
func (r *Runner) value(ctx context.Context, source any, values map[string]any) (any, error) {
	p, err := r.expressions.Value(expr.Binding, source, false)
	if err != nil {
		return nil, failure("SF_EXPR_EVAL", "Binding expression is invalid")
	}
	value, err := p.Eval(ctx, values)
	if err != nil {
		return nil, failure("SF_EXPR_EVAL", "Binding expression evaluation failed")
	}
	return value, nil
}

// Values is the operation result namespace shared by steps, probes and cases.
func Values(r executor.Result) map[string]any {
	return map[string]any{"data": r.Data, "items": r.Items, "total": r.Total, "status": r.Status, "latencyMs": r.LatencyMs, "pages": r.Pages, "truncated": r.Truncated, "redacted": r.Redacted, "insecureTLS": r.InsecureTLS}
}
