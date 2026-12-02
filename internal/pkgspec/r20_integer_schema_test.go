package pkgspec

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR20IntegerExtensionSchemaAndNormalization(t *testing.T) {
	for _, tc := range []struct {
		name, kind, title, subtypes, subtypeExpression string
	}{
		{"builtin kind", "event", "", "[process_start]", "'process_start'"},
		{"custom kind", "x-secfabric.telemetry", "title: {zh: 遥测, en: Telemetry}", "[]", "''"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := datasetFixture(t)
			files["datasets.yaml"] = []byte(fmt.Sprintf(`extensions:
- key: %s
  %s
  fields:
  - key: x-secfabric.count
    title: {zh: 计数, en: Count}
    type: INT
    tier: core
datasets:
- id: events
  kind: %s
  data_types: %s
  operation: blocklist.list
  time: {field: event_time}
  pushdown: {x-secfabric.count: {ops: [gte], input: {minimum: "${q.value}"}}}
  map: {event_time: "timestamp(r.ts)", data_type: "%s", x-secfabric.count: "r.count"}
`, tc.kind, tc.title, tc.kind, tc.subtypes, tc.subtypeExpression))
			p, report := FromFiles(files)
			require.Empty(t, report.Errors)
			kind, ok := p.DataKind(tc.kind)
			require.True(t, ok)
			field := kind.FieldMap()["x-secfabric.count"]
			require.Equal(t, "INT", field.Type)
			require.Contains(t, field.Operators, "gte")
			require.NotContains(t, field.Operators, "contains")
			row, err := p.Datasets[0].Normalize(context.Background(), map[string]any{"ts": "2026-10-18T00:00:00Z", "count": 7})
			require.NoError(t, err)
			encoded, err := json.Marshal(row["x-secfabric.count"])
			require.NoError(t, err)
			require.JSONEq(t, "7", string(encoded))
			for _, invalid := range []any{7.5, "7"} {
				_, err := p.Datasets[0].Normalize(context.Background(), map[string]any{"ts": "2026-10-18T00:00:00Z", "count": invalid})
				require.Error(t, err)
			}
		})
	}
}
