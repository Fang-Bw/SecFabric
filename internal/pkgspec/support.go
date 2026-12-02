package pkgspec

import "sort"

type CapabilitySupport struct {
	DeviceEvidence
	ID           string    `json:"id"`
	Title        Localized `json:"title"`
	Kind         string    `json:"kind"`
	Risk         string    `json:"risk"`
	Reversible   bool      `json:"reversible"`
	Verified     bool      `json:"verified"`
	Irreversible Localized `json:"irreversible,omitempty"`
}
type Support struct {
	DeviceVersions    []string            `json:"deviceVersions,omitempty"`
	Capabilities      []CapabilitySupport `json:"capabilities"`
	Datasets          []DatasetSummary    `json:"datasets"`
	Verification      string              `json:"verification"`
	VerificationNote  Localized           `json:"verificationNote,omitempty"`
	Limitations       Localized           `json:"limitations,omitempty"`
	DeviceStatus      bool                `json:"deviceStatus"`
	UnboundOperations []string            `json:"unboundOperations"`
}

// SupportSummary describes the installed package version without credentials or
// execution templates, and is safe to return under device:read permission.
func (p *Package) SupportSummary() Support {
	s := Support{Capabilities: []CapabilitySupport{}, Datasets: p.DatasetSummaries(), Verification: "none", UnboundOperations: []string{}}
	if p.Catalog != nil {
		s.Verification = p.Catalog.Verification
		s.DeviceVersions = p.Catalog.DeviceVersions
		s.VerificationNote = p.Catalog.VerificationNote
		s.Limitations = p.Catalog.Limitations
	}
	used := map[string]bool{}
	for _, b := range p.Bindings {
		d, ok := p.Capability(b.Capability)
		if !ok {
			continue
		}
		s.Capabilities = append(s.Capabilities, CapabilitySupport{DeviceEvidence: b.DeviceEvidence, ID: b.Capability, Title: d.Title, Kind: d.Kind, Risk: b.Risk, Reversible: len(b.Rollback) > 0, Verified: b.Verify != nil, Irreversible: b.Irreversible})
		s.DeviceStatus = s.DeviceStatus || b.Capability == "device.status.read"
		for _, step := range b.Steps {
			used[step.Operation] = true
		}
		for _, step := range b.Rollback {
			used[step.Operation] = true
		}
	}
	for _, o := range p.VisibleOperations() {
		if o.Kind == "mutation" && !used[o.ID] {
			s.UnboundOperations = append(s.UnboundOperations, o.ID)
		}
	}
	sort.Slice(s.Capabilities, func(i, j int) bool { return s.Capabilities[i].ID < s.Capabilities[j].ID })
	sort.Strings(s.UnboundOperations)
	return s
}
