package mock_test

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestR22bBlueKingLifecycleAndDataset(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/itsm/blueking-itsm")
	require.Empty(t, validation.Errors, validation.String())
	h, err := mock.New("itsm/blueking-itsm", mock.Options{Seed: 42, Credential: "fake-blueking-secret"})
	require.NoError(t, err)
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	d := executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "bk_app_code": "fake-blueking-app", "bk_username": "demo", "service_id": 7, "title_key": "title", "description_key": "description", "priority_key": "priority", "assets_key": "assets"}, Secret: map[string]any{"bk_app_secret": "fake-blueking-secret"}}
	r := runner.New(e)
	ctx := context.Background()
	in := map[string]any{"title": "Investigate synthetic alert", "description": "Review synthetic evidence", "priority": "p2", "type": "service_request", "assets": []any{"ci-1"}, "reason": "Security triage"}
	plan, err := r.Plan(ctx, d, "ticket.create", in)
	require.NoError(t, err)
	require.Equal(t, "planned", plan.Status)
	created, err := r.Apply(ctx, d, "ticket.create", in, nil)
	require.NoError(t, err)
	require.True(t, created.Verified)
	out := created.Output.(map[string]any)
	require.NotEmpty(t, out["number"])
	read := func() map[string]any {
		res, err := r.Execute(ctx, d, "ticket.read", map[string]any{"ticket_id": out["ticket_id"]}, 0)
		require.NoError(t, err)
		return res.Data.(map[string]any)
	}
	require.Equal(t, "in_progress", read()["status"])
	require.Equal(t, "p2", read()["priority"])
	_, err = r.Rollback(ctx, d, "ticket.create", created, nil)
	require.NoError(t, err)
	require.Equal(t, "canceled", read()["status"])
	_, err = r.Rollback(ctx, d, "ticket.create", created, nil)
	require.NoError(t, err, "withdraw compensation should tolerate replay")
	ds, ok := p.Dataset("incident-tickets")
	require.True(t, ok)
	result, err := e.Invoke(ctx, d, ds.Operation, nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 204, "must exhaust native pages including created record")
	for _, raw := range result.Items {
		row, err := ds.Normalize(ctx, raw)
		require.NoError(t, err)
		require.NotEmpty(t, row["ticket_id"])
		require.NotEmpty(t, row["event_time"])
	}
	unknown := result.Items[0].(map[string]any)
	unknown["status_raw"] = "FUTURE_STATE"
	row, err := ds.Normalize(ctx, unknown)
	require.NoError(t, err, "unknown vendor enums remain raw without dropping the row")
	require.Nil(t, row["status"])
	for _, capability := range []string{"ticket.comment", "ticket.update", "ticket.close"} {
		_, ok := runner.Binding(p, capability)
		require.False(t, ok, "classic API lacks the required standard semantic")
	}
	report := pkgtest.Run(ctx, p, "")
	require.True(t, report.Success, "%+v", report)
	require.NotEmpty(t, report.Cases)
}

func TestR22bBlueKingPaginationFitsDatasetBudget(t *testing.T) {
	p, v := pkgspec.Load("../../packages/itsm/blueking-itsm")
	require.Empty(t, v.Errors, v.String())
	dataset, _ := p.Dataset("incident-tickets")
	op, _ := p.Operation(dataset.Operation)
	deadline, err := time.ParseDuration(dataset.Limits.Timeout)
	require.NoError(t, err)
	requests := (dataset.Limits.MaxRows + op.Pagination.PageSize - 1) / op.Pagination.PageSize
	// Reserve half the deadline for upstream processing and transport latency.
	require.Less(t, time.Duration(requests)*100*time.Millisecond, deadline/2)
}

func TestR22bBlueKingMockAudit(t *testing.T) {
	p, v := pkgspec.Load("../../packages/itsm/blueking-itsm")
	require.Empty(t, v.Errors, v.String())
	result := mockaudit.AuditPackage(context.Background(), catalog.Entry{ID: p.Metadata.Name, Version: p.Metadata.Version}, p)
	for _, check := range result.Checks {
		require.Equal(t, "ok", check.Status, "%+v", check)
		require.Zero(t, check.MappingErrors)
		for _, phase := range check.Phases {
			require.Equal(t, "ok", phase.Status, "%+v", check)
		}
	}
}

func TestR22bBlueKingRejectsAmbiguousPriorityMapping(t *testing.T) {
	p, v := pkgspec.Load("../../packages/itsm/blueking-itsm")
	require.Empty(t, v.Errors, v.String())
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	d := executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": "http://mock", "bk_app_code": "fake-blueking-app", "bk_username": "demo", "service_id": 7, "description_key": "description", "priority_key": "priority", "priority_p1": "same", "priority_p2": "same"}, Secret: map[string]any{"bk_app_secret": "fake-secret"}}
	_, err := runner.New(e).Plan(context.Background(), d, "ticket.create", map[string]any{"title": "Triage", "description": "Evidence", "priority": "p1", "type": "service_request", "reason": "Investigate"})
	require.Error(t, err, "duplicate reverse mapping must fail before any write")
}

func TestR22bBlueKingDoesNotInventTypesOrCrossServiceScope(t *testing.T) {
	for _, name := range []string{"unknown service type", "different service"} {
		t.Run(name, func(t *testing.T) {
			p, v := pkgspec.Load("../../packages/itsm/blueking-itsm")
			require.Empty(t, v.Errors, v.String())
			index := 1
			if name == "unknown service type" {
				index = 6
			}
			c := p.Cases[index]
			body := c.Mock[0].Respond.Body.(map[string]any)
			data := body["data"].(map[string]any)
			if name == "unknown service type" {
				items := data["items"].([]any)
				items[0].(map[string]any)["service_type"] = "FUTURE_TYPE"
				c.Expect.Assert = "result.items[0].data_type == ''"
			} else {
				data["service_id"] = 99
				c.Expect = pkgspec.Expect{Success: false}
			}
			p.Cases = []pkgspec.TestCase{c}
			report := pkgtest.Run(context.Background(), p, "")
			require.True(t, report.Success, "%+v", report)
		})
	}
}
