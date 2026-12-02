package itop

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func device(t *testing.T, class, mode string) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	srv := httptest.NewServer(New(22, "fake-itop-password"))
	t.Cleanup(srv.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: class + mode, PackageRef: p, Config: map[string]any{"base_url": srv.URL, "auth_mode": mode, "username": "demo", "ticket_class": class, "organization_id": "1", "caller_id": "1", "service_id": "1"}, Secret: map[string]any{"password": "fake-itop-password", "token": "fake-itop-password"}}
}
func TestR22bITopGovernedLifecycle(t *testing.T) {
	for _, class := range []string{"UserRequest", "Incident"} {
		for _, mode := range []string{"password", "token"} {
			t.Run(class+mode, func(t *testing.T) {
				e, d := device(t, class, mode)
				r := runner.New(e)
				ctx := context.Background()
				typ := "service_request"
				if class == "Incident" {
					typ = "incident"
				}
				input := map[string]any{"title": "Investigate synthetic alert", "description": "Literal <finding> & details\nsecond line", "type": typ, "priority": "p2", "assignment_group": "10", "assignee": "20", "reason": "Synthetic lifecycle"}
				plan, err := r.Plan(ctx, d, "ticket.create", input)
				require.NoError(t, err)
				require.Equal(t, "planned", plan.Status)
				state, err := r.Apply(ctx, d, "ticket.create", input, nil)
				require.NoError(t, err)
				require.True(t, state.Verified)
				id := state.Output.(map[string]any)["ticket_id"].(string)
				read := func() map[string]any {
					out, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": id}, 0)
					require.NoError(t, err)
					return out.Data.(map[string]any)
				}
				before := read()
				require.Equal(t, "assigned", before["status"])
				require.Equal(t, "p2", before["priority"])
				updated, err := r.Apply(ctx, d, "ticket.update", map[string]any{"ticket_id": id, "priority": "p1", "assignment_group": "11", "assignee": "21", "reason": "Synthetic reassignment"}, nil)
				require.NoError(t, err)
				require.True(t, updated.Verified)
				require.Equal(t, "p1", read()["priority"])
				_, err = r.Rollback(ctx, d, "ticket.update", updated, nil)
				require.NoError(t, err)
				restored := read()
				for _, key := range []string{"priority", "assignment_group", "assignee", "status"} {
					require.Equal(t, before[key], restored[key], key)
				}
				for _, visibility := range []string{"internal", "public"} {
					comment, err := r.Apply(ctx, d, "ticket.comment", map[string]any{"ticket_id": id, "body": "Literal <comment> & details\nsecond line", "visibility": visibility, "reason": "Synthetic comment"}, nil)
					require.NoError(t, err)
					require.True(t, comment.Verified)
					require.Empty(t, comment.Output.(map[string]any)["comment_id"])
					_, err = r.Rollback(ctx, d, "ticket.comment", comment, nil)
					require.Error(t, err)
				}
				closed, err := r.Apply(ctx, d, "ticket.close", map[string]any{"ticket_id": id, "resolution": "Investigated and fixed", "reason": "Synthetic closure"}, nil)
				require.NoError(t, err)
				require.True(t, closed.Verified)
				require.Equal(t, "closed", read()["status"])
				_, err = r.Rollback(ctx, d, "ticket.close", closed, nil)
				require.Error(t, err)
				_, err = r.Rollback(ctx, d, "ticket.create", state, nil)
				require.Error(t, err)
				out, err := e.Invoke(ctx, d, d.PackageRef.Probe.Operation, nil)
				require.NoError(t, err)
				require.Len(t, out.Items, 3)
				for _, row := range out.Items {
					_, err = d.PackageRef.Datasets[0].Normalize(ctx, row)
					require.NoError(t, err)
				}
			})
		}
	}
}
func TestR22bITopNewPriorityRollbackAndAssignmentBoundary(t *testing.T) {
	e, d := device(t, "UserRequest", "password")
	r := runner.New(e)
	ctx := context.Background()
	created, err := r.Apply(ctx, d, "ticket.create", map[string]any{"title": "Unassigned", "description": "Synthetic description", "type": "service_request", "priority": "p4", "reason": "Synthetic creation"}, nil)
	require.NoError(t, err)
	id := created.Output.(map[string]any)["ticket_id"].(string)
	update, err := r.Apply(ctx, d, "ticket.update", map[string]any{"ticket_id": id, "priority": "p3", "reason": "Synthetic update"}, nil)
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "ticket.update", update, nil)
	require.NoError(t, err)
	_, err = r.Apply(ctx, d, "ticket.update", map[string]any{"ticket_id": id, "assignee": "20", "assignment_group": "10", "reason": "Synthetic forbidden first assignment"}, nil)
	require.Error(t, err)
	out, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": id}, 0)
	require.NoError(t, err)
	row := out.Data.(map[string]any)
	require.Equal(t, "new", row["status"])
	require.Equal(t, "p4", row["priority"])
	require.Empty(t, row["assignee"])
	for _, input := range []map[string]any{{"assignee": "20"}, {"assets": []any{"100"}}, {"external_ref": "alert"}, {"category": "Security"}, {"requester": "bad-id"}} {
		base := map[string]any{"title": "Must reject", "description": "Synthetic description", "type": "service_request", "priority": "p2", "reason": "Synthetic rejection"}
		for k, v := range input {
			base[k] = v
		}
		_, err = r.Plan(ctx, d, "ticket.create", base)
		require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
	}
}
func TestR22bITopAuthenticationVersionAndStrictPayload(t *testing.T) {
	for _, tc := range []struct {
		name, version, mode string
		extra               bool
		want                int
	}{{"password", "1.3", "password", false, 200}, {"token", "1.3", "token", false, 200}, {"bad credentials", "1.3", "bad", false, 401}, {"missing auth", "1.3", "none", false, 401}, {"REST 1.4 rejected", "1.4", "password", false, 400}, {"pagination rejected", "1.3", "password", true, 400}} {
		t.Run(tc.name, func(t *testing.T) {
			q := map[string]any{"operation": "core/get", "class": "UserRequest", "key": "SELECT UserRequest WHERE org_id = 1", "output_fields": outputFields}
			if tc.extra {
				q["limit"] = 100
			}
			data, err := json.Marshal(q)
			require.NoError(t, err)
			form := url.Values{"json_data": {string(data)}}
			if tc.mode == "password" {
				form.Set("auth_user", "demo")
				form.Set("auth_pwd", "fake-itop-password")
			}
			if tc.mode == "bad" {
				form.Set("auth_user", "demo")
				form.Set("auth_pwd", "wrong-fake")
			}
			req := httptest.NewRequest("POST", "/webservices/rest.php?version="+tc.version, strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if tc.mode == "token" {
				req.Header.Set("Auth-Token", "fake-itop-password")
			}
			w := httptest.NewRecorder()
			New(22, "fake-itop-password").ServeHTTP(w, req)
			require.Equal(t, tc.want, w.Code, w.Body.String())
		})
	}
}

func TestR22bITopClosePreservesLiteralResolution(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors)
	upstream := New(22, "fake-itop-password").(*server)
	srv := httptest.NewServer(upstream)
	defer srv.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "literal-resolution", PackageRef: p, Config: map[string]any{"base_url": srv.URL, "auth_mode": "password", "username": "demo", "ticket_class": "UserRequest", "organization_id": "1", "caller_id": "1", "service_id": "1"}, Secret: map[string]any{"password": "fake-itop-password"}}
	state, err := runner.New(e).Apply(context.Background(), d, "ticket.close", map[string]any{"ticket_id": "1", "resolution": "Literal <finding> & details\nsecond line", "reason": "Synthetic literal resolution"}, nil)
	require.NoError(t, err)
	require.True(t, state.Verified)
	require.Equal(t, "<p>Literal &lt;finding&gt; &amp; details<br>second line</p>", upstream.tickets["UserRequest::1"]["solution"])
}

func TestR22bITopConfiguredOrganizationBoundsEveryOperation(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors)
	upstream := New(22, "fake-itop-password").(*server)
	other := ticket("UserRequest", "90")
	other["org_id"] = "2"
	upstream.tickets["UserRequest::90"] = other
	srv := httptest.NewServer(upstream)
	defer srv.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "organization-boundary", PackageRef: p, Config: map[string]any{"base_url": srv.URL, "auth_mode": "password", "username": "demo", "ticket_class": "UserRequest", "organization_id": "1", "caller_id": "1", "service_id": "1"}, Secret: map[string]any{"password": "fake-itop-password"}}
	for _, tc := range []struct {
		op    string
		input map[string]any
	}{
		{"ticket.get", map[string]any{"ticket_id": "90"}},
		{"ticket.update", map[string]any{"ticket_id": "90", "fields": map[string]any{"impact": "1", "urgency": "1"}, "reason": "Synthetic scope review", "safe": true}},
		{"ticket.stimulus", map[string]any{"ticket_id": "90", "stimulus": "ev_resolve", "fields": map[string]any{"solution": "Reviewed", "resolution_code": "assistance", "service_id": "1"}, "reason": "Synthetic scope review", "safe": true}},
	} {
		_, err := e.Invoke(context.Background(), d, tc.op, tc.input)
		require.Error(t, err, tc.op)
	}
	require.Equal(t, "assigned", other["status"])
	require.Equal(t, "2", other["priority"])
}
