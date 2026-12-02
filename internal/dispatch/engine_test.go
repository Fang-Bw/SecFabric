package dispatch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	cmdb "github.com/JimWen/secfabric/internal/mock/vendors/cmdb/servicenow"
	itsm "github.com/JimWen/secfabric/internal/mock/vendors/itsm/servicenow"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

type engineFixture struct {
	testutil.Metadata
	service      *Service
	changes      *change.Service
	devices      *device.Service
	now          time.Time
	rule         Rule
	writes       atomic.Int64
	cmdbFailed   atomic.Bool
	ticketFailed atomic.Bool
}

func newEngineFixture(t *testing.T, m testutil.Metadata) *engineFixture {
	t.Helper()
	f := &engineFixture{Metadata: m, now: time.Now().UTC()}
	reg := registry.New(m.DB, m.Auth, true)
	root := filepath.Dir(filepath.Dir(testutil.PackagePath(t)))
	versions := map[string]string{}
	for _, p := range []string{"itsm/servicenow-itsm", "cmdb/servicenow-cmdb"} {
		imported, err := reg.Import(m.Context, filepath.Join(root, p))
		require.NoError(t, err)
		versions[filepath.Base(p)] = imported.Package.Version
	}
	keys, err := secret.New(bytes.Repeat([]byte{5}, 32))
	require.NoError(t, err)
	exec := executor.New(executor.Options{})
	t.Cleanup(exec.Close)
	f.devices = device.New(m.DB, m.Auth, reg, keys, exec)
	handler := itsm.New(1, "fake-dispatch-password")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" || r.Method == "PATCH" {
			f.writes.Add(1)
			if f.ticketFailed.Load() {
				http.Error(w, "fake-private-upstream-error", http.StatusBadRequest)
				return
			}
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	cmdbHandler := cmdb.New(1, "fake-dispatch-password")
	cmdbServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.cmdbFailed.Load() {
			http.Error(w, "fake-private-upstream-error", 500)
			return
		}
		cmdbHandler.ServeHTTP(w, r)
	}))
	t.Cleanup(cmdbServer.Close)
	ticket, err := f.devices.Create(m.Context, device.WriteInput{Name: "Dispatch ITSM", PackageName: "servicenow-itsm", PackageVersion: versions["servicenow-itsm"], Labels: map[string]string{"zone": "response"}, Config: map[string]any{"base_url": server.URL, "username": "demo", "table": "incident"}, Secrets: map[string]any{"password": "fake-dispatch-password"}})
	require.NoError(t, err)
	asset, err := f.devices.Create(m.Context, device.WriteInput{Name: "Dispatch CMDB", PackageName: "servicenow-cmdb", PackageVersion: versions["servicenow-cmdb"], Config: map[string]any{"base_url": cmdbServer.URL, "username": "demo", "auth_mode": "basic"}, Secrets: map[string]any{"password": "fake-dispatch-password"}})
	require.NoError(t, err)
	f.changes = change.New(m.DB, m.Auth, f.devices, exec, change.Options{Now: func() time.Time { return f.now }})
	q := query.New(m.DB, m.Auth, f.devices, exec, query.Options{})
	f.service = New(m.DB, m.Auth, q, f.changes, Options{Now: func() time.Time { return f.now }})
	r := testRule()
	r.Target.DeviceIDs = []int64{ticket.ID}
	r.CMDB.DeviceIDs = []int64{asset.ID}
	r.Template.AssignmentGroup = "" // ServiceNow requires native group IDs; ownership display still enriches description.
	f.rule, err = f.service.SaveRule(m.Context, 0, r)
	require.NoError(t, err)
	return f
}
func event(n int) Request {
	return Request{Kind: "alert", Event: map[string]any{"host_ip": "192.0.2.10", "alert_name": fmt.Sprintf("Alert %d", n), "severity": 4, "raw": map[string]any{"password": "fake-raw-secret"}}, Reason: "Investigate security incident"}
}
func TestDispatchMockLifecycleAndFloodGates(t *testing.T) {
	exerciseDispatchLifecycle(t, testutil.Setup(t))
}
func TestPostgresDispatchMockLifecycleAndFloodGates(t *testing.T) {
	exerciseDispatchLifecycle(t, testutil.Postgres(t))
}
func exerciseDispatchLifecycle(t *testing.T, m testutil.Metadata) {
	f := newEngineFixture(t, m)
	preview, err := f.service.Preview(f.Context, event(1))
	require.NoError(t, err)
	require.Len(t, preview.Matches, 1)
	require.Equal(t, "preview", preview.Matches[0].Result)
	require.Contains(t, preview.Matches[0].Ticket["description"], "Synthetic Owner")
	require.Zero(t, f.writes.Load())
	first, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Len(t, first.Matches, 1)
	require.Equal(t, "created", first.Matches[0].Result, "%+v", first.Matches[0])
	require.NotEmpty(t, first.Matches[0].TicketID)
	require.Positive(t, first.Matches[0].ChangeID)
	replay, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Equal(t, "duplicate", replay.Matches[0].Result)
	require.Equal(t, first.Matches[0].ChangeID, replay.Matches[0].ChangeID)
	second, err := f.service.Execute(f.Context, event(2))
	require.NoError(t, err)
	require.Equal(t, "commented", second.Matches[0].Result, "%+v", second.Matches[0])
	require.Equal(t, first.Matches[0].TicketID, second.Matches[0].TicketID)
	third, err := f.service.Execute(f.Context, event(3))
	require.NoError(t, err)
	require.Equal(t, "suppressed", third.Matches[0].Result)
	require.EqualValues(t, 1, third.Matches[0].SuppressedCount)
	writes := f.writes.Load()
	f.now = f.now.Add(61 * time.Minute)
	fourth, err := f.service.Execute(f.Context, event(4))
	require.NoError(t, err)
	require.Equal(t, "suppressed", fourth.Matches[0].Result)
	require.EqualValues(t, 2, fourth.Matches[0].SuppressedCount)
	require.Equal(t, writes, f.writes.Load())
	f.now = f.now.Add(61 * time.Minute)
	next, err := f.service.Execute(f.Context, event(5))
	require.NoError(t, err)
	require.Equal(t, "created", next.Matches[0].Result)
	require.NotEqual(t, first.Matches[0].TicketID, next.Matches[0].TicketID)
	records, err := f.service.ListRecords(f.Context, 1, 100)
	require.NoError(t, err)
	require.NotEmpty(t, records.Items)
	var persisted []model.DispatchRecord
	require.NoError(t, f.DB.Find(&persisted).Error)
	require.NotContains(t, fmt.Sprint(persisted), "fake-raw-secret")
	require.NotContains(t, fmt.Sprint(persisted), "Alert 1")
}
func TestDispatchEnrichmentFailureDoesNotBlock(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	f.cmdbFailed.Store(true)
	out, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Equal(t, "created", out.Matches[0].Result)
	require.NotEmpty(t, out.Matches[0].EnrichmentError)
	require.NotContains(t, fmt.Sprint(out), "fake-private-upstream-error")
}
func TestDispatchConcurrentReplayCreatesOnce(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	var group sync.WaitGroup
	errors := make(chan error, 4)
	outputs := make(chan Response, 4)
	for i := 0; i < 4; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			out, err := f.service.Execute(f.Context, event(1))
			outputs <- out
			errors <- err
		}()
	}
	group.Wait()
	close(errors)
	close(outputs)
	for err := range errors {
		require.NoError(t, err)
	}
	var id int64
	for out := range outputs {
		require.Len(t, out.Matches, 1)
		if id == 0 {
			id = out.Matches[0].ChangeID
		}
		require.Equal(t, id, out.Matches[0].ChangeID)
	}
	require.EqualValues(t, 1, f.writes.Load())
}
func TestDispatchOrderContinueAndPermissionRevocation(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	r := f.rule
	r.ID = 0
	r.Name = "Later"
	r.Order = 2
	_, err := f.service.SaveRule(f.Context, 0, r)
	require.NoError(t, err)
	out, err := f.service.Preview(f.Context, event(1))
	require.NoError(t, err)
	require.Len(t, out.Matches, 1)
	r = f.rule
	r.ContinueMatching = true
	_, err = f.service.SaveRule(f.Context, r.ID, r)
	require.NoError(t, err)
	out, err = f.service.Preview(f.Context, event(1))
	require.NoError(t, err)
	require.Len(t, out.Matches, 2)
	require.NoError(t, f.DB.Model(&model.User{}).Where("username = ?", "admin").Update("status", "disabled").Error)
	_, err = f.service.Execute(f.Context, event(1))
	require.Error(t, err)
	require.Zero(t, f.writes.Load())
}
func TestDispatchDoesNotSendUnknownFields(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	req := event(1)
	req.Event["asset.owner"] = "forged"
	req.Event["secret.password"] = "fake-not-for-ticket"
	out, err := f.service.Preview(context.WithValue(f.Context, struct{}{}, "unused"), req)
	require.NoError(t, err)
	require.False(t, strings.Contains(fmt.Sprint(out), "fake-not-for-ticket"))
	require.NotContains(t, out.Matches[0].Ticket["description"], "forged")
}

func TestDispatchFailedRecordRemainsFailedOnReplay(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	req := event(1)
	// Explicit upstream rejection is replayed for the identical request key.
	f.ticketFailed.Store(true)
	first, err := f.service.Execute(f.Context, req)
	require.NoError(t, err)
	require.Equal(t, "failed", first.Matches[0].Result)
	writes := f.writes.Load()
	again, err := f.service.Execute(f.Context, req)
	require.NoError(t, err)
	require.Equal(t, "failed", again.Matches[0].Result)
	require.Equal(t, writes, f.writes.Load())
}
func TestDispatchOutstandingCreationPreventsSecondTicket(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	// A committed reservation whose remote result is not known must not cause
	// another distinct event to create a parallel ticket for the same key.
	require.NoError(t, f.DB.Create(&model.DispatchRecord{RuleID: f.rule.ID, DedupKey: "192.0.2.10", RequestKey: "fake-interrupted-key", DeviceID: f.rule.Target.DeviceIDs[0], Result: "pending", WindowStartedAt: f.now, CreatedAt: f.now, UpdatedAt: f.now}).Error)
	_, err := f.service.Execute(f.Context, event(2))
	require.Error(t, err)
	require.Zero(t, f.writes.Load())
}

func TestDispatchEnrichesSourceIPWithoutHostname(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	r := f.rule
	r.Kind = "event"
	r.Template.Title = "Source ${src_ip}"
	r.DedupKeyTemplate = "${src_ip}"
	_, err := f.service.SaveRule(f.Context, r.ID, r)
	require.NoError(t, err)
	out, err := f.service.Preview(f.Context, Request{Kind: "event", Event: map[string]any{"src_ip": "192.0.2.10", "host_name": ""}})
	require.NoError(t, err)
	require.Len(t, out.Matches, 1)
	require.Contains(t, out.Matches[0].Ticket["description"], "Synthetic Owner")
}

func TestReviewDispatchPreservesBatchApprovalGuard(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	settings := change.DefaultSettings()
	settings.BatchThreshold = 1
	require.NoError(t, f.changes.UpdateSettings(f.Context, settings))
	var first model.Device
	require.NoError(t, f.DB.First(&first, f.rule.Target.DeviceIDs[0]).Error)
	var config map[string]any
	require.NoError(t, json.Unmarshal([]byte(first.Config), &config))
	second, err := f.devices.Create(f.Context, device.WriteInput{Name: "second dispatch ITSM", PackageName: first.PackageName, PackageVersion: first.PackageVersion, Config: config, Secrets: map[string]any{"password": "fake-dispatch-password"}})
	require.NoError(t, err)
	r := f.rule
	r.Target.DeviceIDs = append(r.Target.DeviceIDs, second.ID)
	_, err = f.service.SaveRule(f.Context, r.ID, r)
	require.NoError(t, err)
	result, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Len(t, result.Matches, 2)
	t.Logf("dispatches=%+v external writes=%d", result.Matches, f.writes.Load())
	for _, match := range result.Matches {
		var c model.Change
		require.NoError(t, f.DB.First(&c, match.ChangeID).Error)
		require.Equal(t, "pending_approval", c.Status, "a 2-device dispatch exceeds batch threshold 1")
	}
	require.Zero(t, f.writes.Load())
}

func TestReviewDispatchIgnoresForeignChangeIdempotencyCollision(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	attacker := (&linkageFixture{Metadata: f.Metadata}).reviewer(t)
	attackerPrincipal, _ := rbac.PrincipalFromContext(attacker)
	var operator model.Role
	require.NoError(t, f.DB.Where("name = ?", "operator").First(&operator).Error)
	require.NoError(t, f.DB.Model(&model.RoleBinding{}).Where("user_id = ?", attackerPrincipal.UserID).Update("role_id", operator.ID).Error)
	victimPrincipal, _ := rbac.PrincipalFromContext(f.Context)
	matches, err := f.service.matchRules(f.Context, event(1))
	require.NoError(t, err)
	require.Len(t, matches, 1)
	normalized, err := normalizeEvent(event(1))
	require.NoError(t, err)
	key := "dispatch:" + requestHash(matches[0].rule, matches[0].match, victimPrincipal, hashValue(normalized))
	forged, err := f.changes.Create(attacker, change.Request{Capability: "ticket.create", Selector: matches[0].rule.Target, Input: map[string]any{"title": "Unrelated attacker ticket", "description": "Not the dispatched event", "priority": "p3", "type": "incident"}, Reason: "Unrelated operator request", IdempotencyKey: key})
	require.NoError(t, err)
	require.Equal(t, "succeeded", forged.Status)
	result, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Len(t, result.Matches, 1)
	t.Logf("attacker change=%d adopted=%d writes=%d", forged.ID, result.Matches[0].ChangeID, f.writes.Load())
	require.NotEqual(t, forged.ID, result.Matches[0].ChangeID, "dispatch must not adopt a different requester's change by public key alone")
}
