package mock_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func serviceNowDevice(t *testing.T, table string) (*executor.Executor, executor.Device) {
	t.Helper()
	p, validation := pkgspec.Load("../../packages/itsm/servicenow-itsm")
	require.Empty(t, validation.Errors, validation.String())
	h, err := mock.New("itsm/servicenow-itsm", mock.Options{Seed: 42, Credential: "fake-servicenow-password"})
	require.NoError(t, err)
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo", "table": table}, Secret: map[string]any{"password": "fake-servicenow-password"}}
}

func TestR22aServiceNowIncidentLifecycle(t *testing.T) {
	e, d := serviceNowDevice(t, "incident")
	r := runner.New(e)
	ctx := context.Background()
	input := map[string]any{"title": "Suspicious connection", "description": "Investigate endpoint", "type": "incident", "priority": "p2", "reason": "security investigation", "assignment_group": "00000000000000000000000000000011", "assignee": "00000000000000000000000000000012"}
	plan, err := r.Plan(ctx, d, "ticket.create", input)
	require.NoError(t, err)
	require.Equal(t, "planned", plan.Status)
	created, err := r.Apply(ctx, d, "ticket.create", input, nil)
	require.NoError(t, err)
	require.True(t, created.Verified)
	out := created.Output.(map[string]any)
	id := out["ticket_id"].(string)
	require.NotEmpty(t, out["number"])
	read := func() map[string]any {
		got, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": id}, 0)
		require.NoError(t, err)
		return got.Data.(map[string]any)
	}
	before := read()
	require.Equal(t, "p2", before["priority"])
	require.Equal(t, "new", before["status"])
	update := map[string]any{"ticket_id": id, "priority": "p1", "assignee": "00000000000000000000000000000013", "reason": "escalate"}
	changed, err := r.Apply(ctx, d, "ticket.update", update, nil)
	require.NoError(t, err)
	require.True(t, changed.Verified)
	require.Equal(t, "p1", read()["priority"])
	_, err = r.Rollback(ctx, d, "ticket.update", changed, nil)
	require.NoError(t, err)
	restored := read()
	require.Equal(t, before["priority"], restored["priority"])
	require.Equal(t, before["assignee"], restored["assignee"])
	for _, visibility := range []string{"internal", "public"} {
		comment, err := r.Apply(ctx, d, "ticket.comment", map[string]any{"ticket_id": id, "body": "Investigation evidence", "visibility": visibility, "reason": "document work"}, nil)
		require.NoError(t, err)
		require.True(t, comment.Verified)
		require.NotEmpty(t, comment.Output.(map[string]any)["comment_id"])
		_, err = r.Rollback(ctx, d, "ticket.comment", comment, nil)
		require.Error(t, err)
	}
	_, err = r.Rollback(ctx, d, "ticket.create", created, nil)
	require.NoError(t, err)
	require.Equal(t, "canceled", read()["status"])
}

func TestR22aServiceNowCloseResolvesBeforeClosing(t *testing.T) {
	e, d := serviceNowDevice(t, "incident")
	r := runner.New(e)
	ctx := context.Background()
	state, err := r.Apply(ctx, d, "ticket.close", map[string]any{"ticket_id": "00000000000000000000000000000001", "resolution": "Root cause fixed", "reason": "verified recovery"}, nil)
	require.NoError(t, err)
	require.True(t, state.Verified)
	got, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": "00000000000000000000000000000001"}, 0)
	require.NoError(t, err)
	require.Equal(t, "closed", got.Data.(map[string]any)["status"])
	_, err = r.Apply(ctx, d, "ticket.close", map[string]any{"ticket_id": "00000000000000000000000000000001", "resolution": "Already closed", "reason": "Recheck"}, nil)
	require.Error(t, err, "closed incidents must not be resolved again")
	require.Len(t, state.Steps, 4)
	_, err = r.Rollback(ctx, d, "ticket.close", state, nil)
	require.Error(t, err)
}

func TestR22aServiceNowDatasetsAndOffline(t *testing.T) {
	for _, table := range []string{"incident", "change_request", "problem"} {
		t.Run(table, func(t *testing.T) {
			e, d := serviceNowDevice(t, table)
			_, err := e.Invoke(context.Background(), d, d.PackageRef.Probe.Operation, nil)
			require.NoError(t, err)
			ds, ok := d.PackageRef.Dataset("incident-tickets")
			require.True(t, ok)
			result, err := e.Invoke(context.Background(), d, ds.Operation, nil)
			require.NoError(t, err)
			require.Len(t, result.Items, 3)
			for _, raw := range result.Items {
				row, err := ds.Normalize(context.Background(), raw)
				require.NoError(t, err)
				require.NotEmpty(t, row)
			}
		})
	}
	p, v := pkgspec.Load("../../packages/itsm/servicenow-itsm")
	require.Empty(t, v.Errors, v.String())
	report := pkgtest.Run(context.Background(), p, "")
	require.True(t, report.Success, "%+v", report)
	require.NotEmpty(t, report.Cases)
}

func TestR22aServiceNowUpdateRejectsAcknowledgedButIgnoredWrite(t *testing.T) {
	p, v := pkgspec.Load("../../packages/itsm/servicenow-itsm")
	require.Empty(t, v.Errors, v.String())
	for i, c := range p.Cases {
		if c.Name != "update priority and assignee then restore" {
			continue
		}
		// An upstream business rule can acknowledge PATCH but retain the old values.
		c.Mock[2].Respond = c.Mock[0].Respond
		c.Mock[3].Respond = c.Mock[0].Respond
		c.Expect = pkgspec.Expect{Success: false, Code: "SF_VERIFY_FAILED"}
		p.Cases[i] = c
	}
	report := pkgtest.Run(context.Background(), p, "update priority and assignee then restore")
	require.True(t, report.Success, "%+v", report)
}

func TestR22aServiceNowChangeAndProblemCancellation(t *testing.T) {
	for _, table := range []string{"change_request", "problem"} {
		t.Run(table, func(t *testing.T) {
			e, d := serviceNowDevice(t, table)
			r := runner.New(e)
			ctx := context.Background()
			typ := table
			if table == "change_request" {
				typ = "change"
			}
			input := map[string]any{"title": "Assess security issue", "description": "Investigation evidence", "type": typ, "priority": "p4", "assignee": "00000000000000000000000000000012", "reason": "Incident triage"}
			_, err := r.Plan(ctx, d, "ticket.create", input)
			require.NoError(t, err)
			created, err := r.Apply(ctx, d, "ticket.create", input, nil)
			require.NoError(t, err)
			require.True(t, created.Verified)
			_, err = r.Rollback(ctx, d, "ticket.create", created, nil)
			require.NoError(t, err)
			got, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": created.Output.(map[string]any)["ticket_id"]}, 0)
			require.NoError(t, err)
			require.Equal(t, "canceled", got.Data.(map[string]any)["status"])
			closed, err := r.Apply(ctx, d, "ticket.close", map[string]any{"ticket_id": "00000000000000000000000000000001", "resolution": "Work reviewed", "reason": "Verified"}, nil)
			require.NoError(t, err)
			require.True(t, closed.Verified)
			_, err = r.Apply(ctx, d, "ticket.close", map[string]any{"ticket_id": "00000000000000000000000000000002", "resolution": "No approval", "reason": "Attempt"}, nil)
			require.Error(t, err, "closing must not bypass review or resolution")
		})
	}
}

func TestR22aServiceNowStrictProtocolAndWorkflow(t *testing.T) {
	for _, tc := range []struct {
		name, table, method, path, body string
		want                            int
	}{
		{"missing title", "incident", "POST", "", `{"description":"test","impact":"2","urgency":"2"}`, 400},
		{"unknown field", "incident", "PATCH", "/00000000000000000000000000000001", `{"invented":"field"}`, 400},
		{"skip resolution", "incident", "PATCH", "/00000000000000000000000000000001", `{"state":"7","close_code":"Solution provided","close_notes":"done"}`, 409},
		{"missing resolution notes", "incident", "PATCH", "/00000000000000000000000000000001", `{"state":"6","close_code":"Solution provided"}`, 409},
		{"skip change approval", "change_request", "PATCH", "/00000000000000000000000000000002", `{"state":"3","close_code":"successful","close_notes":"done"}`, 409},
		{"skip problem assessment", "problem", "PATCH", "/00000000000000000000000000000002", `{"state":"107","resolution_code":"canceled","work_notes":"cancel"}`, 409},
		{"unknown record", "incident", "GET", "/ffffffffffffffffffffffffffffffff", "", 404},
		{"unsupported method", "incident", "DELETE", "/00000000000000000000000000000001", "", 405},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, err := mock.New("itsm/servicenow-itsm", mock.Options{Seed: 42, Credential: "fake-servicenow-password"})
			require.NoError(t, err)
			req := httptest.NewRequest(tc.method, "http://mock/api/now/v1/table/"+tc.table+tc.path+"?sysparm_display_value=false&sysparm_exclude_reference_link=true", strings.NewReader(tc.body))
			req.SetBasicAuth("demo", "fake-servicenow-password")
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			require.Equal(t, tc.want, rec.Code, rec.Body.String())
			req = httptest.NewRequest(http.MethodGet, "http://mock/api/now/v1/table/incident/00000000000000000000000000000001", nil)
			rec = httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			require.Equal(t, 401, rec.Code)
		})
	}
}

func TestR22aServiceNowMockAudit(t *testing.T) {
	p, v := pkgspec.Load("../../packages/itsm/servicenow-itsm")
	require.Empty(t, v.Errors, v.String())
	result := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: p.Metadata.Name, Version: p.Metadata.Version}, p)
	for _, check := range result.Checks {
		t.Run(check.Kind+"/"+check.ID, func(t *testing.T) {
			if check.ID == "ticket.comment" || check.ID == "ticket.close" {
				require.Equal(t, "rollback_unavailable", check.Reason, "%+v", check)
				require.Len(t, check.Phases, 4)
				for _, phase := range check.Phases[:3] {
					require.Equal(t, "ok", phase.Status, "%+v", check)
				}
				return
			}
			require.Equal(t, "ok", check.Status, "%+v", check)
			require.Zero(t, check.MappingErrors)
		})
	}
}

func TestR22aServiceNowBlankAssignmentRestoration(t *testing.T) {
	e, d := serviceNowDevice(t, "incident")
	r := runner.New(e)
	ctx := context.Background()
	created, err := r.Apply(ctx, d, "ticket.create", map[string]any{"title": "Unassigned incident", "description": "Needs triage", "priority": "p3", "type": "incident", "reason": "Review"}, nil)
	require.NoError(t, err)
	id := created.Output.(map[string]any)["ticket_id"]
	updated, err := r.Apply(ctx, d, "ticket.update", map[string]any{"ticket_id": id, "assignment_group": "00000000000000000000000000000011", "assignee": "00000000000000000000000000000012", "reason": "Assign"}, nil)
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "ticket.update", updated, nil)
	require.NoError(t, err)
	got, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": id}, 0)
	require.NoError(t, err)
	require.Equal(t, "", got.Data.(map[string]any)["assignee"])
	require.Equal(t, "", got.Data.(map[string]any)["assignment_group"])
}

func TestR22aServiceNowConcurrentJournalFailsVerification(t *testing.T) {
	p, v := pkgspec.Load("../../packages/itsm/servicenow-itsm")
	require.Empty(t, v.Errors, v.String())
	for i, c := range p.Cases {
		if c.Name != "append internal journal" {
			continue
		}
		c.Mock[2].Respond.Body = map[string]any{"result": []any{map[string]any{"sys_id": "00000000000000000000000000000999", "element_id": "00000000000000000000000000000001", "element": "work_notes", "value": "Concurrent different content"}}}
		c.Expect = pkgspec.Expect{Success: false, Code: "SF_VERIFY_FAILED"}
		p.Cases[i] = c
	}
	report := pkgtest.Run(context.Background(), p, "append internal journal")
	require.True(t, report.Success, "%+v", report)
}

func TestR22aServiceNowStablePaginationAndInputBounds(t *testing.T) {
	e, d := serviceNowDevice(t, "incident")
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].ID == "table.list" {
			d.PackageRef.Operations[i].Pagination.PageSize = 2
		}
	}
	got, err := e.Invoke(context.Background(), d, "table.list", nil)
	require.NoError(t, err)
	require.Len(t, got.Items, 3)
	require.Equal(t, 2, got.Pages)
	filtered, err := e.Invoke(context.Background(), d, "table.list", map[string]any{"updated_at": "2026-10-17 00:00:00", "updated_op": ">="})
	require.NoError(t, err)
	require.Len(t, filtered.Items, 2)
	require.Equal(t, "00000000000000000000000000000002", filtered.Items[0].(map[string]any)["sys_id"])
	_, err = e.Invoke(context.Background(), d, "table.list", map[string]any{"updated_at": "2026-10-17 00:00:00^ORstate=7"})
	require.Error(t, err)
	r := runner.New(e)
	for _, typ := range []string{"change", "problem", "service_request", "task"} {
		_, err = r.Plan(context.Background(), d, "ticket.create", map[string]any{"title": "wrong table", "description": "test", "priority": "p2", "type": typ, "reason": "test"})
		require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
	}
	_, err = r.Plan(context.Background(), d, "ticket.create", map[string]any{"title": "too many assets", "description": "test", "priority": "p2", "type": "incident", "assets": []any{"a", "b"}, "reason": "test"})
	require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
}

func TestR22aServiceNowUpdatedTimeFractionalBoundary(t *testing.T) {
	e, d := serviceNowDevice(t, "incident")
	ds, ok := d.PackageRef.Dataset("incident-tickets")
	require.True(t, ok)
	kind, ok := d.PackageRef.DataKind("incident")
	require.True(t, ok)
	for _, tc := range []struct {
		op, value string
		want      int
	}{
		{"lt", "2026-10-16T08:00:00.500Z", 1},
		{"lt", "2026-10-16T08:00:00Z", 0},
		{"lte", "2026-10-16T08:00:00.500Z", 1},
		{"lte", "2026-10-16T08:00:00Z", 1},
		{"gt", "2026-10-16T08:00:00.500Z", 2},
		{"gt", "2026-10-16T08:00:00Z", 2},
		{"gte", "2026-10-16T08:00:00.500Z", 2},
		{"gte", "2026-10-16T08:00:00Z", 3},
	} {
		t.Run(tc.op+tc.value, func(t *testing.T) {
			node := filter.Node{Field: "updated_time", Op: tc.op, Value: tc.value}
			plan, err := ds.Plan(context.Background(), node, filter.TimeRange{}, false)
			require.NoError(t, err)
			require.Equal(t, node, plan.Local, "upstream rounding requires the exact local filter")
			got, err := e.Invoke(context.Background(), d, ds.Operation, plan.Input)
			require.NoError(t, err)
			count := 0
			for _, raw := range got.Items {
				row, err := ds.Normalize(context.Background(), raw)
				require.NoError(t, err)
				if filter.Match(plan.Local, row, kind.FieldMap()) {
					count++
				}
			}
			require.Equal(t, tc.want, count)
		})
	}
}
