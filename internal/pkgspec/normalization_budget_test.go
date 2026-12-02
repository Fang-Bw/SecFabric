package pkgspec

import (
	"context"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/stretchr/testify/require"
)

func delayedDataset(t *testing.T, options expr.Options, mapping map[string]string) Dataset {
	t.Helper()
	e := expr.New(options)
	kind, ok := datakind.Lookup("event")
	require.True(t, ok)
	d := Dataset{DataTypes: []string{"process_start"}, compiled: &datasetProgram{mapping: map[string]*expr.Program{}, fields: kind.FieldMap()}}
	for key, source := range mapping {
		p, err := e.Compile(expr.DataMap, source)
		require.NoError(t, err)
		d.compiled.mapping[key] = p
	}
	return d
}

func TestNormalizeSchedulingDelayDoesNotDropLowCostRecord(t *testing.T) {
	// The injected activation clock simulates descheduling inside expression
	// evaluation, independently of machine load and iteration order.
	d := delayedDataset(t, expr.Options{Now: func() time.Time {
		time.Sleep(60 * time.Millisecond)
		return time.Unix(1800000000, 0)
	}}, map[string]string{"event_time": "now", "data_type": "'process_start'", "pname": "r.name"})
	start := time.Now()
	row, err := d.Normalize(context.Background(), map[string]any{"name": "safe-process"})
	require.NoError(t, err)
	require.Greater(t, time.Since(start), 100*time.Millisecond)
	require.Equal(t, "safe-process", row["pname"])
	require.Equal(t, "process_start", row["data_type"])
}

func TestNormalizeCostAndContextLimitsRemainDistinct(t *testing.T) {
	d := delayedDataset(t, expr.Options{CostLimit: 10}, map[string]string{"event_time": "now", "data_type": "'process_start'", "pname": "r.names.map(n, n + n).join(',')"})
	_, err := d.Normalize(context.Background(), map[string]any{"names": []string{"a", "b", "c", "d", "e", "f"}})
	require.ErrorContains(t, err, "mapping failed")
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, err = d.Normalize(ctx, nil)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
