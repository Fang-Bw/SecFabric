package pkgspec

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func labFixture(t *testing.T) *Package { return isolatedLabFixture(t, "zentao-v1") }
func isolatedLabFixture(t *testing.T, name string) *Package {
	t.Helper()
	p, r := Load("../../packages/itsm/" + name)
	require.Empty(t, r.Errors)
	for name := range p.Files {
		if strings.HasPrefix(name, "tests/lab/") || strings.HasPrefix(name, "tests/live/report-") {
			delete(p.Files, name)
		}
	}
	p, r = FromFiles(p.Files)
	require.Empty(t, r.Errors)
	return p
}
func attachLab(t *testing.T, p *Package, c LabResult) {
	t.Helper()
	raw, err := json.Marshal(LabReport{Producer: "tools/labverify", ProductVersion: "21.7.9", SpecDigest: p.LabDigest(), Success: c.Success, Cases: []LabResult{c}})
	require.NoError(t, err)
	p.Files["tests/lab/report-21.7.9.json"] = raw
}
func passingLab() LabResult {
	return LabResult{Capability: "ticket.update", Executed: true, Success: true, Plan: "ok", Apply: "ok", Verify: "ok", Rollback: "ok"}
}
func TestLabEvidencePromotesOnlyPassingBoundMutation(t *testing.T) {
	p := labFixture(t)
	attachLab(t, p, passingLab())
	p.applyLabEvidence()
	for _, b := range p.Bindings {
		if b.Capability == "ticket.update" {
			require.Equal(t, []string{"21.7.9"}, b.DeviceVersions)
		} else {
			require.Empty(t, b.DeviceVersions)
		}
	}
	for _, op := range p.Operations {
		require.Empty(t, op.DeviceVersions, "binding proof does not prove individual conditional operations")
	}
}
func TestLabEvidenceRejectsIncompletePhasesAndChangedDefinitions(t *testing.T) {
	for _, phase := range []string{"plan", "apply", "verify", "rollback", "executed", "success"} {
		t.Run(phase, func(t *testing.T) {
			p := labFixture(t)
			c := passingLab()
			switch phase {
			case "plan":
				c.Plan = "failed"
			case "apply":
				c.Apply = "not_run"
			case "verify":
				c.Verify = "failed"
			case "rollback":
				c.Rollback = "not_applicable"
			case "executed":
				c.Executed = false
			case "success":
				c.Success = false
			}
			attachLab(t, p, c)
			p.applyLabEvidence()
			for _, b := range p.Bindings {
				require.Empty(t, b.DeviceVersions)
			}
		})
	}
	for _, file := range []string{"connector.yaml", "operations/bugs.yaml", "capabilities.yaml"} {
		t.Run(file, func(t *testing.T) {
			p := labFixture(t)
			attachLab(t, p, passingLab())
			p.Files[file] = append(p.Files[file], '\n')
			p.applyLabEvidence()
			for _, b := range p.Bindings {
				require.Empty(t, b.DeviceVersions)
			}
		})
	}
}
func TestLabEvidenceIrreversibleRequiresMatchingDeclaration(t *testing.T) {
	p := isolatedLabFixture(t, "glpi-v11")
	c := passingLab()
	c.Capability = "ticket.comment"
	c.Irreversible = true
	c.Rollback = "not_applicable"
	attachLab(t, p, c)
	p.applyLabEvidence()
	for _, b := range p.Bindings {
		if b.Capability == c.Capability {
			require.Equal(t, []string{"21.7.9"}, b.DeviceVersions)
		}
	}
}
func TestReadonlyEvidenceStillCannotPromoteMutation(t *testing.T) {
	p := labFixture(t)
	p.applyLiveResult("21.7.9", LiveResult{Capability: "ticket.update", Success: true, Executed: true})
	for _, b := range p.Bindings {
		require.Empty(t, b.DeviceVersions)
	}
}

func TestLabEvidenceSurvivesPackageLoadingBoundary(t *testing.T) {
	p := labFixture(t)
	attachLab(t, p, passingLab())
	loaded, validation := FromFiles(p.Files)
	require.Empty(t, validation.Errors)
	_, present := loaded.Files["tests/lab/report-21.7.9.json"]
	require.True(t, present, "write evidence must survive loading")
	for _, b := range loaded.Bindings {
		if b.Capability == "ticket.update" {
			require.Equal(t, []string{"21.7.9"}, b.DeviceVersions)
		}
	}
}
