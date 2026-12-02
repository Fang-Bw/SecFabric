package executor

import (
	"context"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func (e *Executor) compose(ctx context.Context, d Device, operation pkgspec.Operation, input any, limit int) (Result, error) {
	result := Result{Items: []any{}}
	if err := pkgspec.CheckComposition(d.PackageRef, operation); err != nil {
		return result, failure("SF_INPUT_INVALID", err.Error(), nil)
	}
	values := map[string]any{"cap": input, "config": nonNil(d.Config), "steps": map[string]any{}, "now": e.expr.Now()}
	for _, step := range operation.Compose.Steps {
		next, skip, err := e.composeStep(ctx, d, step, values)
		result.InsecureTLS = result.InsecureTLS || next.InsecureTLS
		result.MayHaveWritten = result.MayHaveWritten || next.MayHaveWritten
		result.Redacted = result.Redacted || next.Redacted
		result.Pages += next.Pages
		if err != nil {
			return result, err
		}
		if !skip {
			values["steps"].(map[string]any)[step.ID] = composedValues(next)
		}
	}
	mapped, err := e.expression(ctx, expr.Binding, operation.Compose.Items, values)
	if err != nil {
		return result, err
	}
	items, ok := mapped.([]any)
	if !ok {
		return result, failure("SF_UPSTREAM_PROTOCOL", "composition items must be a list", nil)
	}
	result.Total = int64(len(items))
	if limit == 0 || limit > pkgspec.MaxCompositionRows {
		limit = pkgspec.MaxCompositionRows
	}
	if len(items) > limit {
		items = items[:limit]
		result.Truncated = true
	}
	result.Items = items
	result.Data = map[string]any{"items": items}
	result.Status = 200
	return result, nil
}

func (e *Executor) composeStep(ctx context.Context, d Device, step pkgspec.Step, values map[string]any) (Result, bool, error) {
	if step.SkipIf != "" {
		skip, err := e.predicate(ctx, expr.Binding, step.SkipIf, values)
		if err != nil || skip {
			return Result{}, skip, err
		}
	}
	mapped, err := e.value(ctx, expr.Binding, step.Input, values, false)
	if err != nil {
		return Result{}, false, err
	}
	input, ok := mapped.(map[string]any)
	if mapped != nil && !ok {
		return Result{}, false, failure("SF_INPUT_INVALID", "composition step input must be an object", nil)
	}
	result, err := e.Invoke(ctx, d, step.Operation, input, WithLimit(pkgspec.MaxCompositionRows+1))
	if err == nil && (result.Truncated || len(result.Items) > pkgspec.MaxCompositionRows) {
		err = failure("SF_UPSTREAM_PROTOCOL", "composition requires complete child collections within the row budget", nil)
	}
	return result, false, err
}

func composedValues(r Result) map[string]any {
	return map[string]any{"data": r.Data, "items": r.Items, "total": r.Total, "status": r.Status, "pages": r.Pages, "truncated": r.Truncated, "redacted": r.Redacted, "insecureTLS": r.InsecureTLS, "latencyMs": r.LatencyMs}
}
