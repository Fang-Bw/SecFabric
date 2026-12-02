package mock_test

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestR22aJiraLifecycle(t *testing.T) {
	for _, name := range []string{"jira-cloud-v3", "jira-dc-v2"} {
		t.Run(name, func(t *testing.T) {
			e, d := m3Device(t, "itsm/"+name)
			r := runner.New(e)
			ctx := context.Background()
			input := map[string]any{"title": "Investigate synthetic alert", "description": "Literal *text*\nsecond line", "priority": "p2", "type": "task", "reason": "test lifecycle", "assignee": "fake-owner", "assignment_group": "Blue team", "external_ref": "fake-alert-1"}
			plan, err := r.Plan(ctx, d, "ticket.create", input)
			require.NoError(t, err)
			require.Equal(t, "planned", plan.Status)
			created, err := r.Apply(ctx, d, "ticket.create", input, nil)
			require.NoError(t, err)
			require.True(t, created.Verified)
			id := created.Output.(map[string]any)["ticket_id"].(string)
			read := func() map[string]any {
				result, readErr := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": id}, 0)
				require.NoError(t, readErr)
				return result.Data.(map[string]any)
			}
			before := read()
			require.Equal(t, "p2", before["priority"])
			require.Equal(t, "Blue team", before["assignment_group"])
			update := map[string]any{"ticket_id": id, "priority": "p1", "assignee": "fake-new-owner", "assignment_group": "Red team", "reason": "test update"}
			changed, err := r.Apply(ctx, d, "ticket.update", update, nil)
			require.NoError(t, err)
			require.True(t, changed.Verified)
			require.Equal(t, "p1", read()["priority"])
			_, err = r.Rollback(ctx, d, "ticket.update", changed, nil)
			require.NoError(t, err)
			for _, field := range []string{"priority", "assignee", "assignment_group"} {
				require.Equal(t, before[field], read()[field], field)
			}
			comment, err := r.Apply(ctx, d, "ticket.comment", map[string]any{"ticket_id": id, "body": "Private finding", "visibility": "internal", "reason": "test comment"}, nil)
			require.NoError(t, err)
			require.True(t, comment.Verified)
			closeResult, err := r.Apply(ctx, d, "ticket.close", map[string]any{"ticket_id": id, "resolution": "Investigated and fixed", "reason": "test close"}, nil)
			require.NoError(t, err)
			require.True(t, closeResult.Verified)
			require.Equal(t, "closed", read()["status"])
			resolutionComment := m3Invoke(t, e, d, "comment.get", map[string]any{"ticket_id": id, "comment_id": "2"})
			require.Equal(t, "2", resolutionComment.Data.(map[string]any)["id"], "resolution transition retains its comment")
			_, err = r.Rollback(ctx, d, "ticket.close", closeResult, nil)
			require.NoError(t, err)
			require.Equal(t, "new", read()["status"])
			_, err = r.Rollback(ctx, d, "ticket.close", closeResult, nil)
			require.NoError(t, err, "retrying reopen must preserve already restored state")
			_, err = r.Rollback(ctx, d, "ticket.create", created, nil)
			require.NoError(t, err)
			require.Equal(t, "canceled", read()["status"])
			_, err = r.Rollback(ctx, d, "ticket.create", created, nil)
			require.NoError(t, err, "retrying cancellation must preserve already restored state")
		})
	}
}

func TestR22aJiraConfiguredPriorityAndUnassignedSnapshot(t *testing.T) {
	for _, name := range []string{"jira-cloud-v3", "jira-dc-v2"} {
		t.Run(name, func(t *testing.T) {
			e, d := m3Device(t, "itsm/"+name)
			d.Config["priority_p1"] = "Urgent"
			r := runner.New(e)
			ctx := context.Background()
			state, err := r.Apply(ctx, d, "ticket.update", map[string]any{"ticket_id": "SF-1", "priority": "p1", "assignee": "fake-owner", "reason": "custom priority mapping"}, nil)
			require.NoError(t, err)
			read, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": "SF-1"}, 0)
			require.NoError(t, err)
			require.Equal(t, "p1", read.Data.(map[string]any)["priority"])
			require.Equal(t, "Urgent", read.Data.(map[string]any)["priority_raw"])
			_, err = r.Rollback(ctx, d, "ticket.update", state, nil)
			require.NoError(t, err)
			raw := m3Invoke(t, e, d, "issue.get", map[string]any{"ticket_id": "SF-1"})
			require.Nil(t, raw.Data.(map[string]any)["fields"].(map[string]any)["assignee"])
			d.Config["assignment_group_field"] = ""
			_, err = r.Apply(ctx, d, "ticket.update", map[string]any{"ticket_id": "SF-1", "assignment_group": "Team", "reason": "missing field mapping"}, nil)
			require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
			_, err = r.Apply(ctx, d, "ticket.update", map[string]any{"ticket_id": "SF-1", "assignment_group": "", "reason": "missing clear mapping"}, nil)
			require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
		})
	}
}

func TestR22aJiraPaginationProbeAndOffline(t *testing.T) {
	for _, name := range []string{"jira-cloud-v3", "jira-dc-v2"} {
		t.Run(name, func(t *testing.T) {
			e, d := m3Device(t, "itsm/"+name)
			m3Invoke(t, e, d, d.PackageRef.Probe.Operation, d.PackageRef.Probe.Input)
			for i := range d.PackageRef.Operations {
				if d.PackageRef.Operations[i].Pagination != nil {
					d.PackageRef.Operations[i].Pagination.PageSize = 1
				}
			}
			rows := m3Invoke(t, e, d, "issues.search", nil).Items
			require.Len(t, rows, 3)
			require.Equal(t, "https://jira.example.invalid/browse/SF-1", rows[0].(map[string]any)["url"])
			for _, row := range rows {
				_, err := d.PackageRef.Datasets[0].Normalize(context.Background(), row)
				require.NoError(t, err)
			}
			filtered := m3Invoke(t, e, d, "issues.search", map[string]any{"updated_from": "2026-10-02T00:00:00Z"}).Items
			require.Len(t, filtered, 2)
			for i := range d.PackageRef.Operations {
				if d.PackageRef.Operations[i].Pagination != nil {
					d.PackageRef.Operations[i].Pagination.PageSize = 50
				}
			}
			report := pkgtest.Run(context.Background(), d.PackageRef, "")
			require.True(t, report.Success, "%+v", report.Cases)
		})
	}
}

func TestR22aJiraMockAudit(t *testing.T) {
	for _, name := range []string{"jira-cloud-v3", "jira-dc-v2"} {
		t.Run(name, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/itsm/" + name)
			require.Empty(t, validation.Errors, validation.String())
			result := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: name, Version: "1.0.0"}, p)
			for _, check := range result.Checks {
				if check.ID == "ticket.comment" {
					require.Equal(t, "rollback_unavailable", check.Reason, "%+v", check)
					require.Len(t, check.Phases, 4)
					for _, phase := range check.Phases[:3] {
						require.Equal(t, "ok", phase.Status, "%+v", check)
					}
					continue
				}
				require.Equal(t, "ok", check.Status, "%+v", check)
			}
		})
	}
}

func TestR22aJiraRejectsMissingTransition(t *testing.T) {
	for _, name := range []string{"jira-cloud-v3", "jira-dc-v2"} {
		t.Run(name, func(t *testing.T) {
			e, d := m3Device(t, "itsm/"+name)
			d.Config["resolve_transition"] = "Does not exist"
			_, err := runner.New(e).Apply(context.Background(), d, "ticket.close", map[string]any{"ticket_id": "SF-1", "resolution": "Fixed", "reason": "test transition"}, nil)
			require.Error(t, err)
			issue := m3Invoke(t, e, d, "issue.get", map[string]any{"ticket_id": "SF-1"})
			require.Equal(t, "Open", issue.Data.(map[string]any)["fields"].(map[string]any)["status"].(map[string]any)["name"])
		})
	}
}

func TestR22aJiraClosesPreviouslyResolvedIssue(t *testing.T) {
	for _, name := range []string{"jira-cloud-v3", "jira-dc-v2"} {
		t.Run(name, func(t *testing.T) {
			e, d := m3Device(t, "itsm/"+name)
			transition := m3Invoke(t, e, d, "transition.find", map[string]any{"ticket_id": "SF-1", "name": "Resolve Issue"})
			var body any = "Previously investigated"
			if name == "jira-cloud-v3" {
				body = map[string]any{"type": "doc", "version": 1, "content": []any{map[string]any{"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": "Previously investigated"}}}}}
			}
			m3Invoke(t, e, d, "transition.apply", map[string]any{"ticket_id": "SF-1", "transition_id": transition.Data.(map[string]any)["id"], "fields": map[string]any{"resolution": map[string]any{"name": "Done"}}, "update": map[string]any{"comment": []any{map[string]any{"add": map[string]any{"body": body}}}}})
			closed, err := runner.New(e).Apply(context.Background(), d, "ticket.close", map[string]any{"ticket_id": "SF-1", "resolution": "Confirm prior resolution", "reason": "close resolved issue"}, nil)
			require.NoError(t, err)
			require.True(t, closed.Verified)
			comment := m3Invoke(t, e, d, "comment.get", map[string]any{"ticket_id": "SF-1", "comment_id": "2"})
			require.Equal(t, "2", comment.Data.(map[string]any)["id"], "close retains this request's resolution explanation")
		})
	}
}
