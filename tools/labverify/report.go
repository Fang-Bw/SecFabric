package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type capabilityResult struct {
	Capability string `json:"capability"`
	Plan       string `json:"plan"`
	Apply      string `json:"apply"`
	Verify     string `json:"verify"`
	Rollback   string `json:"rollback"`
	Reason     string `json:"reason,omitempty"`
}
type packageResult struct {
	Package        string             `json:"package"`
	PackageVersion string             `json:"packageVersion"`
	ProductVersion string             `json:"productVersion"`
	Setup          string             `json:"setup"`
	Readonly       string             `json:"readonly"`
	Cleanup        string             `json:"cleanup"`
	Reason         string             `json:"reason,omitempty"`
	Capabilities   []capabilityResult `json:"capabilities"`
}
type labReport struct {
	Packages []packageResult `json:"packages"`
	Partial  []partialResult `json:"partial,omitempty"`
}

func writeEvidence(p *pkgspec.Package, row packageResult) pkgspec.LabReport {
	report := pkgspec.LabReport{Producer: "tools/labverify", ProductVersion: row.ProductVersion, SpecDigest: p.LabDigest(), Success: true, Cases: []pkgspec.LabResult{}}
	for _, r := range row.Capabilities {
		c := pkgspec.LabResult{Capability: r.Capability, Executed: r.Apply != "not_run", Plan: r.Plan, Apply: r.Apply, Verify: r.Verify, Rollback: r.Rollback}
		for _, b := range p.Bindings {
			if b.Capability == r.Capability {
				c.Irreversible = len(b.Irreversible) > 0 && len(b.Rollback) == 0
			}
		}
		c.Success = c.Plan == "ok" && c.Apply == "ok" && c.Verify == "ok" && (c.Rollback == "ok" || (c.Irreversible && c.Rollback == "not_applicable"))
		if !c.Success {
			c.Failure = "phase_incomplete"
		}
		report.Success = report.Success && c.Success
		report.Cases = append(report.Cases, c)
	}
	return report
}
func saveEvidence(t target, row packageResult) error {
	report := writeEvidence(t.p, row)
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Join(t.path, "tests/lab")
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "report-"+t.version+".json"), append(raw, '\n'), 0644)
}

func initial(b pkgspec.Binding) capabilityResult {
	r := capabilityResult{Capability: b.Capability, Plan: "not_run", Apply: "not_run", Verify: "not_run", Rollback: "not_run"}
	if len(b.Rollback) == 0 && len(b.Irreversible) > 0 {
		r.Rollback = "not_applicable"
		r.Reason = "irreversible"
	}
	return r
}
func phase(value string) string {
	switch value {
	case "ok":
		return "ok"
	case "not_run":
		return "not_run"
	default:
		return "failed"
	}
}
func assess(p *pkgspec.Package, b pkgspec.Binding, d change.Detail) capabilityResult {
	r := initial(b)
	if len(d.Targets) != 1 {
		return r
	}
	state := d.Targets[0].MutationState
	r.Apply = phase(mockaudit.WritePhase(p, state.Steps, "apply", len(b.Steps)))
	r.Verify = phase(mockaudit.VerificationPhase(b, state))
	if len(b.Rollback) > 0 {
		r.Rollback = phase(mockaudit.WritePhase(p, state.RollbackSteps, "rollback", len(b.Rollback)))
	}
	return r
}
func (r labReport) write(dir string) error {
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dir, "lab-verification.json"), append(raw, '\n'), 0644); err != nil {
		return err
	}
	var text strings.Builder
	text.WriteString("# 实验室验证 / Laboratory verification\n\n真实二进制与受治理变更 / Real binary and governed changes. D40: 全阶段通过的写绑定登记为 device；不可逆能力验证成功后登记并标明不可回滚。Passing write bindings receive device evidence; irreversible bindings require successful verification and retain their irreversible label. Evidence is bound to current executable definitions.\n\n| Package | Package version | Product version | Capability | Plan | Apply | Verify | Rollback | Reason |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, p := range r.Packages {
		for _, c := range p.Capabilities {
			fmt.Fprintf(&text, "| %s | %s | %s | %s | %s | %s | %s | %s | %s |\n", p.Package, p.PackageVersion, p.ProductVersion, c.Capability, c.Plan, c.Apply, c.Verify, c.Rollback, c.Reason)
		}
	}
	text.WriteString("\n| Package | Setup | Readonly suite | Cleanup | Reason |\n|---|---|---|---|---|\n")
	for _, p := range r.Packages {
		fmt.Fprintf(&text, "| %s | %s | %s | %s | %s |\n", p.Package, p.Setup, p.Readonly, p.Cleanup, p.Reason)
	}
	for _, p := range r.Partial {
		fmt.Fprintf(&text, "\n## %s — 部分验证 / Partial verification\n\nCMDB API 层已在 %s 验证，网关认证层未验证 / CMDB API layer verified on %s; gateway authentication is unverified. These proxy results never promote device evidence.\n\n| Target | Executed | Success | Failure |\n|---|---|---|---|\n", p.Package, p.ProductVersion, p.ProductVersion)
		for _, c := range p.Evidence.Cases {
			target := c.Operation
			if c.Dataset != "" {
				target = "dataset:" + c.Dataset
			}
			if c.Capability != "" {
				target = "capability:" + c.Capability
			}
			fmt.Fprintf(&text, "| %s | %t | %t | %s |\n", target, c.Executed, c.Success, c.Failure)
		}
	}
	return os.WriteFile(filepath.Join(dir, "lab-verification.md"), []byte(text.String()), 0644)
}

// A setup or dependency failure must retain every expected capability row.
func fillMissing(p *pkgspec.Package, r packageResult) packageResult {
	seen := map[string]bool{}
	for _, c := range r.Capabilities {
		seen[c.Capability] = true
	}
	for _, b := range p.Bindings {
		def, _ := p.Capability(b.Capability)
		if def.Kind != "mutation" || seen[b.Capability] {
			continue
		}
		row := initial(b)
		row.Reason = "dependency_unavailable"
		r.Capabilities = append(r.Capabilities, row)
	}
	return r
}
