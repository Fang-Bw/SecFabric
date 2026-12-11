package mockaudit

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

// Samples contribute input/configuration only. Their canned responses and
// expected success never serve as evidence of registered mock coverage.
func sample(p *pkgspec.Package, check Check) pkgspec.TestCase {
	for _, c := range p.Cases {
		if c.Expect.Success && matches(c, check) {
			return c
		}
	}
	if check.Kind == "readonly" {
		if c, ok := operationSample(p, check.ID); ok {
			return c
		}
	}
	if check.Kind == "readonly" || check.Kind == "mutation" {
		if c, ok := builtinSample(p, check.ID); ok {
			return c
		}
	}
	return pkgspec.TestCase{Name: "schema defaults", Input: map[string]any{}}
}

func matches(c pkgspec.TestCase, check Check) bool {
	switch check.Kind {
	case "dataset":
		return c.Dataset == check.ID
	case "readonly", "mutation":
		return c.Capability == check.ID
	case "probe":
		return c.Operation == check.ID && c.Dataset == "" && c.Capability == ""
	}
	return false
}

func (s *session) run(ctx context.Context, check *Check, c pkgspec.TestCase) error {
	switch check.Kind {
	case "mock":
		return nil
	case "probe":
		return s.probe(ctx, check)
	case "dataset":
		return s.dataset(ctx, check, c)
	case "mutation":
		return s.mutation(ctx, check, c)
	default:
		result, err := runner.New(s.exec).Execute(ctx, s.device, check.ID, c.Input, 5000)
		if err != nil {
			return err
		}
		check.Truncated = result.Truncated
		check.Rows = outputRows(result.Data)
		check.RawRows = check.Rows
		if check.Rows == 0 {
			check.Status, check.Reason = "gap", "empty_data"
		}
		return nil
	}
}

func (s *session) probe(ctx context.Context, check *Check) error {
	p := s.device.PackageRef.Probe
	op, ok := s.device.PackageRef.Operation(p.Operation)
	if !ok || op.Kind != "readonly" || s.device.PackageRef.IsHidden(p.Operation) {
		check.Status, check.Reason = "blocked", "probe_unavailable"
		return nil
	}
	result, err := s.exec.Invoke(ctx, s.device, p.Operation, p.Input, executor.WithLimit(5000))
	if err != nil {
		return err
	}
	values := map[string]any{"input": p.Input, "config": s.device.Config, "result": runner.Values(result)}
	e := expr.New(expr.Options{})
	if err := assertion(ctx, e, p.Assert, values); err != nil {
		return err
	}
	if p.VersionExpr == "" {
		return nil
	}
	program, err := e.Compile(expr.Assertion, p.VersionExpr)
	if err != nil {
		return err
	}
	_, err = program.Eval(ctx, values)
	return err
}

func assertion(ctx context.Context, e *expr.Engine, source string, values map[string]any) error {
	if source == "" {
		return nil
	}
	program, err := e.Compile(expr.Assertion, source)
	if err != nil {
		return err
	}
	value, err := program.Eval(ctx, values)
	if err != nil || value != true {
		return fmt.Errorf("probe assertion failed")
	}
	return nil
}

func (s *session) dataset(ctx context.Context, check *Check, c pkgspec.TestCase) error {
	return s.datasetAt(ctx, check, c, time.Now())
}

func (s *session) datasetAt(ctx context.Context, check *Check, c pkgspec.TestCase, observed time.Time) error {
	d, _ := s.device.PackageRef.Dataset(check.ID)
	tr, err := queryWindow(s.device.PackageRef, c, observed)
	if err != nil {
		return err
	}
	plan, err := d.Plan(fixedContext(ctx), filter.Node{}, tr, false)
	if err != nil {
		return err
	}
	input := map[string]any{}
	maps.Copy(input, plan.Input)
	// Lookup datasets (IOC/resource queries) need a target. Preserve only the
	// required golden inputs, while optional inventory filters stay off.
	filtered, err := d.Plan(fixedContext(ctx), c.Filter, tr, false)
	if err != nil {
		return err
	}
	if d.RequiredFilters != nil {
		maps.Copy(input, filtered.Input)
	}
	op, _ := s.device.PackageRef.Operation(d.Operation)
	required, _ := op.Input["required"].([]any)
	for _, key := range required {
		name, _ := key.(string)
		if input[name] != nil {
			continue
		}
		if c.Input[name] != nil {
			input[name] = c.Input[name]
		} else if filtered.Input[name] != nil {
			input[name] = filtered.Input[name]
		}
	}
	limit := 5000
	if d.Limits.MaxRows > 0 && d.Limits.MaxRows < limit {
		limit = d.Limits.MaxRows
	}
	result, err := s.exec.Invoke(ctx, s.device, d.Operation, input, executor.WithLimit(limit))
	check.RawRows, check.Truncated = len(result.Items), result.Truncated
	if err != nil {
		return err
	}
	for _, raw := range result.Items {
		if _, err := d.Normalize(fixedContext(ctx), raw); err != nil {
			check.MappingErrors++
		} else {
			check.Rows++
		}
	}
	if check.MappingErrors > 0 {
		check.Status, check.Reason = "gap", "mapping_error"
	} else if check.Rows == 0 {
		check.Status, check.Reason = "gap", "empty_data"
	}
	return nil
}

func outputRows(data any) int {
	if data == nil {
		return 0
	}
	if items, ok := data.([]any); ok {
		return len(items)
	}
	if object, ok := data.(map[string]any); ok {
		if items, exists := object["items"]; exists {
			return outputRows(items)
		}
		if len(object) == 0 {
			return 0
		}
	}
	return 1
}

func classify(check *Check, err error) {
	check.Status, check.Reason = "gap", "capability_failed"
	if check.Kind == "dataset" {
		check.Reason = "query_failed"
	} else if check.Kind == "probe" {
		check.Reason = "probe_failed"
	}
	var typed *executor.Error
	if errors.As(err, &typed) {
		// Persist only error codes. Error bodies, expression operands and partial
		// results may contain secrets or nondeterministic session identifiers.
		check.ErrorCode = typed.Code
	}
	if slices.Contains(check.HTTPStatuses, 404) {
		check.Reason = "not_found"
	}
	if slices.Contains(check.HTTPStatuses, 405) || slices.Contains(check.HTTPStatuses, 501) {
		check.Reason = "interface_missing"
	}
	if check.Requests == 0 && check.ErrorCode == "SF_INPUT_INVALID" {
		check.Reason = "input_missing"
	}
}

func queryWindow(p *pkgspec.Package, c pkgspec.TestCase, observed time.Time) (filter.TimeRange, error) {
	hour := auditTime
	if p.Catalog.Mock == "ndr/qianxin-skyeye-v4-0-14-0-sp2" || p.Catalog.Mock == "ndr/sangfor-xdr-v2-2" {
		// These entries seed recent wall-clock rows and filter by request time.
		// Golden fixture timestamps cannot select them after their window expires.
		hour = observed.UTC().Truncate(time.Hour)
	} else if !strings.HasPrefix(p.Catalog.Mock, "demo/") && c.Time.Earliest != "" {
		return filter.ResolveTime(c.Time, auditTime, 0)
	}
	return filter.TimeRange{From: hour.Add(-time.Hour), To: hour.Add(time.Hour)}, nil
}
