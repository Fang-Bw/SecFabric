package pkgspec

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/stretchr/testify/require"
)

func TestExtensionDefaultColumns(t *testing.T) {
	p, report := FromFiles(datasetFixture(t))
	require.Empty(t, report.Errors)
	ext := datakind.Kind{Key: "x-secfabric.telemetry", Title: datakind.Localized{"zh": "遥测", "en": "Telemetry"}, Fields: []datakind.Field{{Key: "x-secfabric.score", Title: datakind.Localized{"zh": "评分", "en": "Score"}, Type: "NUMBER", Tier: "core"}}, DefaultColumns: []string{"event_time", "x-secfabric.score"}}
	p.DataExtensions = []datakind.Kind{ext}
	report = Report{}
	validateDatasets(p, &report)
	require.Empty(t, report.Errors, "custom kinds include common fields")
	k, ok := p.DataKind(ext.Key)
	require.True(t, ok)
	require.Equal(t, ext.DefaultColumns, k.Columns())
	ext.Key, ext.Title, ext.DefaultColumns = "event", nil, []string{"x-secfabric.score"}
	p.DataExtensions = []datakind.Kind{ext}
	report = Report{}
	validateDatasets(p, &report)
	require.NotEmpty(t, report.Errors, "extensions cannot redefine builtin defaults")
}

func datasetFixture(t *testing.T) map[string][]byte {
	t.Helper()
	p, r := Load("../../packages/demo/demo-firewall")
	require.Empty(t, r.Errors)
	for i := range p.Interfaces {
		if p.Interfaces[i].Class == "capability" || p.Interfaces[i].Class == "device-status" {
			continue
		}
		p.Interfaces[i].Class = "raw"
		p.Interfaces[i].Target = ""
	}
	manifest, err := json.Marshal(map[string]any{"interfaces": p.Interfaces})
	require.NoError(t, err)
	p.Files["interfaces.yaml"] = manifest
	files := map[string][]byte{}
	for k, v := range p.Files {
		files[k] = v
	}
	delete(files, "tests/cases/datasets.yaml")
	files["datasets.yaml"] = []byte(`datasets:
- id: events
  kind: event
  data_types: [process_start]
  operation: blocklist.list
  time: {field: event_time, pushdown: {from: "${q.time.from}"}}
  pushdown: {pname: {ops: [eq], input: {name: "${q.value}"}}}
  limits: {maxRows: 5000}
  map: {event_time: "timestamp(r.ts)", data_type: "'process_start'", pname: "r.name", severity: "enumMap('level', r.level)"}
  enums: {level: {hi: 3, '*': 0}}
`)
	files["tests/cases/dataset.yaml"] = []byte(`cases:
- name: dataset mapping
  dataset: events
  mock: []
  expect: {success: true, rows: []}
`)
	return files
}
func TestDatasetValidationRules(t *testing.T) {
	files := datasetFixture(t)
	p, r := FromFiles(files)
	require.Empty(t, r.Errors)
	require.Len(t, p.Datasets, 1)
	tests := []struct {
		name string
		edit func(*Dataset)
	}{
		{"kind", func(d *Dataset) { d.Kind = "unknown" }}, {"reserved", func(d *Dataset) { d.Kind = "email" }}, {"subtype", func(d *Dataset) { d.DataTypes = []string{"unknown"} }}, {"duplicate subtype", func(d *Dataset) { d.DataTypes = []string{"process_start", "process_start"} }}, {"operation", func(d *Dataset) { d.Operation = "missing" }}, {"mutation", func(d *Dataset) { d.Operation = "blocklist.add" }}, {"map field", func(d *Dataset) { d.Map["unknown"] = "r.name" }}, {"map time", func(d *Dataset) { delete(d.Map, "event_time") }}, {"map subtype", func(d *Dataset) { delete(d.Map, "data_type") }}, {"secret", func(d *Dataset) { d.Map["pname"] = "secret.password" }}, {"invalid CEL", func(d *Dataset) { d.Map["pname"] = "r." }}, {"push field", func(d *Dataset) {
			d.Pushdown["unknown"] = Pushdown{Ops: []string{"eq"}, Input: map[string]any{"x": "${q.value}"}}
		}}, {"push op", func(d *Dataset) {
			d.Pushdown["pname"] = Pushdown{Ops: []string{"gte"}, Input: map[string]any{"x": "${q.value}"}}
		}}, {"push CEL", func(d *Dataset) { d.Time.Pushdown["x"] = "${secret.password}" }}, {"time type", func(d *Dataset) { d.Time.Field = "pname" }}, {"limit", func(d *Dataset) { d.Limits.MaxRows = -1 }}, {"collect interval", func(d *Dataset) { d.Collect = &Collect{Interval: "bad"} }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, r := FromFiles(files)
			require.Empty(t, r.Errors)
			tc.edit(&p.Datasets[0])
			report := Report{}
			validateDatasets(p, &report)
			require.NotEmpty(t, report.Errors)
		})
	}
	p, r = FromFiles(files)
	require.Empty(t, r.Errors)
	p.Datasets = append(p.Datasets, p.Datasets[0])
	r = Report{}
	validateDatasets(p, &r)
	require.NotEmpty(t, r.Errors)
	delete(files, "tests/cases/dataset.yaml")
	_, r = FromFiles(files)
	require.NotEmpty(t, r.Errors)
}
func TestDatasetMappingAndPushdown(t *testing.T) {
	p, r := FromFiles(datasetFixture(t))
	require.Empty(t, r.Errors)
	d := p.Datasets[0]
	row, err := d.Normalize(context.Background(), map[string]any{"ts": "2026-10-06T00:00:00Z", "name": "sh", "level": "hi"})
	require.NoError(t, err)
	b, err := json.Marshal(row)
	require.NoError(t, err)
	require.JSONEq(t, `{"event_time":"2026-10-06T00:00:00Z","data_type":"process_start","pname":"sh","severity":3}`, string(b))
	_, err = d.Normalize(context.Background(), map[string]any{"ts": "invalid"})
	require.Error(t, err)
	require.NotContains(t, err.Error(), "invalid")
	leaf := filter.Node{Field: "pname", Op: "eq", Value: "sh"}
	nested := filter.Node{Logic: "and", Children: []filter.Node{leaf}}
	n := filter.Node{Logic: "and", Children: []filter.Node{leaf, nested, {Field: "pname", Op: "contains", Value: []any{"sh"}}}}
	plan, err := d.Plan(context.Background(), n, filter.TimeRange{}, false)
	require.NoError(t, err)
	require.Len(t, plan.Pushed, 1)
	require.Equal(t, "sh", plan.Input["name"])
	plan, err = d.Plan(context.Background(), filter.Node{Logic: "or", Children: []filter.Node{leaf}}, filter.TimeRange{}, false)
	require.NoError(t, err)
	require.Empty(t, plan.Pushed)
	plan, err = d.Plan(context.Background(), leaf, filter.TimeRange{}, true)
	require.NoError(t, err)
	require.Empty(t, plan.Pushed)
}
func TestDatasetExtensionsAndTypeBoundaries(t *testing.T) {
	files := datasetFixture(t)
	files["datasets.yaml"] = append(files["datasets.yaml"], []byte(`extensions:
- key: event
  fields:
  - key: x-secfabric.score
    title: {zh: 自定义评分, en: Custom score}
    type: NUMBER
    tier: other
`)...)
	p, r := FromFiles(files)
	require.Empty(t, r.Errors)
	k, ok := p.DataKind("event")
	require.True(t, ok)
	require.Contains(t, k.FieldMap(), "x-secfabric.score")
	p.Datasets[0].Map["severity"] = "99"
	r = Report{}
	validateDatasets(p, &r)
	require.Empty(t, r.Errors)
	_, err := p.Datasets[0].Normalize(context.Background(), map[string]any{"ts": "2026-10-06T00:00:00Z", "name": "sh"})
	require.Error(t, err)
	files = datasetFixture(t)
	files["datasets.yaml"] = []byte(`extensions:
- key: x-secfabric.telemetry
  title: {zh: 自定义遥测, en: Custom telemetry}
  fields:
  - key: x-secfabric.score
    title: {zh: 自定义评分, en: Custom score}
    type: NUMBER
    tier: core
datasets:
- id: events
  kind: x-secfabric.telemetry
  operation: blocklist.list
  time: {field: event_time}
  map: {event_time: "timestamp(r.ts)", data_type: "''", x-secfabric.score: "1"}
`)
	p, r = FromFiles(files)
	require.Empty(t, r.Errors)
	k, ok = p.DataKind("x-secfabric.telemetry")
	require.True(t, ok)
	require.Contains(t, k.FieldMap(), "event_time")
	for _, bad := range []string{"x-other.score", "host_ip"} {
		p.DataExtensions[0].Fields[0].Key = bad
		r = Report{}
		validateDatasets(p, &r)
		require.NotEmpty(t, r.Errors)
	}
}
func TestDatasetRejectsNonObjectPushdownResults(t *testing.T) {
	p, r := FromFiles(datasetFixture(t))
	require.Empty(t, r.Errors)
	p.Datasets[0].Pushdown["pname"] = Pushdown{Ops: []string{"eq"}, Input: map[string]any{"$expr": "q.value"}}
	r = Report{}
	validateDatasets(p, &r)
	require.Empty(t, r.Errors)
	_, err := p.Datasets[0].Plan(context.Background(), filter.Node{Field: "pname", Op: "eq", Value: "a"}, filter.TimeRange{}, false)
	require.Error(t, err)
}

func TestDatasetLimitsMaxTimeSpanAndRequireTimePushdown(t *testing.T) {
	files := datasetFixture(t)
	files["datasets.yaml"] = []byte(`datasets:
- id: events
  kind: event
  data_types: [process_start]
  operation: blocklist.list
  time: {field: event_time, pushdown: {from: "${q.time.from}"}}
  pushdown: {pname: {ops: [eq], input: {name: "${q.value}"}}}
  limits: {maxRows: 5000, maxTimeSpan: 24h, requireTimePushdown: true}
  map: {event_time: "timestamp(r.ts)", data_type: "'process_start'", pname: "r.name"}
`)
	p, r := FromFiles(files)
	require.Empty(t, r.Errors)
	require.Equal(t, "24h", p.Datasets[0].Limits.MaxTimeSpan)
	require.True(t, p.Datasets[0].Limits.RequireTimePushdown)
	summaries := p.DatasetSummaries()
	require.Len(t, summaries, 1)
	require.Equal(t, "24h", summaries[0].MaxTimeSpan)
	require.True(t, summaries[0].RequireTimePushdown)

	for _, bad := range []string{"bad", "0s", "-1h"} {
		badFiles := datasetFixture(t)
		badFiles["datasets.yaml"] = []byte("datasets:\n- id: events\n  kind: event\n  data_types: [process_start]\n  operation: blocklist.list\n  time: {field: event_time, pushdown: {from: \"${q.time.from}\"}}\n  limits: {maxRows: 5000, maxTimeSpan: " + bad + "}\n  map: {event_time: \"timestamp(r.ts)\", data_type: \"'process_start'\"}\n")
		_, rep := FromFiles(badFiles)
		require.NotEmpty(t, rep.Errors, "maxTimeSpan %q must fail validation", bad)
	}

	noTimePushdown := datasetFixture(t)
	noTimePushdown["datasets.yaml"] = []byte(`datasets:
- id: events
  kind: event
  data_types: [process_start]
  operation: blocklist.list
  time: {field: event_time}
  limits: {maxRows: 5000, requireTimePushdown: true}
  map: {event_time: "timestamp(r.ts)", data_type: "'process_start'"}
`)
	_, rep := FromFiles(noTimePushdown)
	require.NotEmpty(t, rep.Errors, "requireTimePushdown without time.pushdown must fail validation")
}

func TestNullSafetyWarningsAndTypedNormalizeHints(t *testing.T) {
	p, rep := FromFiles(datasetFixture(t))
	require.Empty(t, rep.Errors, rep.String())
	for i := range p.Operations {
		if p.Operations[i].ID == "blocklist.list" {
			p.Operations[i].Output = Schema{
				"type": "object",
				"properties": map[string]any{
					"ts":            map[string]any{"type": "string"},
					"name":          map[string]any{"type": "string"},
					"optional_host": map[string]any{"type": "string"},
				},
				"required": []any{"ts", "name"},
			}
		}
	}
	p.Datasets[0].Map = map[string]string{
		"event_time": "timestamp(r.ts)",
		"data_type":  "'process_start'",
		"pname":      "r.name",
		"host_name":  "string(r.optional_host)",
		"cmdline":    "string(default(r.optional_host, ''))",
	}
	rep = Report{}
	validateDatasets(p, &rep)
	require.Empty(t, rep.Errors, rep.String())
	var nullWarnings []Issue
	for _, w := range rep.Warnings {
		if w.Code == "null-safety" {
			nullWarnings = append(nullWarnings, w)
		}
	}
	require.Len(t, nullWarnings, 1)
	require.Equal(t, "datasets.events.map.host_name", nullWarnings[0].Path)

	_, err := p.Datasets[0].Normalize(context.Background(), map[string]any{"ts": "not-a-time-raw-value", "name": "sh", "optional_host": "srv"})
	require.Error(t, err)
	require.NotContains(t, err.Error(), "not-a-time-raw-value")
	require.Contains(t, err.Error(), "event_time")
	require.Contains(t, err.Error(), "TIME")

	_, err = p.Datasets[0].Normalize(context.Background(), map[string]any{"ts": "2026-10-06T00:00:00Z", "name": 12345, "optional_host": "srv"})
	require.Error(t, err)
	require.NotContains(t, err.Error(), "12345")
	require.Contains(t, err.Error(), "pname")
	require.Contains(t, err.Error(), "STRING")
}
