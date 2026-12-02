package pkgspec

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
)

// LiveReport deliberately has no slots for values, addresses, upstream errors,
// credentials, record identities, or exact upstream totals.
type LiveReport struct {
	ProductVersion string       `json:"productVersion"`
	SpecDigest     string       `json:"specDigest"`
	Success        bool         `json:"success"`
	Cases          []LiveResult `json:"cases"`
}
type LiveResult struct {
	Operation           string          `json:"operation"`
	Dataset             string          `json:"dataset,omitempty"`
	Capability          string          `json:"capability,omitempty"`
	Success             bool            `json:"success"`
	Executed            bool            `json:"executed"`
	Failure             string          `json:"failure,omitempty"`
	Fields              map[string]bool `json:"fields"`
	NormalizationErrors int             `json:"normalizationErrors"`
	RecordOrder         string          `json:"recordOrder"`
}
type DeviceEvidence struct {
	Verification   string   `json:"verification,omitempty"`
	DeviceVersions []string `json:"deviceVersions,omitempty"`
}

// LiveDigest binds evidence to executable definitions and live assertions, so
// edited mappings cannot inherit an earlier device verification.
func (p *Package) LiveDigest() string {
	h := sha256.New()
	for _, name := range sortedFiles(p.Files) {
		if name != "connector.yaml" && name != "datasets.yaml" && name != "capabilities.yaml" && !strings.HasPrefix(name, "operations/") && !(strings.HasPrefix(name, "tests/live/") && strings.HasSuffix(name, ".yaml")) {
			continue
		}
		h.Write([]byte(name))
		h.Write([]byte{0})
		h.Write(p.Files[name])
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (p *Package) applyLiveEvidence() {
	for _, name := range sortedFiles(p.Files) {
		if !strings.HasPrefix(name, "tests/live/report-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		var report LiveReport
		if json.Unmarshal(p.Files[name], &report) != nil || report.SpecDigest != p.LiveDigest() || report.ProductVersion == "" {
			continue
		}
		for _, result := range report.Cases {
			p.applyLiveResult(report.ProductVersion, result)
		}
	}
}
func (p *Package) applyLiveResult(version string, r LiveResult) {
	if !r.Executed || !r.Success || r.NormalizationErrors != 0 {
		return
	}
	if r.Capability != "" {
		if !p.applyLiveCapability(version, r) {
			return
		}
	} else {
		o, ok := p.Operation(r.Operation)
		if !ok || o.Kind != "readonly" {
			return
		}
	}
	if p.Catalog != nil {
		p.Catalog.Verification = "device"
		p.Catalog.DeviceVersions = addVersion(p.Catalog.DeviceVersions, version)
	}
	for i := range p.Operations {
		if p.Operations[i].ID == r.Operation {
			p.Operations[i].DeviceEvidence.record(version)
		}
	}
	for i := range p.Datasets {
		if p.Datasets[i].ID == r.Dataset && p.Datasets[i].Operation == r.Operation {
			p.Datasets[i].DeviceEvidence.record(version)
		}
	}
}
func (p *Package) applyLiveCapability(version string, r LiveResult) bool {
	definition, ok := p.Capability(r.Capability)
	if !ok || definition.Kind != "readonly" {
		return false
	}
	for i := range p.Bindings {
		binding := &p.Bindings[i]
		if binding.Capability != r.Capability {
			continue
		}
		if !p.liveBindingMatches(*binding, r.Operation) {
			return false
		}
		binding.DeviceEvidence.record(version)
		return true
	}
	return false
}
func (p *Package) liveBindingMatches(b Binding, operation string) bool {
	if len(b.Steps) == 0 {
		return false
	}
	if operation != "" && (len(b.Steps) != 1 || b.Steps[0].Operation != operation) {
		return false
	}
	for _, step := range b.Steps {
		op, ok := p.Operation(step.Operation)
		if !ok || op.Kind != "readonly" || p.IsHidden(op.ID) {
			return false
		}
	}
	return true
}

func (e *DeviceEvidence) record(version string) {
	e.Verification = "device"
	e.DeviceVersions = addVersion(e.DeviceVersions, version)
}
func addVersion(versions []string, version string) []string {
	for _, v := range versions {
		if v == version {
			return versions
		}
	}
	versions = append(versions, version)
	sort.Strings(versions)
	return versions
}
