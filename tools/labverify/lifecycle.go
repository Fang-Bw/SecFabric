package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type changeAPI interface {
	call(context.Context, string, string, any, any) error
}
type lifecycle struct {
	api     changeAPI
	target  target
	device  int64
	created change.Detail
	ticket  string
}

func (l *lifecycle) execute(ctx context.Context, id string, input map[string]any) (capabilityResult, change.Detail) {
	b, _ := runner.Binding(l.target.p, id)
	row := initial(b)
	request := map[string]any{"capability": id, "selector": map[string]any{"deviceIds": []int64{l.device}}, "input": input, "reason": "secfabric-lab-verification", "idempotencyKey": fmt.Sprintf("secfabric-lab-%d", time.Now().UnixNano()), "dryRun": true}
	var preview change.Detail
	if l.api.call(ctx, "POST", "/api/v1/changes", request, &preview) != nil || preview.Status != "planned" || len(preview.Plan) != 1 || preview.Plan[0].Status != "planned" {
		row.Plan = "failed"
		return row, change.Detail{}
	}
	row.Plan = "ok"
	request["dryRun"] = false
	var detail change.Detail
	if l.api.call(ctx, "POST", "/api/v1/changes", request, &detail) != nil {
		row.Apply = "failed"
		return row, detail
	}
	detail, err := l.wait(ctx, detail)
	result := assess(l.target.p, b, detail)
	result.Plan = "ok"
	if err != nil {
		result.Apply = "failed"
	}
	return result, detail
}
func (l *lifecycle) wait(ctx context.Context, d change.Detail) (change.Detail, error) {
	deadline := time.NewTimer(90 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		switch d.Status {
		case "succeeded", "failed", "partially_failed", "rolled_back", "rollback_failed":
			return d, nil
		case "pending_approval":
			return d, errors.New("unexpected approval requirement")
		}
		select {
		case <-ctx.Done():
			return d, ctx.Err()
		case <-deadline.C:
			return d, errors.New("change timed out")
		case <-ticker.C:
		}
		if err := l.api.call(ctx, "GET", fmt.Sprintf("/api/v1/changes/%d", d.ID), nil, &d); err != nil {
			return d, err
		}
	}
}
func (l *lifecycle) rollback(ctx context.Context, detail change.Detail, b pkgspec.Binding) (change.Detail, error) {
	if detail.ID <= 0 {
		return detail, errors.New("no change to roll back")
	}
	if len(detail.Targets) == 1 && !detail.Targets[0].Drift && assess(l.target.p, b, detail).Rollback == "ok" {
		return detail, nil
	}
	action := "rollback"
	if detail.Status == "rollback_failed" {
		action = "retry-rollback"
	}
	err := l.api.call(ctx, "POST", fmt.Sprintf("/api/v1/changes/%d/%s", detail.ID, action), map[string]string{"reason": "secfabric-lab-cleanup"}, &detail)
	if err != nil {
		return detail, err
	}
	return l.wait(ctx, detail)
}
func (l *lifecycle) run(ctx context.Context, binary string) packageResult {
	result := l.target.result()
	var created struct{ ID int64 }
	body := map[string]any{"name": "secfabric-lab-" + l.target.id, "packageName": l.target.p.Metadata.Name, "packageVersion": l.target.p.Metadata.Version, "config": l.target.device.Config, "secrets": l.target.device.Secret}
	if l.api.call(ctx, "POST", "/api/v1/devices", body, &created) != nil || created.ID == 0 {
		result.Setup = "failed"
		return result
	}
	result.Setup = "ok"
	l.device = created.ID
	input := map[string]any{"title": fmt.Sprintf("secfabric-lab-%d", time.Now().UnixNano()), "description": "Synthetic laboratory verification", "priority": "p3", "type": "incident", "reason": "secfabric-lab-verification"}
	if l.target.id == "zentao-v1" {
		input["type"] = "task"
	}
	if l.target.id == "itop-itsm-v3" && l.target.device.Config["ticket_class"] == "UserRequest" {
		input["type"] = "service_request"
	}
	for key, value := range l.target.create {
		input[key] = value
	}
	// The prefix cannot be overridden by the private input file.
	input["title"] = fmt.Sprintf("secfabric-lab-%d", time.Now().UnixNano())
	row, detail := l.execute(ctx, "ticket.create", input)
	l.created = detail
	result.Capabilities = append(result.Capabilities, row)
	l.ticket = createdTicket(detail)
	if l.ticket == "" {
		result.Cleanup = "unknown"
		result.Reason = "create_identity_unavailable"
		return result
	}
	if row.Apply != "ok" || row.Verify != "ok" {
		l.cleanup(&result, false)
		return result
	}
	for _, id := range []string{"ticket.update", "ticket.comment"} {
		b, exists := runner.Binding(l.target.p, id)
		if !exists {
			continue
		}
		in := map[string]any{"ticket_id": l.ticket, "reason": "secfabric-lab-verification"}
		if id == "ticket.update" {
			in["priority"] = "p2"
		} else {
			in["body"] = "secfabric-lab-followup"
			in["visibility"] = "internal"
		}
		r, d := l.execute(ctx, id, in)
		if len(b.Rollback) > 0 && r.Apply == "ok" {
			rolled, err := l.rollback(ctx, d, b)
			if err != nil {
				r.Rollback = "failed"
			} else {
				r.Rollback = assess(l.target.p, b, rolled).Rollback
			}
		}
		result.Capabilities = append(result.Capabilities, r)
	}
	// Keep created records alive long enough for independent bounded readonly evidence.
	command := exec.CommandContext(ctx, binary, "pkg", "test", l.target.path, "--live", "--env-file", l.target.env, "--product-version", l.target.version)
	if command.Run() == nil {
		result.Readonly = "ok"
	} else {
		result.Readonly = "failed"
	}
	b, exists := runner.Binding(l.target.p, "ticket.close")
	closed := false
	if exists {
		r, d := l.execute(ctx, "ticket.close", map[string]any{"ticket_id": l.ticket, "resolution": "secfabric-lab-verification complete", "reason": "secfabric-lab-cleanup"})
		closed = r.Apply == "ok" && r.Verify == "ok"
		if len(b.Rollback) > 0 && closed {
			rolled, err := l.rollback(ctx, d, b)
			if err != nil {
				r.Rollback = "failed"
			} else {
				r.Rollback = assess(l.target.p, b, rolled).Rollback
			}
			closed = false
		}
		result.Capabilities = append(result.Capabilities, r)
	}
	l.cleanup(&result, closed)
	return result
}
func (l *lifecycle) cleanup(result *packageResult, closed bool) {
	// Cleanup uses its own bounded context even if the operator canceled the run.
	cleanup, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	createBinding, _ := runner.Binding(l.target.p, "ticket.create")
	if len(createBinding.Rollback) > 0 {
		rolled, err := l.rollback(cleanup, l.created, createBinding)
		if err == nil {
			result.Capabilities[0].Rollback = assess(l.target.p, createBinding, rolled).Rollback
		} else {
			result.Capabilities[0].Rollback = "failed"
		}
		// A successful retry retains failed attempts in the evidence history.
		// Keep that phase failed, but report actual cleanup from the platform state.
		reconciled := err == nil && len(rolled.Targets) == 1 && !rolled.Targets[0].Drift && rolled.Status == "rolled_back"
		if result.Capabilities[0].Rollback == "ok" || reconciled {
			result.Cleanup = "compensated"
		} else {
			result.Cleanup = "failed"
		}
	} else if closed || l.closeOwned(cleanup) {
		result.Cleanup = "closed"
	} else {
		result.Cleanup = "failed"
	}
}
func createdTicket(d change.Detail) string {
	if len(d.Targets) != 1 {
		return ""
	}
	state := d.Targets[0].MutationState
	if output, ok := state.Output.(map[string]any); ok {
		if id, ok := output["ticket_id"].(string); ok && id != "" {
			return id
		}
	}
	// Only successful create-step identities can drive compensation. A verify
	// failure can precede output mapping, but must not strand a created object.
	for _, name := range []string{"create", "create_bug", "create_ticket"} {
		step, _ := state.ApplySteps[name].(map[string]any)
		data, _ := step["data"].(map[string]any)
		if id := numericID(data["id"]); id != "" {
			return id
		}
	}
	return ""
}
func numericID(v any) string {
	text := fmt.Sprint(v)
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil || n <= 0 {
		return ""
	}
	return text
}
func (t target) result() packageResult {
	return packageResult{Package: t.id, PackageVersion: t.p.Metadata.Version, ProductVersion: t.version, Setup: "not_run", Readonly: "not_run", Cleanup: "not_run", Capabilities: []capabilityResult{}}
}
func unavailable(id, reason string) packageResult {
	p, _ := pkgspec.Load("packages/itsm/" + id)
	t := target{id: id, p: p}
	r := t.result()
	r.Reason = reason
	r.ProductVersion = "unavailable"
	r.Cleanup = "not_applicable"
	for _, b := range p.Bindings {
		def, _ := p.Capability(b.Capability)
		if def.Kind == "mutation" {
			c := initial(b)
			c.Reason = reason
			r.Capabilities = append(r.Capabilities, c)
		}
	}
	return r
}

// Reconcile through the readonly capability before closing an owned ticket.
// This is cleanup only: its success must not overwrite a failed evidence phase.
func (l *lifecycle) closeOwned(ctx context.Context) bool {
	if l.ticket == "" {
		return false
	}
	var read struct {
		Results []struct {
			Status string         `json:"status"`
			Data   map[string]any `json:"data"`
		} `json:"results"`
	}
	body := map[string]any{"capability": "ticket.read", "selector": map[string]any{"deviceIds": []int64{l.device}}, "input": map[string]any{"ticket_id": l.ticket}, "limit": 1, "timeout": "20s"}
	if l.api.call(ctx, "POST", "/api/v1/query/capability", body, &read) != nil || len(read.Results) != 1 || read.Results[0].Status != "ok" {
		return false
	}
	if read.Results[0].Data["status"] == "closed" {
		return true
	}
	if _, ok := runner.Binding(l.target.p, "ticket.close"); !ok {
		return false
	}
	row, _ := l.execute(ctx, "ticket.close", map[string]any{"ticket_id": l.ticket, "resolution": "secfabric-lab-cleanup", "reason": "secfabric-lab-cleanup"})
	return row.Apply == "ok" && row.Verify == "ok"
}
