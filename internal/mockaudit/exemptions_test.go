package mockaudit

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

const fixtureExemptions = `schemaVersion: 1
entries:
  - package: demo-firewall
    kind: readonly
    id: blocklist.read
    status: gap
    reason: empty_data
    category: initial_state
    rationale: 默认空名单；独立状态测试先封禁再读取。
    evidence:
      - internal/mock/lifecycle_test.go#TestLifecycle
      - docs/rounds/batches/fixture.md
`

var fixtureEvidence = fstest.MapFS{
	"internal/mock/lifecycle_test.go": {Data: []byte("package mock_test\nimport \"testing\"\nfunc TestLifecycle(t *testing.T) {}\n")},
	"docs/rounds/batches/fixture.md":  {Data: []byte("# 合成状态测试证据\n")},
}

func TestExemptionsPreserveObservationsAndSeparateGaps(t *testing.T) {
	registry, err := ParseExemptions([]byte(fixtureExemptions), fixtureEvidence)
	require.NoError(t, err)
	original := Report{Packages: []PackageResult{{ID: "demo-firewall", Checks: []Check{
		{Kind: "readonly", ID: "blocklist.read", Status: "gap", Reason: "empty_data", Requests: 2, HTTPStatuses: []int{200}, Sample: "real sample"},
		{Kind: "readonly", ID: "health", Status: "ok", Requests: 1},
		{Kind: "dataset", ID: "broken", Status: "gap", Reason: "mapping_error", MappingErrors: 2},
	}}}}
	r, err := original.WithExemptions(registry)
	require.NoError(t, err)
	c := r.Packages[0].Checks[0]
	require.Equal(t, "not_applicable", c.Status)
	require.Equal(t, "gap", c.Exemption.ObservedStatus)
	require.Equal(t, "empty_data", c.Reason)
	require.Equal(t, 2, c.Requests)
	require.Equal(t, []int{200}, c.HTTPStatuses)
	require.Equal(t, "real sample", c.Sample)
	require.Equal(t, "gap", original.Packages[0].Checks[0].Status, "raw report must remain unchanged")
	s := r.Summary()
	require.Equal(t, 3, s.Checks)
	require.Equal(t, 1, s.OK)
	require.Equal(t, 1, s.NotApplicable)
	require.Equal(t, 1, s.Gaps)
	require.Equal(t, 1, s.AffectedPackages)
	require.Equal(t, map[string]int{"mapping_error": 1}, s.Reasons)
	require.Equal(t, map[string]int{"empty_data": 1}, s.ExemptReasons)
	files, err := r.Files()
	require.NoError(t, err)
	require.Contains(t, string(files["mock-coverage.md"]), "预期不适用")
	require.Contains(t, string(files["mock-coverage.md"]), "默认空名单")
	require.Contains(t, string(files["mock-coverage.md"]), "TestLifecycle")
	require.True(t, json.Valid(files["mock-coverage.json"]))
}

func TestExemptionsRejectStaleResultsAtomically(t *testing.T) {
	registry, err := ParseExemptions([]byte(fixtureExemptions), fixtureEvidence)
	require.NoError(t, err)
	for _, change := range []string{"deleted package", "deleted check", "changed kind", "passed", "changed reason", "changed status"} {
		t.Run(change, func(t *testing.T) {
			p := PackageResult{ID: "demo-firewall", Checks: []Check{{Kind: "readonly", ID: "blocklist.read", Status: "gap", Reason: "empty_data"}}}
			switch change {
			case "deleted package":
				p.ID = "renamed"
			case "deleted check":
				p.Checks[0].ID = "renamed"
			case "changed kind":
				p.Checks[0].Kind = "dataset"
			case "passed":
				p.Checks[0].Status = "ok"
			case "changed reason":
				p.Checks[0].Reason = "not_found"
			case "changed status":
				p.Checks[0].Status = "blocked"
			}
			r := Report{Packages: []PackageResult{p}}
			before, err := json.Marshal(r)
			require.NoError(t, err)
			_, err = r.WithExemptions(registry)
			require.ErrorContains(t, err, "demo-firewall/readonly/blocklist.read")
			after, err := json.Marshal(r)
			require.NoError(t, err)
			require.Equal(t, before, after)
		})
	}
}

func TestExemptionRegistryRejectsMalformedAndUnsupportedEntries(t *testing.T) {
	cases := map[string]string{
		"second YAML document":            fixtureExemptions + "---\nschemaVersion: 1\nentries: []\n",
		"empty trailing YAML document":    fixtureExemptions + "---\n",
		"unknown field":                   fixtureExemptions + "    typo: true\n",
		"duplicate YAML key":              strings.Replace(fixtureExemptions, "    kind: readonly", "    kind: readonly\n    kind: dataset", 1),
		"duplicate entry":                 fixtureExemptions + strings.SplitN(fixtureExemptions, "entries:\n", 2)[1],
		"missing package":                 strings.Replace(fixtureExemptions, "package: demo-firewall", "package: ''", 1),
		"missing kind":                    strings.Replace(fixtureExemptions, "kind: readonly", "kind: ''", 1),
		"missing id":                      strings.Replace(fixtureExemptions, "id: blocklist.read", "id: ''", 1),
		"passed status":                   strings.Replace(fixtureExemptions, "status: gap", "status: ok", 1),
		"unknown version":                 strings.Replace(fixtureExemptions, "schemaVersion: 1", "schemaVersion: 99", 1),
		"missing entries":                 "schemaVersion: 1\n",
		"non Chinese reason":              strings.Replace(fixtureExemptions, "默认空名单；独立状态测试先封禁再读取。", "not applicable", 1),
		"unknown category":                strings.Replace(fixtureExemptions, "category: initial_state", "category: skip_all", 1),
		"mapping errors cannot be exempt": strings.Replace(fixtureExemptions, "reason: empty_data", "reason: mapping_error", 1),
		"missing evidence":                strings.Replace(fixtureExemptions, "internal/mock/lifecycle_test.go", "internal/mock/missing_test.go", 1),
		"missing test symbol":             strings.Replace(fixtureExemptions, "#TestLifecycle", "#TestRemoved", 1),
		"path escape":                     strings.Replace(fixtureExemptions, "docs/rounds/batches/fixture.md", "../outside.md", 1),
		"missing evidence list":           strings.SplitN(fixtureExemptions, "    evidence:", 2)[0],
		"wrong kind for probe":            strings.ReplaceAll(strings.ReplaceAll(fixtureExemptions, "initial_state", "no_readonly_probe"), "empty_data", "probe_unavailable"),
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ParseExemptions([]byte(data), fixtureEvidence)
			require.Error(t, err)
		})
	}
	// Removing the last exemption is valid, provided the authored list is explicit.
	_, err := ParseExemptions([]byte("schemaVersion: 1\nentries: []\n"), fixtureEvidence)
	require.NoError(t, err)
}

func TestIrreversibleExemptionRequiresPackageDeclaration(t *testing.T) {
	data := strings.NewReplacer("demo-firewall", "sangfor-atrust-v3", "readonly", "mutation", "blocklist.read", "identity.session.kickout", "status: gap", "status: blocked", "empty_data", "rollback_unavailable", "initial_state", "irreversible").Replace(fixtureExemptions)
	registry, err := ParseExemptions([]byte(data), fixtureEvidence)
	require.NoError(t, err)
	p, validation := pkgspec.Load("../../packages/identity/sangfor-atrust-v3")
	require.Empty(t, validation.Errors)
	for _, declared := range []bool{true, false} {
		t.Run(map[bool]string{true: "declared", false: "missing"}[declared], func(t *testing.T) {
			if !declared {
				for i := range p.Bindings {
					p.Bindings[i].Irreversible = nil
				}
			}
			raw := Report{Packages: []PackageResult{auditDemo(t, p)}}
			r, err := raw.WithExemptions(registry)
			if !declared {
				require.ErrorContains(t, err, "irreversible")
				return
			}
			require.NoError(t, err)
			c := item(t, r.Packages[0], "mutation", "identity.session.kickout")
			require.True(t, c.DeclaredIrreversible)
			require.Equal(t, "not_applicable", c.Status)
			require.Equal(t, []Phase{{"plan", "ok"}, {"execute", "ok"}, {"verify", "ok"}, {"rollback", "unavailable"}}, c.Phases)
		})
	}
}

func TestExemptionFileBytesParticipateInDrift(t *testing.T) {
	raw := Report{Packages: []PackageResult{{ID: "demo-firewall", Checks: []Check{{Kind: "readonly", ID: "blocklist.read", Status: "gap", Reason: "empty_data"}}}}}
	files := []map[string][]byte{}
	for _, data := range []string{fixtureExemptions, "# Evidence reviewed again\n" + fixtureExemptions} {
		registry, err := ParseExemptions([]byte(data), fixtureEvidence)
		require.NoError(t, err)
		r, err := raw.WithExemptions(registry)
		require.NoError(t, err)
		require.Len(t, r.ExemptionsDigest, 64)
		output, err := r.Files()
		require.NoError(t, err)
		files = append(files, output)
	}
	require.False(t, bytes.Equal(files[0]["mock-coverage.json"], files[1]["mock-coverage.json"]))
	require.False(t, bytes.Equal(files[0]["mock-coverage.md"], files[1]["mock-coverage.md"]))
}

func TestRegisteredAuditRejectsMissingRegistryBeforeWork(t *testing.T) {
	_, err := RunRegistered(context.Background(), t.TempDir())
	require.ErrorContains(t, err, "mock-coverage-exemptions.yaml")
}
