package dispatch

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/demo/firewall"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/servicenow"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

type linkageObserver interface {
	OnChange(context.Context, int64) error
	ReplayChanges(context.Context) error
}

type linkageFixture struct {
	testutil.Metadata
	s                 *Service
	c                 *change.Service
	d                 *device.Service
	fw                *firewall.Firewall
	source, ticket    int64
	mu                sync.Mutex
	writes            []map[string]string
	rejectComments    bool
	beforeTicketWrite func()
	beforeDeviceWrite func()
}

func newLinkageFixture(t *testing.T, m testutil.Metadata) *linkageFixture {
	t.Helper()
	f := &linkageFixture{Metadata: m}
	reg := registry.New(m.DB, m.Auth, true)
	_, err := reg.Import(m.Context, testutil.PackagePath(t))
	require.NoError(t, err)
	_, err = reg.Import(m.Context, filepath.Join(filepath.Dir(filepath.Dir(testutil.PackagePath(t))), "itsm", "servicenow-itsm"))
	require.NoError(t, err)
	key, err := secret.New(bytes.Repeat([]byte{7}, 32))
	require.NoError(t, err)
	exec := executor.New(executor.Options{})
	t.Cleanup(exec.Close)
	f.d = device.New(m.DB, m.Auth, reg, key, exec)
	f.fw = firewall.New(firewall.Options{Username: "demo", Password: "fake-firewall-password"})
	firewallServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.Method == http.MethodPost || r.Method == http.MethodDelete) && strings.HasPrefix(r.URL.Path, "/api/v1/blacklist") && f.beforeDeviceWrite != nil {
			f.beforeDeviceWrite()
		}
		f.fw.ServeHTTP(w, r)
	}))
	t.Cleanup(firewallServer.Close)
	source, err := f.d.Create(m.Context, device.WriteInput{Name: "approval target", PackageName: "demo-firewall", PackageVersion: testutil.PackageVersion(t), Labels: map[string]string{"zone": "source"}, Config: map[string]any{"base_url": firewallServer.URL, "username": "demo"}, Secrets: map[string]any{"password": "fake-firewall-password"}})
	require.NoError(t, err)
	f.source = source.ID
	handler := servicenow.New(1, "fake-ticket-password")
	ticketServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPatch {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "read request", 500)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			var fields map[string]string
			if json.Unmarshal(body, &fields) == nil {
				f.mu.Lock()
				f.writes = append(f.writes, fields)
				reject := f.rejectComments && r.Method == http.MethodPatch
				f.mu.Unlock()
				if reject {
					http.Error(w, "fake ticket outage", http.StatusServiceUnavailable)
					return
				}
			}
			if f.beforeTicketWrite != nil {
				f.beforeTicketWrite()
			}
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(ticketServer.Close)
	ticket, err := f.d.Create(m.Context, device.WriteInput{Name: "approval ITSM", PackageName: "servicenow-itsm", PackageVersion: "1.0.1", Labels: map[string]string{"zone": "ticket"}, Config: map[string]any{"base_url": ticketServer.URL, "username": "demo", "table": "change_request"}, Secrets: map[string]any{"password": "fake-ticket-password"}})
	require.NoError(t, err)
	f.ticket = ticket.ID
	f.c = change.New(m.DB, m.Auth, f.d, exec, change.Options{})
	f.s = New(m.DB, m.Auth, query.New(m.DB, m.Auth, f.d, exec, query.Options{}), f.c, Options{})
	observer, ok := any(f.s).(linkageObserver)
	require.True(t, ok, "dispatch must consume durable change timelines")
	f.c.SetApplyGuard(f.s.AuthorizeChange)
	f.c.SetLifecycleHook(observer.OnChange)
	f.c.SetLifecycleRecoveryHook(observer.ReplayChanges)
	rule := Rule{Name: "Approval changes", Enabled: true, Type: "change_approval", Kind: "event", Target: query.Selector{DeviceIDs: []int64{f.ticket}}, TicketType: "change", Template: Template{Title: "Approval: ${action}", Description: "${detail}", Priority: "p3"}, DedupKeyTemplate: "${object}", WindowSeconds: 3600, WindowLimit: 20, SuppressionSeconds: 3600}
	_, err = f.s.SaveRule(m.Context, 0, rule)
	require.NoError(t, err)
	return f
}

func (f *linkageFixture) request() change.Request {
	return change.Request{Capability: "network.block_ip", Selector: query.Selector{DeviceIDs: []int64{f.source}}, Input: map[string]any{"ip": "198.51.100.0/23"}, Reason: "investigate approved incident", TTL: "1h"}
}

func (f *linkageFixture) records(t *testing.T, id int64) []model.DispatchRecord {
	t.Helper()
	var rows []model.DispatchRecord
	require.NoError(t, f.DB.Where("source_change_id = ?", id).Order("id").Find(&rows).Error)
	return rows
}

func (f *linkageFixture) reviewer(t *testing.T) context.Context {
	t.Helper()
	hash, err := auth.HashPassword("fake-reviewer-password")
	require.NoError(t, err)
	u := model.User{Username: "linkage-reviewer", PasswordHash: hash}
	require.NoError(t, f.DB.Create(&u).Error)
	var role model.Role
	require.NoError(t, f.DB.Where("name = ?", "admin").First(&role).Error)
	require.NoError(t, f.DB.Create(&model.RoleBinding{UserID: u.ID, RoleID: role.ID}).Error)
	login, err := f.Auth.Login(context.Background(), u.Username, "fake-reviewer-password")
	require.NoError(t, err)
	p, err := f.Auth.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	return rbac.WithPrincipal(context.Background(), p)
}

func TestApprovalLinkageCreatesOneTicketAndAppendsOrderedLifecycleComments(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	settings := change.DefaultSettings()
	settings.AllowSelfApproval = true
	require.NoError(t, f.c.UpdateSettings(f.Context, settings))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	require.Equal(t, "pending_approval", c.Status)
	rows := f.records(t, c.ID)
	require.Len(t, rows, 1)
	require.Equal(t, "created", rows[0].Result)
	require.NotEmpty(t, rows[0].TicketID)
	c, err = f.c.Decide(f.Context, c.ID, "approve", "reviewed planned scope")
	require.NoError(t, err)
	require.Equal(t, "succeeded", c.Status)
	c, err = f.c.Rollback(f.Context, c.ID, "restore approved scope", false)
	require.NoError(t, err)
	require.Equal(t, "rolled_back", c.Status)
	rows = f.records(t, c.ID)
	require.Len(t, rows, 4)
	for i, status := range []string{"pending_approval", "approved", "succeeded", "rolled_back"} {
		require.Equal(t, status, rows[i].EventStatus)
		require.Equal(t, rows[0].TicketID, rows[i].TicketID)
	}
	f.mu.Lock()
	wire := metastore.JSON(f.writes)
	count := len(f.writes)
	f.mu.Unlock()
	require.Contains(t, wire, "network.block_ip")
	require.Contains(t, wire, "approval target")
	require.Contains(t, wire, "investigate approved incident")
	require.NotContains(t, wire, "fake-firewall-password")
	require.NotContains(t, wire, "fake-ticket-password")
	require.Equal(t, 4, count)
	restart := New(f.DB, f.Auth, nil, f.c, Options{})
	observer := any(restart).(linkageObserver)
	require.NoError(t, observer.ReplayChanges(context.Background()))
	require.Len(t, f.records(t, c.ID), 4)
	f.mu.Lock()
	require.Len(t, f.writes, 4)
	f.mu.Unlock()
}

func TestApprovalLinkageRejectAndTicketRecursionGuard(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	settings := change.DefaultSettings()
	settings.AllowSelfApproval = true
	require.NoError(t, f.c.UpdateSettings(f.Context, settings))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	c, err = f.c.Decide(f.Context, c.ID, "reject", "investigation requires no change")
	require.NoError(t, err)
	rows := f.records(t, c.ID)
	require.Len(t, rows, 2)
	require.Equal(t, "rejected", rows[1].EventStatus)
	var ticketChange model.Change
	require.NoError(t, f.DB.First(&ticketChange, rows[0].ChangeID).Error)
	require.NoError(t, f.DB.Model(&ticketChange).Updates(map[string]any{"risk": "L2", "status": "pending_approval", "timeline": `[{"status":"pending_approval"}]`}).Error)
	require.NoError(t, any(f.s).(linkageObserver).OnChange(f.Context, ticketChange.ID))
	var count int64
	require.NoError(t, f.DB.Model(&model.DispatchRecord{}).Where("source_change_id = ?", ticketChange.ID).Count(&count).Error)
	require.Zero(t, count)
}

func TestApprovalLinkageUsesCurrentUserAfterSessionRevocation(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	principal, _ := rbac.PrincipalFromContext(f.Context)
	reviewer := f.reviewer(t)
	require.NoError(t, f.DB.Model(&model.Session{}).Where("id = ?", principal.SessionID).Update("revoked_at", f.s.now()).Error)
	c, err = f.c.Decide(reviewer, c.ID, "approve", "reviewed original request")
	require.NoError(t, err)
	require.Equal(t, "succeeded", c.Status)
	require.NoError(t, any(f.s).(linkageObserver).OnChange(context.Background(), c.ID))
	_, err = f.c.Rollback(reviewer, c.ID, "restore after session revocation", false)
	require.NoError(t, err)
	require.Len(t, f.records(t, c.ID), 4)
}

func TestPostgresApprovalLinkageLifecycle(t *testing.T) {
	f := newLinkageFixture(t, testutil.Postgres(t))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	c, err = f.c.Decide(f.reviewer(t), c.ID, "approve", "reviewed PostgreSQL change")
	require.NoError(t, err)
	require.Equal(t, "succeeded", c.Status)
	_, err = f.c.Rollback(f.Context, c.ID, "restore PostgreSQL change", false)
	require.NoError(t, err)
	rows := f.records(t, c.ID)
	require.Len(t, rows, 4)
	for i, status := range []string{"pending_approval", "approved", "succeeded", "rolled_back"} {
		require.Equal(t, status, rows[i].EventStatus)
		require.Equal(t, rows[0].TicketID, rows[i].TicketID)
	}
}

func TestApprovalLinkageFailurePartialFailureAndRollbackRetry(t *testing.T) {
	for _, outcome := range []string{"failed", "partially_failed", "rollback_failed"} {
		t.Run(outcome, func(t *testing.T) {
			f := newLinkageFixture(t, testutil.Setup(t))
			request := f.request()
			if outcome == "failed" {
				f.fw.SetFaults(firewall.Faults{HideWrites: true})
			}
			if outcome == "partially_failed" {
				request.Selector.DeviceIDs = append(request.Selector.DeviceIDs, f.faultyDevice(t))
			}
			c, err := f.c.Create(f.Context, request)
			require.NoError(t, err)
			c, err = f.c.Decide(f.reviewer(t), c.ID, "approve", "reviewed failure handling")
			require.NoError(t, err)
			if outcome == "rollback_failed" {
				f.fw.SetFaults(firewall.Faults{FailRollback: true})
				c, err = f.c.Rollback(f.Context, c.ID, "restore before retry", false)
				require.NoError(t, err)
			}
			require.Equal(t, outcome, c.Status)
			rows := f.records(t, c.ID)
			require.Equal(t, outcome, rows[len(rows)-1].EventStatus)
			require.Equal(t, "commented", rows[len(rows)-1].Result)
			if outcome == "rollback_failed" {
				f.fw.SetFaults(firewall.Faults{})
				_, err = f.c.Rollback(f.Context, c.ID, "retry failed restore", true)
				require.NoError(t, err)
				rows = f.records(t, c.ID)
				require.Equal(t, "rolled_back", rows[len(rows)-1].EventStatus)
			}
		})
	}
}

func (f *linkageFixture) faultyDevice(t *testing.T) int64 {
	t.Helper()
	server := httptest.NewServer(firewall.New(firewall.Options{Username: "demo", Password: "fake-firewall-password", Faults: firewall.Faults{Down: true}}))
	t.Cleanup(server.Close)
	d, err := f.d.Create(f.Context, device.WriteInput{Name: "unavailable target", PackageName: "demo-firewall", PackageVersion: testutil.PackageVersion(t), Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secrets: map[string]any{"password": "fake-firewall-password"}})
	require.NoError(t, err)
	return d.ID
}

func TestApprovalLinkageRechecksSourceAndTicketScope(t *testing.T) {
	for _, allowed := range []string{"source", "ticket"} {
		t.Run(allowed, func(t *testing.T) {
			f := newLinkageFixture(t, testutil.Setup(t))
			c, err := f.c.Create(f.Context, f.request())
			require.NoError(t, err)
			principal, _ := rbac.PrincipalFromContext(f.Context)
			scope := metastore.JSON(rbac.Selector{Labels: map[string][]string{"zone": {allowed}}})
			require.NoError(t, f.DB.Model(&model.RoleBinding{}).Where("user_id = ?", principal.UserID).Update("scope", scope).Error)
			c, err = f.c.Decide(f.reviewer(t), c.ID, "approve", "reviewed scope change")
			require.NoError(t, err)
			require.Equal(t, "succeeded", c.Status)
			require.Error(t, f.s.OnChange(context.Background(), c.ID))
			rows := f.records(t, c.ID)
			require.Len(t, rows, 2)
			require.Equal(t, "blocked", rows[1].Result)
			require.Equal(t, "SF_SCOPE_DENIED", rows[1].FailureCode)
		})
	}
}

func TestApprovalSummaryNeverSerializesInputSnapshotsOrExpressions(t *testing.T) {
	row := model.Change{ID: 7, Capability: "network.block_ip", RequesterName: "analyst", Reason: "authorized investigation", Input: `{"password":"fake-input-secret"}`}
	plan := []change.PlanTarget{{DeviceID: 9, DeviceName: "boundary firewall", Risk: "L2", Before: map[string]any{"password": "fake-before-secret"}, Steps: []map[string]any{{"id": "step", "input": "fake-step-secret", "skipIf": "secret.password == 'fake-expression-secret'"}}, RollbackSteps: []map[string]any{{"input": "fake-rollback-secret"}}}}
	event := approvalEvent(row, plan)
	text := metastore.JSON(event)
	require.Contains(t, text, "authorized investigation")
	require.Contains(t, text, "boundary firewall")
	require.Contains(t, text, "执行步骤：1；回滚步骤：1")
	for _, secret := range []string{"fake-input-secret", "fake-before-secret", "fake-step-secret", "fake-expression-secret", "fake-rollback-secret", "secret.password"} {
		require.NotContains(t, text, secret)
	}
}

func TestApprovalLinkageRecoversMissedCallbacksAndConcurrentReplay(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	f.c.SetLifecycleHook(nil)
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	_, err = f.c.Decide(f.reviewer(t), c.ID, "approve", "reviewed while observer offline")
	require.NoError(t, err)
	_, err = f.c.Rollback(f.Context, c.ID, "restore while observer offline", false)
	require.NoError(t, err)
	require.Empty(t, f.records(t, c.ID))
	require.NoError(t, f.c.RunOnce(context.Background()))
	rows := f.records(t, c.ID)
	require.Len(t, rows, 4)
	for i, status := range []string{"pending_approval", "approved", "succeeded", "rolled_back"} {
		require.Equal(t, status, rows[i].EventStatus)
	}
	errors := make(chan error, 4)
	for range 4 {
		go func() { errors <- f.s.OnChange(context.Background(), c.ID) }()
	}
	for range 4 {
		require.NoError(t, <-errors)
	}
	require.Len(t, f.records(t, c.ID), 4)
	f.mu.Lock()
	require.Len(t, f.writes, 4)
	f.mu.Unlock()
}

func TestApprovalLinkagePreservesTokenScopeAndRevocation(t *testing.T) {
	for _, limited := range []bool{false, true} {
		t.Run(map[bool]string{false: "revoked token", true: "source-only token"}[limited], func(t *testing.T) {
			f := newLinkageFixture(t, testutil.Setup(t))
			input := auth.CreateTokenInput{Name: "approval automation", Scopes: []string{rbac.ChangeCreate, rbac.DispatchExecute}}
			if limited {
				input.Selector = `{"labels":{"zone":["source"]}}`
			}
			token, err := f.Auth.CreateToken(f.Context, input)
			require.NoError(t, err)
			principal, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
			require.NoError(t, err)
			c, err := f.c.Create(rbac.WithPrincipal(context.Background(), principal), f.request())
			require.NoError(t, err)
			if !limited {
				rows := f.records(t, c.ID)
				require.Len(t, rows, 1)
				require.Equal(t, rbac.KindToken, rows[0].ActorKind)
				require.Equal(t, token.Token.ID, rows[0].ActorID)
				require.NoError(t, f.Auth.RevokeToken(f.Context, token.Token.ID, false))
			}
			_, err = f.c.Decide(f.reviewer(t), c.ID, "approve", "reviewed automation request")
			require.NoError(t, err)
			require.Error(t, f.s.OnChange(context.Background(), c.ID))
			want := 2
			if limited {
				want = 1
			}
			require.Len(t, f.records(t, c.ID), want)
		})
	}
}

func TestApprovalLinkageFailedCommentStopsLaterStatusesAndExternalRetries(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	f.mu.Lock()
	f.rejectComments = true
	f.mu.Unlock()
	c, err = f.c.Decide(f.reviewer(t), c.ID, "approve", "reviewed before ticket outage")
	require.NoError(t, err)
	require.Equal(t, "succeeded", c.Status)
	rows := f.records(t, c.ID)
	require.Len(t, rows, 2)
	require.Equal(t, "approved", rows[1].EventStatus)
	require.Equal(t, "failed", rows[1].Result)
	f.mu.Lock()
	before := len(f.writes)
	f.rejectComments = false
	f.mu.Unlock()
	require.Error(t, f.s.ReplayChanges(context.Background()))
	require.Len(t, f.records(t, c.ID), 2)
	f.mu.Lock()
	require.Len(t, f.writes, before, "uncertain or failed comment writes require review, never automatic replay")
	f.mu.Unlock()
}

func TestApprovalLinkageSettledSourcesDoNotRequireExpiredCredentials(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	reviewer := f.reviewer(t)
	_, err = f.c.Decide(reviewer, c.ID, "approve", "reviewed completed delivery")
	require.NoError(t, err)
	principal, _ := rbac.PrincipalFromContext(f.Context)
	require.NoError(t, f.DB.Model(&model.Session{}).Where("id = ?", principal.SessionID).Update("revoked_at", f.s.now()).Error)
	require.NoError(t, f.s.ReplayChanges(context.Background()), "settled timelines have no new authorized action to perform")
	_, err = f.c.Rollback(reviewer, c.ID, "restore after original session expires", false)
	require.NoError(t, err)
	require.NoError(t, f.s.OnChange(context.Background(), c.ID), "new events recheck the current user, not an expired session")
	require.Len(t, f.records(t, c.ID), 4)
}

func TestApprovalLinkageWithoutRulesDoesNotRequireDispatchPermissions(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	require.NoError(t, f.DB.Where("rule_type = ?", "change_approval").Delete(&model.DispatchRule{}).Error)
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	principal, _ := rbac.PrincipalFromContext(f.Context)
	require.NoError(t, f.DB.Model(&model.Session{}).Where("id = ?", principal.SessionID).Update("revoked_at", f.s.now()).Error)
	require.NoError(t, f.s.ReplayChanges(context.Background()))
	require.Empty(t, f.records(t, c.ID))
}

func TestApprovalRulesRequireEventKind(t *testing.T) {
	rule := testRule()
	rule.Type, rule.TicketType = "change_approval", "change"
	require.Error(t, ValidateRule(rule), "approval events have event fields, never alert fields")
}

func TestApprovalRuleEnrichmentIsLocalToEachRuleAndFailureIsNonblocking(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	rule := f.rule
	rule.Type, rule.Kind, rule.TicketType = "change_approval", "event", "change"
	rule.Template = Template{Title: "Approval ${action}", Description: "Owner ${asset.owner}", Priority: "p3"}
	rule.DedupKeyTemplate = "${object}"
	rule.Filter = filter.Node{Field: "asset.owner", Op: "exists"}
	event := map[string]any{"action": "network.block_ip", "object": "7", "detail": "Safe planned metadata", "host_ip": "192.0.2.10"}
	links, err := f.service.matchApprovalRule(f.Context, model.Change{ID: 7}, rule, event)
	require.NoError(t, err)
	require.Len(t, links, 1)
	require.Contains(t, links[0].match.Ticket["description"], "Synthetic Owner")
	require.Empty(t, links[0].match.EnrichmentError)
	require.NotContains(t, event, "asset.owner")
	f.cmdbFailed.Store(true)
	rule.Filter = filter.Node{}
	links, err = f.service.matchApprovalRule(f.Context, model.Change{ID: 7}, rule, event)
	require.NoError(t, err)
	require.Len(t, links, 1)
	require.NotEmpty(t, links[0].match.EnrichmentError)
	delete(event, "host_ip")
	links, err = f.service.matchApprovalRule(f.Context, model.Change{ID: 7}, rule, event)
	require.NoError(t, err)
	require.Len(t, links, 1)
	require.Empty(t, links[0].match.EnrichmentError, "events without an asset identity need no lookup")
	require.Zero(t, f.writes.Load())
}
