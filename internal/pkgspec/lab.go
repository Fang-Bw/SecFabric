package pkgspec

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"
)

// LabReport is value-free evidence emitted only by tools/labverify, never by
// offline tests or the readonly live command. Reports are reviewable evidence,
// not signatures: a package author is still responsible for their authenticity.
type LabReport struct {
	Producer       string      `json:"producer"`
	ProductVersion string      `json:"productVersion"`
	SpecDigest     string      `json:"specDigest"`
	Success        bool        `json:"success"`
	Cases          []LabResult `json:"cases"`
}
type LabResult struct {
	Capability   string `json:"capability"`
	Executed     bool   `json:"executed"`
	Success      bool   `json:"success"`
	Plan         string `json:"plan"`
	Apply        string `json:"apply"`
	Verify       string `json:"verify"`
	Rollback     string `json:"rollback"`
	Irreversible bool   `json:"irreversible,omitempty"`
	Failure      string `json:"failure,omitempty"`
}

// LabDigest includes every operation and binding, including conditions,
// snapshots, verification and compensation, but excludes generated evidence.
func (p *Package) LabDigest() string {
	h := sha256.New()
	h.Write([]byte("secfabric-lab-v1\x00"))
	for _, name := range sortedFiles(p.Files) {
		if name != "connector.yaml" && name != "capabilities.yaml" && !strings.HasPrefix(name, "operations/") {
			continue
		}
		h.Write([]byte(name))
		h.Write([]byte{0})
		h.Write(p.Files[name])
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

var labVersionPattern = regexp.MustCompile(`^[0-9]+(?:\.[0-9A-Za-z-]+){1,5}$`)

func (p *Package) applyLabEvidence() {
	for _, name := range sortedFiles(p.Files) {
		if !strings.HasPrefix(name, "tests/lab/report-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		var r LabReport
		if json.Unmarshal(p.Files[name], &r) != nil || r.Producer != "tools/labverify" || r.SpecDigest != p.LabDigest() || !labVersionPattern.MatchString(r.ProductVersion) {
			continue
		}
		for _, c := range r.Cases {
			p.applyLabResult(r.ProductVersion, c)
		}
	}
}
func (p *Package) applyLabResult(version string, c LabResult) {
	if !c.Executed || !c.Success || c.Failure != "" || c.Plan != "ok" || c.Apply != "ok" || c.Verify != "ok" {
		return
	}
	def, ok := p.Capability(c.Capability)
	if !ok || def.Kind != "mutation" {
		return
	}
	for i := range p.Bindings {
		b := &p.Bindings[i]
		if b.Capability != c.Capability || b.Verify == nil {
			continue
		}
		reversible := len(b.Rollback) > 0 && !c.Irreversible && c.Rollback == "ok"
		irreversible := len(b.Rollback) == 0 && len(b.Irreversible) > 0 && c.Irreversible && c.Rollback == "not_applicable"
		if !reversible && !irreversible {
			continue
		}
		b.DeviceEvidence.record(version)
		if p.Catalog != nil {
			p.Catalog.Verification = "device"
			p.Catalog.DeviceVersions = addVersion(p.Catalog.DeviceVersions, version)
		}
	}
}
