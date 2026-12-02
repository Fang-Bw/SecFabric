package pkgspec

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSupportSummaryExplainsGovernance(t *testing.T) {
	p := &Package{Catalog: &CatalogMetadata{Verification: "octobus-impl", VerificationNote: Localized{"en": "Request evidence only", "zh": "仅请求事实"}}, Bindings: []Binding{{Capability: "endpoint.scan", Risk: "L2", Irreversible: Localized{"en": "No cancel method", "zh": "无取消方法"}}}}
	summary := p.SupportSummary()
	require.Equal(t, "octobus-impl", summary.Verification)
	require.Equal(t, "Request evidence only", summary.VerificationNote["en"])
	require.Len(t, summary.Capabilities, 1)
	require.Equal(t, "L2", summary.Capabilities[0].Risk)
	require.False(t, summary.Capabilities[0].Reversible)
	require.NotEmpty(t, summary.Capabilities[0].Title["zh"])
	require.False(t, summary.DeviceStatus)
}
