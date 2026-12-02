package pkgspec

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFirstPartySourceAcceptedOnInterfacesAndCatalog(t *testing.T) {
	files := validFiles()
	files["interfaces.yaml"] = "interfaces: [{operation: system.info, class: raw, fieldSource: first-party, status: confirmed}]"
	files["package.yaml"] += "catalog: {category: demo, vendor: {id: secfabric, title: {en: SecFabric, zh: SecFabric}}, product: {id: demo, title: {en: Demo, zh: 演示}}, tier: builtin, sources: [manual], verification: first-party, tags: []}\n"
	_, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
}

func TestMappingFieldSourceContract(t *testing.T) {
	for _, tc := range []struct {
		source string
		valid  bool
	}{{"first-party", true}, {"vendor-docs", true}, {"none", false}, {"invented", false}} {
		t.Run(tc.source, func(t *testing.T) {
			files := validFiles()
			files["capabilities.yaml"] = "bindings: [{capability: device.health, fieldSource: " + tc.source + ", steps: [{id: info, operation: system.info}], output: {status: ok}}]"
			files["datasets.yaml"] = "datasets: [{id: audit, kind: event, data_types: [audit], operation: system.info, fieldSource: " + tc.source + ", time: {field: event_time}, limits: {maxRows: 1}, map: {event_time: 'r.time', data_type: \"'audit'\"}}]"
			files["tests/cases/audit.yaml"] = "cases: [{name: audit source, dataset: audit, mock: [], expect: {success: true, rows: []}}]"
			p, report := Load(writeFiles(t, files))
			if !tc.valid {
				require.NotEmpty(t, report.Errors)
				return
			}
			require.Empty(t, report.Errors, report.String())
			for _, value := range []any{p.Bindings[0], p.Datasets[0], p.DatasetSummaries()[0]} {
				raw, err := json.Marshal(value)
				require.NoError(t, err)
				var fields map[string]any
				require.NoError(t, json.Unmarshal(raw, &fields))
				require.Equal(t, tc.source, fields["fieldSource"], "provenance must survive load and serialization")
			}
		})
	}
}

func TestDemoMappingsDeclareFirstPartySource(t *testing.T) {
	paths, err := filepath.Glob("../../packages/demo/*/package.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	for _, path := range paths {
		t.Run(filepath.Base(filepath.Dir(path)), func(t *testing.T) {
			p, report := Load(filepath.Dir(path))
			require.Empty(t, report.Errors, report.String())
			require.Equal(t, "first-party", p.Catalog.Verification)
			for _, entry := range p.Interfaces {
				require.Equal(t, "first-party", entry.FieldSource, entry.Operation)
			}
			values := []any{}
			for _, b := range p.Bindings {
				values = append(values, b)
			}
			for _, d := range p.Datasets {
				values = append(values, d)
			}
			for _, value := range values {
				raw, err := json.Marshal(value)
				require.NoError(t, err)
				var fields map[string]any
				require.NoError(t, json.Unmarshal(raw, &fields))
				require.Equal(t, "first-party", fields["fieldSource"])
			}
		})
	}
}
