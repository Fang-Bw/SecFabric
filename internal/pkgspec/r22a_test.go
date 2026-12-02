package pkgspec

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR22aITSMCategory(t *testing.T) {
	files := validFiles()
	files["package.yaml"] += "catalog: {category: itsm, vendor: {id: test, title: {en: Test, zh: 测试}}, product: {id: tickets, title: {en: Tickets, zh: 工单}}, tier: optional, sources: [vendor-docs], verification: vendor-docs, tags: [itsm]}\n"
	_, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
}

func TestR22aCustomEffectIsForbidden(t *testing.T) {
	files := validFiles()
	files["capabilities.yaml"] = strings.Replace(customDefinitions, "kind: readonly", "kind: readonly\n    effect: collaboration", 1)
	_, report := Load(writeFiles(t, files))
	require.NotEmpty(t, report.Errors)
	require.Contains(t, report.String(), "effect")
}

func TestR22aCollaborationBindingRisk(t *testing.T) {
	files := validFiles()
	files["capabilities.yaml"] = `bindings:
  - capability: ticket.comment
    irreversible: {zh: 评论不可撤销, en: Comments cannot be undone}
    steps: [{id: comment, operation: system.info}]
    verify: {operation: system.info, assert: 'true'}
    output: {comment_id: fake-comment}
`
	p, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors, report.String())
	require.Equal(t, "L1", p.Bindings[0].Risk)
	require.NotContains(t, report.String(), "risk-elevated")
}

func TestR22aIncidentRequiresCollectionTime(t *testing.T) {
	p, report := FromFiles(datasetFixture(t))
	require.Empty(t, report.Errors)
	d := Dataset{ID: "tickets", Kind: "incident", DataTypes: []string{"incident"}, Operation: "blocklist.list", Time: DatasetTime{Field: "event_time"}, Map: map[string]string{"event_time": "timestamp(r.updated)", "data_type": "'incident'", "updated_time": "timestamp(r.updated)"}}
	require.ErrorContains(t, d.compile(p), "now")
	d.Map["event_time"] = "now"
	require.NoError(t, d.compile(p))
	d.Time.Pushdown = map[string]any{"from": "${q.time.from}"}
	require.Error(t, d.compile(p), "collection windows must not exclude existing tickets")
}
