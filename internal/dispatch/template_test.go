package dispatch

import (
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/stretchr/testify/require"
	"testing"
)

func testRule() Rule {
	return Rule{Name: "Incident routing", Enabled: true, Type: "event", Kind: "alert", Target: query.Selector{DeviceIDs: []int64{1}}, TicketType: "incident", Template: Template{Title: "${alert_name}: ${host_ip}", Description: "Owner ${asset.owner}", Priority: "p3", PriorityField: "severity", PriorityMap: map[string]string{"4": "p1"}, AssignmentGroup: "${asset.owner_group}"}, DedupKeyTemplate: "${host_ip}", WindowSeconds: 3600, WindowLimit: 2, SuppressionSeconds: 7200}
}
func TestTemplateWhitelistAndPriorityMapping(t *testing.T) {
	r := testRule()
	require.NoError(t, ValidateRule(r))
	row, err := normalizeEvent(Request{Kind: "alert", Event: map[string]any{"host_ip": "192.0.2.8", "alert_name": "Suspicious activity", "severity": 4, "raw": map[string]any{"secret": "fake-secret"}, "secret.password": "fake-secret", "asset.owner": "spoofed"}})
	require.NoError(t, err)
	require.NotContains(t, row, "raw")
	require.NotContains(t, row, "secret.password")
	require.NotContains(t, row, "asset.owner")
	row["asset.owner"] = "Operations"
	row["asset.owner_group"] = "Response"
	ticket, key, err := renderTicket(r, row)
	require.NoError(t, err)
	require.Equal(t, "Suspicious activity: 192.0.2.8", ticket["title"])
	require.Equal(t, "Owner Operations", ticket["description"])
	require.Equal(t, "p1", ticket["priority"])
	require.Equal(t, "Response", ticket["assignment_group"])
	require.Equal(t, "192.0.2.8", key)
	for _, bad := range []string{"${raw}", "${raw.password}", "${secret.password}", "${asset.raw}", "${asset.unknown}", "${host_ip + 1}", "${host_ip"} {
		t.Run(bad, func(t *testing.T) {
			candidate := r
			candidate.Template.Title = bad
			require.Error(t, ValidateRule(candidate))
		})
	}
}
func TestFilterSpecMatchesEnrichedFields(t *testing.T) {
	r := testRule()
	r.Filter = filter.Node{Logic: "and", Children: []filter.Node{{Field: "severity", Op: "gte", Value: 3}, {Field: "asset.owner_group", Op: "eq", Value: "Response"}}}
	require.NoError(t, ValidateRule(r))
	matcher, err := filter.Compile(r.Filter, ruleFields(r.Kind))
	require.NoError(t, err)
	require.True(t, matcher.Match(map[string]any{"severity": 4, "asset.owner_group": "Response"}))
	require.False(t, matcher.Match(map[string]any{"severity": 4}))
	r.Filter = filter.Node{Field: "raw", Op: "exists"}
	require.Error(t, ValidateRule(r))
}
func TestNormalizationRejectsMalformedValuesAndBounds(t *testing.T) {
	for _, req := range []Request{{Kind: "unknown", Event: map[string]any{}}, {Kind: "alert", Event: map[string]any{"host_ip": "not-ip"}}, {Kind: "alert", Event: map[string]any{"severity": "high"}}} {
		_, err := normalizeEvent(req)
		require.Error(t, err)
	}
	r := testRule()
	r.Template.Priority = "critical"
	require.Error(t, ValidateRule(r))
	r = testRule()
	r.WindowLimit = 0
	require.Error(t, ValidateRule(r))
	r = testRule()
	r.Target = query.Selector{}
	require.Error(t, ValidateRule(r))
}

func TestEventNormalizationCanonicalizesTypedFields(t *testing.T) {
	row, err := normalizeEvent(Request{Kind: "alert", Event: map[string]any{"host_ip": "2001:0db8:0:0:0:0:0:1", "event_time": "2026-10-19T10:00:00+08:00"}})
	require.NoError(t, err)
	require.Equal(t, "2001:db8::1", row["host_ip"])
	require.Equal(t, "2026-10-19T02:00:00Z", row["event_time"])
}
