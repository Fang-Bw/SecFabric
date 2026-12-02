package main

import (
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestPhaseReportUsesEvidenceAndDoesNotSerializeValues(t *testing.T) {
	p := &pkgspec.Package{Operations: []pkgspec.Operation{{ID: "write", Kind: "mutation"}}}
	b := pkgspec.Binding{Capability: "ticket.comment", Steps: []pkgspec.Step{{Operation: "write"}}, Verify: &pkgspec.Verify{Operation: "read"}, Irreversible: map[string]string{"en": "irreversible"}}
	detail := change.Detail{Status: "succeeded", Error: "private-error", Targets: []change.Target{{MutationState: runner.MutationState{Verified: true, Output: map[string]any{"ticket_id": "private-id"}, Steps: []runner.StepRecord{{Phase: "apply", Operation: "write", Status: "succeeded", Result: "private-response"}}}}}}
	row := assess(p, b, detail)
	require.Equal(t, "ok", row.Apply)
	require.Equal(t, "ok", row.Verify)
	require.Equal(t, "not_applicable", row.Rollback)
	require.Equal(t, "irreversible", row.Reason)
	raw, err := json.Marshal(row)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "private")
	detail.Targets[0].Verified = false
	detail.Targets[0].Steps = append(detail.Targets[0].Steps, runner.StepRecord{Phase: "verify", Status: "failed"})
	row = assess(p, b, detail)
	require.Equal(t, "failed", row.Verify)
	detail.Targets[0].Steps[0].Status = "skipped"
	row = assess(p, b, detail)
	require.Equal(t, "failed", row.Apply)
}

func TestLabWriteEvidenceRetainsFailedAndUnexecutedCapabilities(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/itsm/zentao-v1")
	require.Empty(t, validation.Errors)
	row := packageResult{ProductVersion: "21.7.9", Capabilities: []capabilityResult{{Capability: "ticket.update", Plan: "ok", Apply: "ok", Verify: "ok", Rollback: "failed"}}}
	evidence := writeEvidence(p, fillMissing(p, row))
	require.False(t, evidence.Success)
	require.Equal(t, p.LabDigest(), evidence.SpecDigest)
	require.Equal(t, "tools/labverify", evidence.Producer)
	require.Len(t, evidence.Cases, 3)
	for _, c := range evidence.Cases {
		require.False(t, c.Success)
	}
}
