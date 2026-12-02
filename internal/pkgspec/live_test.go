package pkgspec

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLiveEvidenceRequiresPassingCurrentExecutableSpec(t *testing.T) {
	p := &Package{Catalog: &CatalogMetadata{Verification: "vendor-docs"}, Operations: []Operation{{ID: "hosts.list", Kind: "readonly"}, {ID: "hosts.write", Kind: "mutation"}}, Datasets: []Dataset{{ID: "hosts", Operation: "hosts.list"}}, Files: map[string][]byte{"operations/read.yaml": []byte("fixture"), "tests/live/read.yaml": []byte("fixture")}}
	r := LiveReport{ProductVersion: "3.4.1.58", SpecDigest: p.LiveDigest(), Success: true, Cases: []LiveResult{{Operation: "hosts.list", Dataset: "hosts", Success: true, Executed: true}, {Operation: "hosts.write", Success: true, Executed: true}}}
	b, err := json.Marshal(r)
	require.NoError(t, err)
	p.Files["tests/live/report-3.4.1.58.json"] = b
	p.applyLiveEvidence()
	require.Equal(t, "device", p.Catalog.Verification)
	require.Equal(t, []string{"3.4.1.58"}, p.Datasets[0].DeviceVersions)
	public, _ := json.Marshal(p.SupportSummary())
	require.Contains(t, string(public), `"deviceVersions":["3.4.1.58"]`)
	require.Empty(t, p.Operations[1].DeviceVersions)
	p.Catalog.Verification = "vendor-docs"
	p.Files["operations/read.yaml"] = []byte("changed mapping")
	p.applyLiveEvidence()
	require.Equal(t, "vendor-docs", p.Catalog.Verification)
}

func TestLiveReadEvidenceCannotPromoteAnUnrelatedMutationBinding(t *testing.T) {
	p := &Package{Catalog: &CatalogMetadata{Verification: "vendor-docs"}, Operations: []Operation{{ID: "hosts.list", Kind: "readonly"}}, Bindings: []Binding{{Capability: "host.isolate"}}}
	p.applyLiveResult("3.4.1.58", LiveResult{Operation: "hosts.list", Capability: "host.isolate", Success: true, Executed: true})
	require.Empty(t, p.Bindings[0].DeviceVersions)
}

func TestLiveEvidencePromotesMultiStepReadonlyCapability(t *testing.T) {
	p := &Package{Catalog: &CatalogMetadata{Verification: "vendor-docs"}, Operations: []Operation{{ID: "hosts.list", Kind: "readonly"}, {ID: "isolation.list", Kind: "readonly"}}, Bindings: []Binding{{Capability: "host.isolation.read", Steps: []Step{{Operation: "hosts.list"}, {Operation: "isolation.list"}}}}}
	p.applyLiveResult("1.2.3", LiveResult{Capability: "host.isolation.read", Success: true, Executed: true})
	require.Equal(t, []string{"1.2.3"}, p.Bindings[0].DeviceVersions)
	require.Equal(t, "device", p.Catalog.Verification)
	require.Empty(t, p.Operations[0].DeviceVersions, "a capability report does not prove each conditional operation ran")
}
