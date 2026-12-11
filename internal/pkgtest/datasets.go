package pkgtest

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func runDataset(ctx context.Context, e *executor.Executor, device executor.Device, c pkgspec.TestCase) (executor.Result, error) {
	d, ok := device.PackageRef.Dataset(c.Dataset)
	if !ok {
		return executor.Result{}, fmt.Errorf("unknown dataset")
	}
	k, _ := device.PackageRef.DataKindFor(d.Kind, d.DataTypes...)
	if err := filter.Validate(c.Filter, k.FieldMap()); err != nil {
		return executor.Result{}, err
	}
	if missing := d.MissingFilters(c.Filter); missing != nil && len(c.Input) == 0 {
		return executor.Result{}, fmt.Errorf("SF_FILTER_REQUIRED: missing required dataset filters")
	}
	var tr filter.TimeRange
	var err error
	if c.Time.Earliest != "" {
		tr, err = filter.ResolveTime(c.Time, expr.Now(ctx), 0)
		if err != nil {
			return executor.Result{}, err
		}
	}
	plan, err := d.Plan(ctx, c.Filter, tr, false)
	if err != nil {
		return executor.Result{}, err
	}
	input := map[string]any{}
	for k, v := range c.Input {
		input[k] = v
	}
	for k, v := range plan.Input {
		input[k] = v
	}
	if c.Expect.Input != nil && !sameJSON(input, c.Expect.Input) {
		return executor.Result{}, fmt.Errorf("dataset translated input does not match expect.input")
	}
	result, err := e.Invoke(ctx, device, d.Operation, input, executor.WithLimit(5000))
	if err != nil {
		return result, err
	}
	rows := []map[string]any{}
	for _, raw := range result.Items {
		row, err := d.Normalize(ctx, raw)
		if err != nil {
			return result, err
		}
		rows = append(rows, row)
	}
	if c.Expect.Rows != nil && !sameJSON(rows, c.Expect.Rows) {
		return result, fmt.Errorf("normalized dataset rows do not match expect.rows")
	}
	result.Data = rows
	return result, nil
}
func sameJSON(a, b any) bool {
	x, e1 := json.Marshal(a)
	y, e2 := json.Marshal(b)
	return e1 == nil && e2 == nil && string(x) == string(y)
}
