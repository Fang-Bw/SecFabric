package mock_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/zentao"
	"github.com/JimWen/secfabric/internal/mockaudit"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestR22bZenTaoPackageContracts(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/itsm/zentao-v1")
	require.Empty(t, validation.Errors, validation.String())
	require.NotNil(t, p.Probe)
	require.Len(t, p.Bindings, 4)
	ds, ok := p.Dataset("incident-tickets")
	require.True(t, ok)
	require.Equal(t, "incident", ds.Kind)
	report := pkgtest.Run(context.Background(), p, "")
	require.True(t, report.Success, "%+v", report)
	require.NotEmpty(t, report.Cases)
}

func zentaoDevice(t *testing.T, resource string, available bool) (*executor.Executor, executor.Device) {
	t.Helper()
	p, v := pkgspec.Load("../../packages/itsm/zentao-v1")
	require.Empty(t, v.Errors, v.String())
	server := httptest.NewServer(zentao.NewWithTickets(42, "fake-zentao-password", available))
	t.Cleanup(server.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": server.URL, "account": "demo", "product_id": 1, "resource": resource, "issue_type": "security", "module_id": 0, "severity": 3, "resolved_build": "trunk"}, Secret: map[string]any{"password": "fake-zentao-password"}}
}

func TestR22bZenTaoGovernedLifecycles(t *testing.T) {
	for _, resource := range []string{"bugs", "tickets"} {
		t.Run(resource, func(t *testing.T) {
			e, d := zentaoDevice(t, resource, true)
			r := runner.New(e)
			ctx := context.Background()
			input := map[string]any{"title": "Security finding", "description": "Investigate evidence", "type": map[string]string{"bugs": "task", "tickets": "incident"}[resource], "priority": "p2", "reason": "security triage"}
			_, err := r.Plan(ctx, d, "ticket.create", input)
			require.NoError(t, err)
			created, err := r.Apply(ctx, d, "ticket.create", input, nil)
			require.NoError(t, err)
			require.True(t, created.Verified)
			id := created.Output.(map[string]any)["ticket_id"].(string)
			read := func() map[string]any {
				got, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": id}, 0)
				require.NoError(t, err)
				return got.Data.(map[string]any)
			}
			before := read()
			require.Equal(t, "new", before["status"])
			if resource == "bugs" {
				require.Equal(t, "p2", before["priority"])
				update := map[string]any{"ticket_id": id, "priority": "p1", "reason": "Escalate"}
				_, err = r.Plan(ctx, d, "ticket.update", update)
				require.NoError(t, err)
				changed, err := r.Apply(ctx, d, "ticket.update", update, nil)
				require.NoError(t, err)
				require.True(t, changed.Verified)
				require.Equal(t, "p1", read()["priority"])
				_, err = r.Rollback(ctx, d, "ticket.update", changed, nil)
				require.NoError(t, err)
				require.Equal(t, "p2", read()["priority"])
				closeInput := map[string]any{"ticket_id": id, "resolution": "Root cause fixed", "reason": "Recovery verified"}
				_, err = r.Plan(ctx, d, "ticket.close", closeInput)
				require.NoError(t, err)
				closed, err := r.Apply(ctx, d, "ticket.close", closeInput, nil)
				require.NoError(t, err)
				require.True(t, closed.Verified)
				require.Equal(t, "closed", read()["status"])
				_, err = r.Rollback(ctx, d, "ticket.close", closed, nil)
				require.NoError(t, err)
				require.Equal(t, "new", read()["status"])
			} else {
				require.Equal(t, "", before["priority"])
				_, err = r.Plan(ctx, d, "ticket.update", map[string]any{"ticket_id": id, "priority": "p1", "reason": "Escalate"})
				require.Error(t, err)
				_, err = r.Plan(ctx, d, "ticket.close", map[string]any{"ticket_id": id, "resolution": "Fixed", "reason": "Verify"})
				require.Error(t, err)
			}
			_, err = r.Rollback(ctx, d, "ticket.create", created, nil)
			require.NoError(t, err)
			_, err = r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": id}, 0)
			require.Error(t, err)
		})
	}
}

func TestR22bZenTaoProbeAndDataset(t *testing.T) {
	for _, resource := range []string{"bugs", "tickets"} {
		t.Run(resource, func(t *testing.T) {
			e, d := zentaoDevice(t, resource, false)
			got, err := e.Invoke(context.Background(), d, "module.probe", nil)
			if resource == "tickets" {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, true, got.Items[0].(map[string]any)["module_available"])
			rows, err := e.Invoke(context.Background(), d, "records.list", nil)
			require.NoError(t, err)
			require.Len(t, rows.Items, 3)
			ds, ok := d.PackageRef.Dataset("incident-tickets")
			require.True(t, ok)
			for _, raw := range rows.Items {
				row, err := ds.Normalize(context.Background(), raw)
				require.NoError(t, err)
				require.Equal(t, "task", row["data_type"])
				require.Equal(t, "p2", row["priority"])
				require.NotEmpty(t, row["event_time"])
			}
		})
	}
}

func TestR22bZenTaoMockAudit(t *testing.T) {
	p, v := pkgspec.Load("../../packages/itsm/zentao-v1")
	require.Empty(t, v.Errors, v.String())
	result := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: p.Metadata.Name, Version: p.Metadata.Version}, p)
	require.Len(t, result.Checks, 7)
	for _, check := range result.Checks {
		t.Run(check.Kind+"/"+check.ID, func(t *testing.T) {
			require.Equal(t, "ok", check.Status, "%+v", check)
			require.Zero(t, check.MappingErrors)
			if check.Kind == "mutation" {
				require.Len(t, check.Phases, 4)
				for _, phase := range check.Phases {
					require.Equal(t, "ok", phase.Status, "%+v", check)
				}
			}
		})
	}
}

func TestR22bZenTaoDocumentedStatusObject(t *testing.T) {
	p, v := pkgspec.Load("../../packages/itsm/zentao-v1")
	require.Empty(t, v.Errors, v.String())
	ds, ok := p.Dataset("incident-tickets")
	require.True(t, ok)
	raw := map[string]any{"id": 1, "title": "Object status", "steps": "Evidence", "status": map[string]any{"code": "active", "name": "Active"}, "pri": 2, "openedDate": "2026-10-19T00:00:00Z", "lastEditedDate": "2026-10-19T00:00:00Z"}
	row, err := ds.Normalize(context.Background(), raw)
	require.NoError(t, err)
	require.Equal(t, "new", row["status"])
	require.Equal(t, "active", row["status_raw"])
	require.Equal(t, raw["status"], row["raw"].(map[string]any)["status"])
}

func TestR22bZenTaoRepeatedClosePreservesExistingClosedBug(t *testing.T) {
	e, d := zentaoDevice(t, "bugs", true)
	ctx := context.Background()
	_, err := e.Invoke(ctx, d, "bug.resolve", map[string]any{"ticket_id": "1", "fields": map[string]any{"resolution": "fixed", "resolvedBuild": "trunk", "comment": "Existing fix"}})
	require.NoError(t, err)
	_, err = e.Invoke(ctx, d, "bug.close", map[string]any{"ticket_id": "1", "fields": map[string]any{"comment": "Existing close"}})
	require.NoError(t, err)
	_, err = runner.New(e).Apply(ctx, d, "ticket.close", map[string]any{"ticket_id": "1", "resolution": "Repeated close", "reason": "Review existing state"}, nil)
	require.Error(t, err)
	got, err := runner.New(e).Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": "1"}, 0)
	require.NoError(t, err)
	require.Equal(t, "closed", got.Data.(map[string]any)["status"], "a rejected close must never reactivate a previously closed Bug")
}

func TestR24aZenTaoLocalTimesPreserveTicketWithoutInventedTimezone(t *testing.T) {
	p, v := pkgspec.Load("../../packages/itsm/zentao-v1")
	require.Empty(t, v.Errors, v.String())
	ds, _ := p.Dataset("incident-tickets")
	raw := map[string]any{"id": 1, "title": "Synthetic local dates", "steps": "Evidence", "status": "active", "pri": 3, "openedDate": "2026-10-28 10:00:00", "lastEditedDate": "0000-00-00 00:00:00", "resolvedDate": "2026-10-28 11:00:00"}
	row, err := ds.Normalize(context.Background(), raw)
	require.NoError(t, err)
	require.Equal(t, "1", row["ticket_id"])
	for _, field := range []string{"created_time", "updated_time", "resolved_time"} {
		require.Nil(t, row[field])
	}
	require.Equal(t, raw["openedDate"], row["raw"].(map[string]any)["openedDate"])
}

func TestR24aZenTaoReadNeverEditedBug(t *testing.T) {
	e, d := zentaoDevice(t, "bugs", true)
	ctx := context.Background()
	created, err := e.Invoke(ctx, d, "bugs.create", map[string]any{"fields": map[string]any{
		"title": "Synthetic unedited Bug", "steps": "Evidence", "pri": 2, "severity": 3, "type": "security", "module": 0,
	}})
	require.NoError(t, err)
	id := created.Data.(map[string]any)["id"]
	got, err := runner.New(e).Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": fmt.Sprint(id)}, 0)
	require.NoError(t, err)
	row := got.Data.(map[string]any)
	require.Equal(t, "Synthetic unedited Bug", row["title"])
	require.Equal(t, "", row["updated_time"])
	require.Equal(t, "", row["assignee"])
	require.Nil(t, row["raw"].(map[string]any)["lastEditedDate"])
	ds, _ := d.PackageRef.Dataset("incident-tickets")
	normalized, err := ds.Normalize(ctx, row["raw"])
	require.NoError(t, err)
	require.Nil(t, normalized["updated_time"])
	require.Equal(t, "Synthetic unedited Bug", normalized["title"])
}
