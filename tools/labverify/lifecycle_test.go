package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestCreateIdentitySurvivesFailedVerification(t *testing.T) {
	d := change.Detail{Targets: []change.Target{{MutationState: runner.MutationState{ApplySteps: map[string]any{"create": map[string]any{"data": map[string]any{"id": float64(73)}}}}}}}
	require.Equal(t, "73", createdTicket(d), "cleanup must retain an identity produced before verify failed")
	d.Targets[0].ApplySteps = map[string]any{"current": map[string]any{"data": map[string]any{"id": float64(99)}}}
	require.Empty(t, createdTicket(d), "never mistake a preexisting read for an owned created object")
}

type fakeChanges struct {
	t          *testing.T
	requests   []map[string]any
	rollbacks  int
	next       int64
	failClose  bool
	failCreate bool
	failAuto   bool
	retries    int
}

func (f *fakeChanges) call(_ context.Context, method, path string, input, output any) error {
	if path == "/api/v1/devices" {
		raw, _ := json.Marshal(map[string]any{"id": 7})
		return json.Unmarshal(raw, output)
	}
	d := change.Detail{Status: "succeeded", Targets: []change.Target{{MutationState: runner.MutationState{Verified: true, Applied: true}}}}
	if strings.HasSuffix(path, "/rollback") || strings.HasSuffix(path, "/retry-rollback") {
		if f.failCreate && !f.failAuto {
			return errors.New("failed changes cannot request rollback")
		}
		if f.failAuto {
			if !strings.HasSuffix(path, "/retry-rollback") {
				return errors.New("rollback_failed requires retry endpoint")
			}
			f.retries++
		}
		f.rollbacks++
		d.Status = "rolled_back"
		d.Targets[0].RollbackSteps = []runner.StepRecord{{Phase: "rollback", Operation: "write", Status: "succeeded"}}
		if f.failAuto {
			d.Targets[0].RollbackSteps = append([]runner.StepRecord{{Phase: "rollback", Operation: "write", Status: "failed"}}, d.Targets[0].RollbackSteps...)
		}
	} else {
		in := input.(map[string]any)
		raw, _ := json.Marshal(in)
		var saved map[string]any
		_ = json.Unmarshal(raw, &saved)
		f.requests = append(f.requests, saved)
		if in["dryRun"] == true {
			d.Status = "planned"
			d.Plan = []change.PlanTarget{{Status: "planned"}}
		} else {
			f.next++
			d.ID = f.next
			d.Targets[0].Steps = []runner.StepRecord{{Phase: "apply", Operation: "write", Status: "succeeded"}}
			d.Targets[0].Output = map[string]any{"ticket_id": "73"}
			if (f.failClose && in["capability"] == "ticket.close") || (f.failCreate && in["capability"] == "ticket.create") {
				d.Targets[0].Verified = false
				d.Targets[0].Steps = append(d.Targets[0].Steps, runner.StepRecord{Phase: "verify", Status: "failed"})
				d.Status = "failed"
				if f.failCreate {
					d.Targets[0].RollbackSteps = []runner.StepRecord{{Phase: "rollback", Operation: "write", Status: "succeeded"}}
					if f.failAuto {
						d.Status = "rollback_failed"
						d.Targets[0].Drift = true
						d.Targets[0].RollbackSteps[0].Status = "failed"
					}
				}
			}
		}
	}
	*(output.(*change.Detail)) = d
	return nil
}
func TestLifecycleAlwaysCompensatesCreateAfterLaterFailure(t *testing.T) {
	p := &pkgspec.Package{Metadata: pkgspec.Metadata{Name: "test", Version: "1.0.0"}, Operations: []pkgspec.Operation{{ID: "write", Kind: "mutation"}}}
	for _, cap := range []string{"ticket.create", "ticket.update", "ticket.close"} {
		p.Bindings = append(p.Bindings, pkgspec.Binding{Capability: cap, Steps: []pkgspec.Step{{Operation: "write"}}, Verify: &pkgspec.Verify{Operation: "read"}, Rollback: []pkgspec.Step{{Operation: "write"}}})
	}
	api := &fakeChanges{t: t, failClose: true}
	l := lifecycle{api: api, target: target{id: "zentao-v1", version: "21.7.9", p: p, device: executor.Device{Config: map[string]any{}, Secret: map[string]any{}}}}
	result := l.run(context.Background(), "/usr/bin/true")
	require.Equal(t, "compensated", result.Cleanup)
	require.Equal(t, 2, api.rollbacks, "update rollback and final create compensation both execute")
	require.Equal(t, "failed", result.Capabilities[2].Verify)
	for i, in := range api.requests {
		require.Equal(t, i%2 == 0, in["dryRun"], "plan precedes every apply")
	}
	first := api.requests[0]["input"].(map[string]any)
	require.True(t, strings.HasPrefix(first["title"].(string), "secfabric-lab-"))
}

func TestCreatedTicketPreservesBlueKingSerialNumber(t *testing.T) {
	d := change.Detail{Targets: []change.Target{{MutationState: runner.MutationState{Output: map[string]any{"ticket_id": "SYNTHETIC-SN-73"}}}}}
	require.Equal(t, "SYNTHETIC-SN-73", createdTicket(d))
}

func TestFailedCreateVerificationCompensatesWithoutFurtherWrites(t *testing.T) {
	p := &pkgspec.Package{Metadata: pkgspec.Metadata{Name: "test", Version: "1.0.0"}, Operations: []pkgspec.Operation{{ID: "write", Kind: "mutation"}}}
	for _, cap := range []string{"ticket.create", "ticket.update", "ticket.close"} {
		p.Bindings = append(p.Bindings, pkgspec.Binding{Capability: cap, Steps: []pkgspec.Step{{Operation: "write"}}, Verify: &pkgspec.Verify{Operation: "read"}, Rollback: []pkgspec.Step{{Operation: "write"}}})
	}
	api := &fakeChanges{t: t, failCreate: true}
	l := lifecycle{api: api, target: target{id: "zentao-v1", p: p, device: executor.Device{Config: map[string]any{}, Secret: map[string]any{}}}}
	result := l.run(context.Background(), "/usr/bin/true")
	require.Equal(t, "compensated", result.Cleanup)
	require.Equal(t, 0, api.rollbacks, "automatic compensation must not be requested again")
	require.Len(t, api.requests, 2, "only the create plan/apply should have run")
}

func TestFailedAutomaticCompensationUsesRetryEndpoint(t *testing.T) {
	p := &pkgspec.Package{Operations: []pkgspec.Operation{{ID: "write", Kind: "mutation"}}, Bindings: []pkgspec.Binding{{Capability: "ticket.create", Rollback: []pkgspec.Step{{Operation: "write"}}}}}
	api := &fakeChanges{failCreate: true, failAuto: true}
	l := lifecycle{api: api, target: target{p: p}, created: change.Detail{ID: 1, Status: "rollback_failed", Targets: []change.Target{{MutationState: runner.MutationState{Drift: true}}}}}
	r := packageResult{Capabilities: []capabilityResult{{Capability: "ticket.create"}}}
	l.cleanup(&r, false)
	require.Equal(t, 1, api.retries)
	require.Equal(t, "compensated", r.Cleanup)
}

type cleanupAPI struct {
	t             *testing.T
	reads, writes int
	alreadyClosed bool
}

func (f *cleanupAPI) call(ctx context.Context, method, path string, input, output any) error {
	require.NoError(f.t, ctx.Err(), "cleanup must have an independent context")
	if path == "/api/v1/query/capability" {
		f.reads++
		status := "assigned"
		if f.alreadyClosed {
			status = "closed"
		}
		raw, _ := json.Marshal(map[string]any{"results": []any{map[string]any{"status": "ok", "data": map[string]any{"status": status}}}})
		return json.Unmarshal(raw, output)
	}
	require.Equal(f.t, "/api/v1/changes", path)
	in := input.(map[string]any)
	require.Equal(f.t, "ticket.close", in["capability"])
	d := change.Detail{ID: 3, Status: "planned", Plan: []change.PlanTarget{{Status: "planned"}}}
	if in["dryRun"] == false {
		f.writes++
		d.Status = "succeeded"
		d.Targets = []change.Target{{MutationState: runner.MutationState{Verified: true, Steps: []runner.StepRecord{{Operation: "close", Phase: "apply", Status: "succeeded"}}}}}
	}
	*(output.(*change.Detail)) = d
	return nil
}
func TestCleanupClosesOwnedIrreversibleCreateAfterCancellation(t *testing.T) {
	for _, closed := range []bool{false, true} {
		p := &pkgspec.Package{Operations: []pkgspec.Operation{{ID: "close", Kind: "mutation"}}, Bindings: []pkgspec.Binding{{Capability: "ticket.create", Irreversible: pkgspec.Localized{"en": "no delete"}}, {Capability: "ticket.close", Steps: []pkgspec.Step{{Operation: "close"}}, Verify: &pkgspec.Verify{Operation: "read"}, Irreversible: pkgspec.Localized{"en": "no reopen"}}}}
		api := &cleanupAPI{t: t, alreadyClosed: closed}
		l := lifecycle{api: api, target: target{p: p}, device: 7, ticket: "synthetic-owned-ticket"}
		result := packageResult{Capabilities: []capabilityResult{{Capability: "ticket.create", Apply: "ok", Verify: "failed"}}}
		l.cleanup(&result, false)
		require.Equal(t, "closed", result.Cleanup)
		require.Equal(t, 1, api.reads)
		if closed {
			require.Zero(t, api.writes)
		} else {
			require.Equal(t, 1, api.writes)
		}
		require.Equal(t, "failed", result.Capabilities[0].Verify, "cleanup cannot erase validation failures")
	}
}
