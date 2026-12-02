package pkgspec

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInterfacesOptionalForLegacyPackages(t *testing.T) {
	files := validFiles()
	delete(files, "interfaces.yaml")
	p, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, []string{"system.info"}, Classify(p).Unclassified)
	require.Len(t, p.VisibleOperations(), 1)
}

func TestInterfacesSchemaAndSemanticBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, rows, want string }{
		{"valid", `[{operation: system.info, class: raw, fieldSource: none, status: confirmed}]`, ""},
		{"missing", `[]`, ""},
		{"duplicate", `[{operation: system.info, class: raw, fieldSource: none, status: confirmed}, {operation: system.info, class: raw, fieldSource: none, status: suggested}]`, "duplicate"},
		{"unknown op", `[{operation: absent, class: raw, fieldSource: none, status: confirmed}]`, "reference"},
		{"unknown class", `[{operation: system.info, class: unsafe, fieldSource: none, status: confirmed}]`, "schema"},
		{"unknown source", `[{operation: system.info, class: raw, fieldSource: invented, status: confirmed}]`, "schema"},
		{"missing status", `[{operation: system.info, class: raw, fieldSource: none}]`, "schema"},
		{"raw target", `[{operation: system.info, class: raw, target: event, fieldSource: none, status: confirmed}]`, "target"},
		{"unbound capability", `[{operation: system.info, class: capability, target: device.health, fieldSource: vendor-docs, status: suggested}]`, "target"},
		{"missing dataset", `[{operation: system.info, class: dataset, target: event/login, fieldSource: vendor-docs, status: confirmed}]`, "target"},
		{"hidden target", `[{operation: system.info, class: hidden, target: device.health, fieldSource: none, status: confirmed}]`, "target"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := validFiles()
			files["interfaces.yaml"] = "interfaces: " + tc.rows
			_, report := Load(writeFiles(t, files))
			if tc.want == "" {
				require.Empty(t, report.Errors, report.String())
				return
			}
			require.Contains(t, report.String(), tc.want)
		})
	}
}

func TestInterfacesHiddenCannotBeReferencedByBindingsOrDatasets(t *testing.T) {
	for _, binding := range []string{
		"steps: [{id: info, operation: system.info}]",
		"steps: [{id: info, operation: visible.info}]\n  snapshot: {id: snapshot, operation: system.info}",
		"steps: [{id: info, operation: visible.info}]\n  verify: {operation: system.info, assert: 'true'}",
		"steps: [{id: info, operation: visible.info}]\n  rollback: [{id: rollback, operation: system.info}]",
	} {
		files := validFiles()
		files["operations/main.yaml"] += strings.ReplaceAll(strings.TrimPrefix(files["operations/main.yaml"], "operations:\n"), "system.info", "visible.info")
		files["interfaces.yaml"] = "interfaces: [{operation: system.info, class: hidden, fieldSource: none, status: confirmed}, {operation: visible.info, class: raw, fieldSource: none, status: confirmed}]"
		files["capabilities.yaml"] = "bindings:\n- capability: device.health\n  " + binding + "\n  output: {healthy: true}\n"
		_, report := Load(writeFiles(t, files))
		require.Contains(t, report.String(), "SF_OPERATION_HIDDEN", binding)
	}
	files := validFiles()
	files["interfaces.yaml"] = "interfaces: [{operation: system.info, class: hidden, fieldSource: none, status: confirmed}]"
	files["datasets.yaml"] = "datasets: [{id: events, kind: event, data_types: [login], operation: system.info, time: {field: event_time}, map: {event_time: 'timestamp(r.time)', data_type: \"'login'\"}}]"
	_, report := Load(writeFiles(t, files))
	require.Contains(t, report.String(), "SF_OPERATION_HIDDEN")
}

func TestCloudConfigHasExplicitMigrationError(t *testing.T) {
	files := validFiles()
	files["datasets.yaml"] = "datasets: [{id: legacy, kind: cloud_config, operation: system.info, time: {field: event_time}, map: {event_time: 'timestamp(r.time)', data_type: \"'route'\"}}]"
	_, report := Load(writeFiles(t, files))
	require.Contains(t, report.String(), "cloud_config has been replaced by config")
}

func TestClassificationSeparatesSuggestedCoverageAndConfirmedReview(t *testing.T) {
	p := &Package{Operations: []Operation{{ID: "unknown", Kind: "readonly"}, {ID: "credential", Kind: "readonly"}, {ID: "status", Kind: "readonly"}, {ID: "write", Kind: "mutation"}}, Interfaces: []InterfaceClassification{{Operation: "credential", Class: "hidden", Status: "confirmed", FieldSource: "none"}, {Operation: "status", Class: "raw", Status: "suggested", FieldSource: "none"}}}
	report := Classify(p)
	require.Equal(t, 3, report.TotalReadonly)
	require.Equal(t, 2, report.Classified)
	require.Equal(t, 1, report.Confirmed)
	require.Equal(t, 1, report.Suggested)
	require.InDelta(t, 200.0/3, report.Coverage, 0.001)
	require.InDelta(t, 100.0/3, report.ConfirmedCoverage, 0.001)
	require.Equal(t, []string{"unknown"}, report.Unclassified)
	require.Equal(t, []string{"credential"}, report.Hidden)
	require.Equal(t, 1, report.Classes["hidden"])
	require.Len(t, p.VisibleOperations(), 3)
	suggestions := SuggestInterfaces(p)
	require.Len(t, suggestions, 3)
	for _, entry := range suggestions {
		require.Equal(t, "suggested", entry.Status)
	}
	require.Equal(t, "confirmed", p.Interfaces[0].Status)
}

func TestSuggestionsUseTitlesTagsAndKeepUnimplementedMappingsRaw(t *testing.T) {
	p := &Package{Operations: []Operation{
		{ID: "unlabeled", Kind: "readonly", Title: Localized{"zh": "配置"}},
		{ID: "telemetry", Kind: "readonly", Tags: []string{"trend"}},
		{ID: "get.captcha", Kind: "readonly"},
	}}
	suggestions := SuggestInterfaces(p)
	require.Equal(t, "hidden", suggestions[0].Class)
	require.Equal(t, "raw", suggestions[1].Class)
	require.Contains(t, suggestions[1].Note, "metric")
	require.Equal(t, "raw", suggestions[2].Class)
	require.Contains(t, suggestions[2].Note, "config")
}

func TestInterfaceTargetMustMatchActualOperationAndKind(t *testing.T) {
	p := &Package{Operations: []Operation{{ID: "read", Kind: "readonly"}}, Datasets: []Dataset{{ID: "logs", Kind: "event", DataTypes: []string{"login"}, Operation: "read"}, {ID: "audit", Kind: "event", DataTypes: []string{"audit"}, Operation: "read"}, {ID: "routes", Kind: "config", Operation: "read"}}}
	v := validator{p: p}
	for _, tc := range []struct {
		class, target, op string
		valid             bool
	}{
		{"dataset", "logs", "read", true}, {"dataset", "event/login", "read", true}, {"dataset", "logs", "other", false},
		{"audit", "audit", "read", true}, {"dataset", "audit", "read", false}, {"config", "routes", "read", true}, {"metric", "routes", "read", false},
	} {
		require.Equal(t, tc.valid, v.interfaceTarget(InterfaceClassification{Class: tc.class, Target: tc.target, Operation: tc.op}), "%+v", tc)
	}
}

func TestInterfacesLayerOverridesArePreservedThroughPack(t *testing.T) {
	files := map[string]string{}
	for name, value := range validFiles() {
		files["upstream/"+name] = value
	}
	files["interfaces.yaml"] = "interfaces: [{operation: system.info, class: hidden, fieldSource: none, status: confirmed}]"
	p, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
	require.True(t, p.IsHidden("system.info"))
	restored, report := FromFiles(p.Files)
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, p.Interfaces, restored.Interfaces)
}

func TestAllCatalogPackagesClassifiedAndSensitiveInventoryConfirmed(t *testing.T) {
	paths, err := filepath.Glob("../../packages/*/*/package.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	hidden := map[string][]string{}
	for _, path := range paths {
		p, report := Load(filepath.Dir(path))
		require.Empty(t, report.Errors, "%s: %s", path, report.String())
		coverage := Classify(p)
		require.Empty(t, coverage.Unclassified, path)
		require.Equal(t, coverage.TotalReadonly, coverage.Classified, path)
		if coverage.TotalReadonly > 0 {
			require.Equal(t, float64(100), coverage.Coverage, path)
		}
		for _, entry := range p.Interfaces {
			if strings.Contains(path, "/demo/") {
				require.Equal(t, "confirmed", entry.Status)
			}
			if entry.Class == "hidden" {
				require.Equal(t, "confirmed", entry.Status)
				hidden[filepath.Base(filepath.Dir(path))] = append(hidden[filepath.Base(filepath.Dir(path))], entry.Operation)
			}
		}
	}
	onesig := []string{"apikey_secret.read", "captcha.read", "notice_send_key.read", "pubkey.read", "recovery_code.read"}
	require.ElementsMatch(t, onesig, hidden["threatbook-onesig-v2-5-3-20250710"])
	require.ElementsMatch(t, onesig, hidden["threatbook-onesig-v2-5-3-20260321"])
	require.ElementsMatch(t, []string{"account_auth.get_api_token", "account_auth.get_current_user_otp_config", "cloudwalker_setting.get_public_key"}, hidden["chaitin-muyun-v3"])
}

func TestInterfacesMappedClassificationRejectsExplicitNoneSource(t *testing.T) {
	for _, class := range []string{"capability", "dataset"} {
		t.Run(class, func(t *testing.T) {
			files := validFiles()
			target := "device.health"
			files["capabilities.yaml"] = "bindings: [{capability: device.health, steps: [{id: info, operation: system.info}], output: {healthy: true}}]"
			if class == "dataset" {
				target = "events"
				files["tests/cases/events.yaml"] = "cases: [{name: events source, dataset: events, mock: [], expect: {success: true, rows: []}}]"
				files["datasets.yaml"] = "datasets: [{id: events, kind: event, data_types: [login], operation: system.info, time: {field: event_time}, map: {event_time: 'timestamp(r.time)', data_type: \"'login'\"}}]"
			}
			files["interfaces.yaml"] = "interfaces: [{operation: system.info, class: " + class + ", target: " + target + ", fieldSource: none, status: confirmed}]"
			_, report := Load(writeFiles(t, files))
			require.Contains(t, report.String(), "mapped interfaces require a field source")
			files["interfaces.yaml"] = strings.ReplaceAll(files["interfaces.yaml"], "fieldSource: none", "fieldSource: first-party")
			_, report = Load(writeFiles(t, files))
			require.Empty(t, report.Errors, report.String())
		})
	}
}

func TestSuggestionsOnlyMapWithDeclaredFieldEvidence(t *testing.T) {
	for _, kind := range []string{"dataset", "capability"} {
		for _, source := range []string{"", "first-party", "vendor-docs"} {
			t.Run(kind+"/"+source, func(t *testing.T) {
				p := &Package{Operations: []Operation{{ID: "read", Kind: "readonly"}}}
				if kind == "dataset" {
					p.Datasets = []Dataset{{ID: "events", Kind: "event", DataTypes: []string{"login"}, Operation: "read", FieldSource: source}}
				} else {
					p.Bindings = []Binding{{Capability: "device.health", Steps: []Step{{Operation: "read"}}, FieldSource: source}}
				}
				entries := SuggestInterfaces(p)
				require.Len(t, entries, 1)
				require.Equal(t, "suggested", entries[0].Status)
				if source == "" {
					require.Equal(t, "raw", entries[0].Class)
					require.Equal(t, "none", entries[0].FieldSource)
					require.Empty(t, entries[0].Target)
					return
				}
				require.Equal(t, kind, entries[0].Class)
				require.Equal(t, source, entries[0].FieldSource)
			})
		}
	}
}
