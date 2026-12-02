package glpi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestStrictAuthenticationAndTicketContracts(t *testing.T) {
	h := New(42, "fake-glpi-secret")
	request := func(method, path, body, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	require.Equal(t, 401, request("GET", "/api.php/v2/Assistance/Ticket", "", "").Code)
	require.Equal(t, 401, request("GET", "/api.php/v2/Assistance/Ticket/1", "", "fake-glpi-access").Code, "a token must be issued before it can be used")
	login := func(scope string) *httptest.ResponseRecorder {
		form := url.Values{"grant_type": {"password"}, "scope": {scope}, "client_id": {"fake-glpi-client"}, "client_secret": {"fake-glpi-secret"}, "username": {"demo"}, "password": {"fake-glpi-secret"}}
		r := httptest.NewRequest("POST", "/api.php/token", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	require.Equal(t, 400, login("inventory").Code)
	w := login("api")
	require.Equal(t, 200, w.Code)
	var auth map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &auth))
	token := auth["access_token"].(string)
	require.Equal(t, 400, request("POST", "/api.php/v2/Assistance/Ticket", `{"name":"missing content"}`, token).Code)
	require.Equal(t, 400, request("PATCH", "/api.php/v2/Assistance/Ticket/1", `{"status":{"id":6}}`, token).Code, "must resolve before closing")
	require.Equal(t, 400, request("PATCH", "/api.php/v2/Assistance/Ticket/1", `{"priority":9}`, token).Code)
	require.Equal(t, 400, request("POST", "/api.php/v2/Assistance/Ticket/1/Timeline/Followup", `{"content":"missing visibility"}`, token).Code)
	require.Equal(t, 400, request("GET", "/api.php/v2/Assistance/Ticket?filter=unknown==1&start=0&limit=10&sort=date_mod,id", "", token).Code)
	r := httptest.NewRequest("GET", "/api.php/v2/Assistance/Ticket/1", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("GLPI-Entity", "999")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, 403, w.Code, "entity cannot expand access")
}

func testDevice(t *testing.T) (*executor.Executor, executor.Device) {
	return testDeviceWithHandler(t, New(42, "fake-glpi-secret"))
}

func TestFollowupDiscoveryFeedsReadonlyDetail(t *testing.T) {
	e, d := testDevice(t)
	ctx := context.Background()
	_, err := runner.New(e).Apply(ctx, d, "ticket.comment", map[string]any{"ticket_id": "1", "body": "Synthetic followup", "visibility": "internal", "reason": "test discovery"}, nil)
	require.NoError(t, err)
	listed, err := e.Invoke(ctx, d, "followups.list", map[string]any{"ticket_id": "1"})
	require.NoError(t, err)
	require.Len(t, listed.Items, 1)
	id := listed.Items[0].(map[string]any)["id"]
	require.Equal(t, "1", id)
	result, err := e.Invoke(ctx, d, "followup.get", map[string]any{"ticket_id": "1", "comment_id": id})
	require.NoError(t, err)
	require.Equal(t, "Synthetic followup", result.Data.(map[string]any)["content"])
}

func testDeviceWithHandler(t *testing.T, handler http.Handler) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{Expressions: expr.New(expr.Options{})})
	t.Cleanup(e.Close)
	d := executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "username": "demo", "client_id": "fake-glpi-client", "entity": "0", "profile": "4"}, Secret: map[string]any{"password": "fake-glpi-secret", "client_secret": "fake-glpi-secret"}}
	return e, d
}

func TestGovernedTicketLifecycle(t *testing.T) {
	e, d := testDevice(t)
	r := runner.New(e)
	ctx := context.Background()
	input := map[string]any{"title": "Investigate synthetic alert", "description": "Literal <text> & evidence", "type": "incident", "priority": "p2", "reason": "test lifecycle", "external_ref": "fake-alert"}
	plan, err := r.Plan(ctx, d, "ticket.create", input)
	require.NoError(t, err)
	require.Equal(t, "planned", plan.Status)
	created, err := r.Apply(ctx, d, "ticket.create", input, nil)
	require.NoError(t, err)
	require.True(t, created.Verified)
	id := created.Output.(map[string]any)["ticket_id"].(string)
	read := func() map[string]any {
		v, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": id}, 0)
		require.NoError(t, err)
		return v.Data.(map[string]any)
	}
	require.Equal(t, "p2", read()["priority"])
	updated, err := r.Apply(ctx, d, "ticket.update", map[string]any{"ticket_id": id, "priority": "p1", "reason": "escalate"}, nil)
	require.NoError(t, err)
	require.True(t, updated.Verified)
	require.Equal(t, "p1", read()["priority"])
	_, err = r.Rollback(ctx, d, "ticket.update", updated, nil)
	require.NoError(t, err)
	require.Equal(t, "p2", read()["priority"])
	_, err = r.Rollback(ctx, d, "ticket.update", updated, nil)
	require.NoError(t, err, "snapshot restoration can be replayed")
	require.Equal(t, "p2", read()["priority"])
	comment, err := r.Apply(ctx, d, "ticket.comment", map[string]any{"ticket_id": id, "body": "Finding", "visibility": "internal", "reason": "evidence"}, nil)
	require.NoError(t, err)
	require.True(t, comment.Verified)
	closed, err := r.Apply(ctx, d, "ticket.close", map[string]any{"ticket_id": id, "resolution": "Investigated", "reason": "finish"}, nil)
	require.NoError(t, err)
	require.True(t, closed.Verified)
	require.Equal(t, "closed", read()["status"])
	_, err = r.Rollback(ctx, d, "ticket.create", created, nil)
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "ticket.create", created, nil)
	require.NoError(t, err, "soft deletion can be replayed without purging")
	raw, err := e.Invoke(ctx, d, "tickets.get", map[string]any{"ticket_id": id})
	require.NoError(t, err)
	require.Equal(t, true, raw.Data.(map[string]any)["is_deleted"])
}

func TestPaginationNormalizationAndPushdown(t *testing.T) {
	e, d := testDevice(t)
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 1
		}
	}
	result, err := e.Invoke(context.Background(), d, "tickets.list", nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 3)
	for _, row := range result.Items {
		_, err := d.PackageRef.Datasets[0].Normalize(context.Background(), row)
		require.NoError(t, err)
	}
	result, err = e.Invoke(context.Background(), d, "tickets.list", map[string]any{"updated_from": "2026-10-02T00:00:00Z"})
	require.NoError(t, err)
	require.Len(t, result.Items, 2)
}

func TestDatasetPushdownPreservesFractionalUpperBound(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	plan, err := p.Datasets[0].Plan(context.Background(), filter.Node{Field: "updated_time", Op: "lte", Value: "2026-10-02T00:00:00.5Z"}, filter.TimeRange{}, false)
	require.NoError(t, err)
	require.Equal(t, "2026-10-02T00:00:00.5Z", plan.Input["updated_to"], "rounding down an upper bound would lose matching rows")
}

func TestOptionalScopeHeaders(t *testing.T) {
	for _, configured := range []bool{false, true} {
		t.Run(map[bool]string{false: "omitted", true: "configured"}[configured], func(t *testing.T) {
			handler := New(42, "fake-glpi-secret")
			e, d := testDeviceWithHandler(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				entity, profile := r.Header.Get("GLPI-Entity"), r.Header.Get("GLPI-Profile")
				wantEntity, wantProfile := "", ""
				if configured && r.URL.Path != "/api.php/token" {
					wantEntity, wantProfile = "0", "4"
				}
				if entity != wantEntity || profile != wantProfile {
					http.Error(w, "scope headers mismatch", 500)
					return
				}
				if wantEntity == "" && (len(r.Header.Values("GLPI-Entity")) != 0 || len(r.Header.Values("GLPI-Profile")) != 0) {
					http.Error(w, "empty optional headers must be omitted", 500)
					return
				}
				handler.ServeHTTP(w, r)
			}))
			if !configured {
				delete(d.Config, "entity")
				delete(d.Config, "profile")
			}
			_, err := e.Invoke(context.Background(), d, "tickets.get", map[string]any{"ticket_id": "1"})
			require.NoError(t, err)
		})
	}
}

func TestIgnoredPriorityWriteFailsVerification(t *testing.T) {
	handler := New(42, "fake-glpi-secret")
	e, d := testDeviceWithHandler(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch {
			write(w, 200, ticket(1, "Synthetic ticket 1", "Synthetic evidence", 3, "2026-10-01T00:00:00Z"))
			return
		}
		handler.ServeHTTP(w, r)
	}))
	_, err := runner.New(e).Apply(context.Background(), d, "ticket.update", map[string]any{"ticket_id": "1", "priority": "p1", "reason": "verify ignored upstream writes"}, nil)
	require.ErrorContains(t, err, "SF_VERIFY_FAILED")
}

func TestExpiredBearerReauthenticatesOnce(t *testing.T) {
	handler := New(42, "fake-glpi-secret")
	var logins, reads atomic.Int32
	e, d := testDeviceWithHandler(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api.php/token" {
			logins.Add(1)
		}
		if r.Method == http.MethodGet && reads.Add(1) == 1 {
			fail(w, 401, "Synthetic expired access token")
			return
		}
		handler.ServeHTTP(w, r)
	}))
	_, err := e.Invoke(context.Background(), d, "tickets.get", map[string]any{"ticket_id": "1"})
	require.NoError(t, err)
	require.EqualValues(t, 2, logins.Load())
	require.EqualValues(t, 2, reads.Load())
}

func TestCreatePriorityDriftFailsVerification(t *testing.T) {
	for _, field := range []string{"priority", "urgency", "impact"} {
		t.Run(field, func(t *testing.T) {
			handler := New(42, "fake-glpi-secret")
			e, d := testDeviceWithHandler(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet && r.URL.Path == "/api.php/v2/Assistance/Ticket/4" {
					recorder := httptest.NewRecorder()
					handler.ServeHTTP(recorder, r)
					var item map[string]any
					if json.Unmarshal(recorder.Body.Bytes(), &item) != nil {
						http.Error(w, "invalid synthetic ticket", 500)
						return
					}
					item[field] = 2
					write(w, 200, item)
					return
				}
				handler.ServeHTTP(w, r)
			}))
			_, err := runner.New(e).Apply(context.Background(), d, "ticket.create", map[string]any{"title": "Investigate alert", "description": "Evidence", "type": "incident", "priority": "p2", "reason": "detect upstream business-rule overrides"}, nil)
			require.ErrorContains(t, err, "SF_VERIFY_FAILED")
		})
	}
}
