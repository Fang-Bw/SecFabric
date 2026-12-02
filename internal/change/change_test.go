package change_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/demo/firewall"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

type fixture struct {
	testutil.Metadata
	s       *change.Service
	devices *device.Service
	exec    *executor.Executor
	fw      *firewall.Firewall
	id      int64
	now     time.Time
}

func setup(t *testing.T, m testutil.Metadata) *fixture {
	t.Helper()
	f := &fixture{Metadata: m, now: time.Now().UTC()}
	reg := registry.New(f.DB, f.Auth, true)
	_, err := reg.Import(f.Context, testutil.PackagePath(t))
	require.NoError(t, err)
	key, err := secret.New(bytes.Repeat([]byte{9}, 32))
	require.NoError(t, err)
	f.exec = executor.New(executor.Options{})
	t.Cleanup(f.exec.Close)
	f.devices = device.New(f.DB, f.Auth, reg, key, f.exec)
	f.fw = firewall.New(firewall.Options{Username: "demo", Password: "fake-device-password"})
	server := httptest.NewServer(f.fw)
	t.Cleanup(server.Close)
	d, err := f.devices.Create(f.Context, device.WriteInput{Name: "governed", PackageName: "demo-firewall", PackageVersion: testutil.PackageVersion(t), Labels: map[string]string{"zone": "boundary"}, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secrets: map[string]any{"password": "fake-device-password"}})
	require.NoError(t, err)
	f.id = d.ID
	f.s = change.New(f.DB, f.Auth, f.devices, f.exec, change.Options{Now: func() time.Time { return f.now }})
	return f
}
func (f *fixture) request(ip string) change.Request {
	return change.Request{Capability: "network.block_ip", Selector: query.Selector{DeviceIDs: []int64{f.id}}, Input: map[string]any{"ip": ip}, Reason: "test incident", TTL: "1h"}
}
func (f *fixture) exists(t *testing.T, ip string) bool {
	r, e := f.devices.Invoke(f.Context, f.id, "blocklist.get", map[string]any{"ip": ip})
	require.NoError(t, e)
	return r.Data.(map[string]any)["exists"].(bool)
}
func TestL1TTLRestoresPersistedContext(t *testing.T) { exerciseTTL(t, testutil.Setup(t)) }
func TestPostgresGovernedChangeAndTTL(t *testing.T)  { exerciseTTL(t, testutil.Postgres(t)) }
func exerciseTTL(t *testing.T, m testutil.Metadata) {
	f := setup(t, m)
	r := f.request("192.0.2.88")
	preview := r
	preview.DryRun = true
	plan, e := f.s.Create(f.Context, preview)
	require.NoError(t, e)
	require.Zero(t, plan.ID)
	require.False(t, f.exists(t, "192.0.2.88"))
	created, e := f.s.Create(f.Context, r)
	require.NoError(t, e)
	require.Equal(t, "succeeded", created.Status)
	require.True(t, f.exists(t, "192.0.2.88"))
	duplicate, e := f.s.Create(f.Context, r)
	require.NoError(t, e)
	require.Equal(t, created.ID, duplicate.ID)
	require.True(t, duplicate.Idempotent)
	// A distinct normalized input must create a new change while the first is
	// still succeeded and inside the 24-hour idempotency window.
	different, e := f.s.Create(f.Context, f.request("192.0.2.89"))
	require.NoError(t, e)
	require.NotEqual(t, created.ID, different.ID)
	require.False(t, different.Idempotent)
	require.True(t, f.exists(t, "192.0.2.89"))
	// New service instance has no process-local apply results.
	f.now = f.now.Add(2 * time.Hour)
	restart := change.New(f.DB, f.Auth, f.devices, f.exec, change.Options{Now: func() time.Time { return f.now }})
	require.NoError(t, restart.RunOnce(context.Background()))
	got, e := restart.Get(f.Context, created.ID)
	require.NoError(t, e)
	require.Equal(t, "rolled_back", got.Status)
	require.False(t, f.exists(t, "192.0.2.88"))
	require.False(t, f.exists(t, "192.0.2.89"))
	row, e := f.devices.Row(f.Context, f.id, rbac.DeviceRead)
	require.NoError(t, e)
	d, e := f.devices.Execution(f.Context, row)
	require.NoError(t, e)
	_, e = f.exec.Invoke(f.Context, d, "blocklist.add", map[string]any{"ip": "192.0.2.99", "comment": "existing"})
	require.NoError(t, e)
	prior, e := f.s.Create(f.Context, f.request("192.0.2.99"))
	require.NoError(t, e)
	_, e = f.s.Rollback(f.Context, prior.ID, "restore test", false)
	require.NoError(t, e)
	require.True(t, f.exists(t, "192.0.2.99"))
}
func other(t *testing.T, f *fixture, scope *string) context.Context {
	hash, e := auth.HashPassword("fake-reviewer-password")
	require.NoError(t, e)
	u := model.User{Username: "reviewer", PasswordHash: hash}
	require.NoError(t, f.DB.Create(&u).Error)
	var role model.Role
	require.NoError(t, f.DB.Where("name = ?", "admin").First(&role).Error)
	require.NoError(t, f.DB.Create(&model.RoleBinding{UserID: u.ID, RoleID: role.ID, Scope: scope}).Error)
	login, e := f.Auth.Login(context.Background(), u.Username, "fake-reviewer-password")
	require.NoError(t, e)
	p, e := f.Auth.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, e)
	return rbac.WithPrincipal(context.Background(), p)
}
func TestL2SeparationApprovalScopeAndRejection(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	settings := change.DefaultSettings()
	settings.BatchThreshold = 1
	settings.ApprovalsRequired = 1
	require.NoError(t, f.s.UpdateSettings(f.Context, settings))
	// Force dictionary-independent L2 by a threshold of one with two devices.
	var row model.Device
	require.NoError(t, f.DB.First(&row, f.id).Error)
	second, e := f.devices.Create(f.Context, device.WriteInput{Name: "second", PackageName: row.PackageName, PackageVersion: row.PackageVersion, Config: map[string]any{"base_url": decodeConfig(row.Config), "username": "demo"}, Secrets: map[string]any{"password": "fake-device-password"}})
	require.NoError(t, e)
	row.ID = second.ID
	r := f.request("192.0.2.77")
	r.Selector.DeviceIDs = append(r.Selector.DeviceIDs, row.ID)
	c, e := f.s.Create(f.Context, r)
	require.NoError(t, e)
	require.Equal(t, "pending_approval", c.Status)
	_, e = f.s.Decide(f.Context, c.ID, "approve", "reviewed")
	require.Error(t, e)
	require.False(t, f.exists(t, "192.0.2.77"))
	ctx := other(t, f, nil)
	c, e = f.s.Decide(ctx, c.ID, "approve", "reviewed independently")
	require.NoError(t, e)
	require.Equal(t, "succeeded", c.Status)
	r.Input["ip"] = "192.0.2.78"
	c, e = f.s.Create(f.Context, r)
	require.NoError(t, e)
	c, e = f.s.Decide(ctx, c.ID, "reject", "not needed")
	require.NoError(t, e)
	require.Equal(t, "rejected", c.Status)
	require.False(t, f.exists(t, "192.0.2.78"))
}
func TestGuardsCannotBeBypassedBelowAPI(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	for _, p := range []change.ProtectedInput{{Kind: "ip", Value: "192.0.2.8", Reason: "DNS resolver"}, {Kind: "cidr", Value: "198.51.100.0/24", Reason: "core network"}, {Kind: "domain", Value: "example.com", Reason: "core domain"}} {
		_, e := f.s.SaveProtected(f.Context, 0, p)
		require.NoError(t, e)
	}
	for _, test := range []struct{ ip, code string }{{"192.0.2.8", "SF_GUARD_PROTECTED"}, {"198.51.100.8", "SF_GUARD_PROTECTED"}, {"0.0.0.0/0", "SF_GUARD_TARGET_BROAD"}, {"127.0.0.1", "SF_GUARD_TARGET"}, {"224.0.0.1", "SF_GUARD_TARGET"}, {"169.254.1.1", "SF_GUARD_TARGET"}, {"::", "SF_GUARD_TARGET"}, {"10.0.0.1", "SF_GUARD_TARGET"}} {
		_, e := f.s.Create(f.Context, f.request(test.ip))
		var safe *auth.Error
		require.ErrorAs(t, e, &safe)
		require.Equal(t, test.code, safe.Code)
	}
	r := f.request("10.0.0.1")
	r.AllowInternal = true
	c, e := f.s.Create(f.Context, r)
	require.NoError(t, e)
	require.Equal(t, "succeeded", c.Status)
	r = f.request("192.0.2.100")
	r.Reason = " x "
	_, e = f.s.Create(f.Context, r)
	require.Error(t, e)
	r.Reason = "valid reason"
	r.TTL = "721h"
	_, e = f.s.Create(f.Context, r)
	require.Error(t, e)
	r.TTL = "1h"
	_, e = f.s.Create(context.Background(), r)
	require.Error(t, e)
}

func decodeConfig(raw string) string {
	var v map[string]any
	_ = json.Unmarshal([]byte(raw), &v)
	return v["base_url"].(string)
}
func TestVerifyFailureRollbackDriftRetryAndPartialFailure(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	f.fw.SetFaults(firewall.Faults{HideWrites: true})
	c, e := f.s.Create(f.Context, f.request("192.0.2.30"))
	require.NoError(t, e)
	require.Equal(t, "failed", c.Status)
	require.Equal(t, "SF_VERIFY_FAILED", c.Targets[0].ErrorCode)
	require.False(t, c.Drift)
	f.fw.SetFaults(firewall.Faults{})
	require.False(t, f.exists(t, "192.0.2.30"))
	c, e = f.s.Create(f.Context, f.request("192.0.2.31"))
	require.NoError(t, e)
	require.Equal(t, "succeeded", c.Status)
	f.fw.SetFaults(firewall.Faults{FailRollback: true})
	c, e = f.s.Rollback(f.Context, c.ID, "restore baseline", false)
	require.NoError(t, e)
	require.Equal(t, "rollback_failed", c.Status)
	require.True(t, c.Drift)
	f.fw.SetFaults(firewall.Faults{})
	c, e = f.s.Rollback(f.Context, c.ID, "retry restore", true)
	require.NoError(t, e)
	require.Equal(t, "rolled_back", c.Status)
	require.False(t, c.Drift)
	require.False(t, f.exists(t, "192.0.2.31"))
	// Two healthy simulators and one unreachable simulator, all metadata unknown.
	fw := firewall.New(firewall.Options{Username: "demo", Password: "fake-device-password", Faults: firewall.Faults{Down: true}})
	server := httptest.NewServer(fw)
	defer server.Close()
	d, e := f.devices.Create(f.Context, device.WriteInput{Name: "faulty", PackageName: "demo-firewall", PackageVersion: testutil.PackageVersion(t), Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secrets: map[string]any{"password": "fake-device-password"}})
	require.NoError(t, e)
	r := f.request("192.0.2.32")
	r.Selector.DeviceIDs = append(r.Selector.DeviceIDs, d.ID)
	healthyServer := httptest.NewServer(firewall.New(firewall.Options{Username: "demo", Password: "fake-device-password"}))
	defer healthyServer.Close()
	healthy, e := f.devices.Create(f.Context, device.WriteInput{Name: "healthy-third", PackageName: "demo-firewall", PackageVersion: testutil.PackageVersion(t), Config: map[string]any{"base_url": healthyServer.URL, "username": "demo"}, Secrets: map[string]any{"password": "fake-device-password"}})
	require.NoError(t, e)
	r.Selector.DeviceIDs = append(r.Selector.DeviceIDs, healthy.ID)
	c, e = f.s.Create(f.Context, r)
	require.NoError(t, e)
	require.Equal(t, "partially_failed", c.Status)
	require.Len(t, c.Targets, 3)
	require.Equal(t, "succeeded", c.Targets[0].Status)
	require.Equal(t, "succeeded", c.Targets[2].Status)
	require.Equal(t, "SF_UPSTREAM_HTTP", c.Targets[1].ErrorCode)
}
func TestApprovalRequiresEntireScopeAndRateIsDurable(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	settings := change.DefaultSettings()
	settings.RateLimit = 1
	require.NoError(t, f.s.UpdateSettings(f.Context, settings))
	_, e := f.s.Create(f.Context, f.request("192.0.2.20"))
	require.NoError(t, e)
	_, e = f.s.Create(f.Context, f.request("192.0.2.21"))
	var safe *auth.Error
	require.ErrorAs(t, e, &safe)
	require.Equal(t, "SF_GUARD_RATE", safe.Code)
	// Direct service invocation must rebuild the caller from persisted permissions.
	scope := `{"labels":{"zone":["elsewhere"]}}`
	ctx := other(t, f, &scope)
	r := f.request("192.0.2.22")
	_, e = f.s.Create(ctx, r)
	require.ErrorAs(t, e, &safe)
	require.Equal(t, "SF_SCOPE_DENIED", safe.Code)
	c, e := f.s.Get(f.Context, 1)
	require.NoError(t, e)
	require.NoError(t, f.DB.Model(&model.Change{}).Where("id = ?", c.ID).Update("status", "pending_approval").Error)
	_, e = f.s.Decide(ctx, c.ID, "approve", "reviewed")
	require.Error(t, e)
	pending, e := f.s.Approvals(ctx, "pending")
	require.NoError(t, e)
	require.Empty(t, pending)
}

func TestSchemaDefaultsCannotBypassTargetGuards(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	path := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 2.0.0"), 1)
		files["capabilities.yaml"] = append(files["capabilities.yaml"], []byte(`
  - capability: x-secfabric.default_target
    steps: [{id: add, operation: blocklist.add, input: {ip: '${cap.ip}'}}]
    output: {applied: true}
definitions:
  - id: x-secfabric.default_target
    title: {en: Default target, zh: 默认目标}
    kind: mutation
    risk: L1
    input: {type: object, properties: {ip: {type: string, default: '224.0.0.10', x-sf-target: ip}, reason: {type: string}}}
    output: {type: object}
`)...)
	})
	reg := registry.New(f.DB, f.Auth, true)
	_, e := reg.Import(f.Context, path)
	require.NoError(t, e)
	_, e = f.devices.Switch(f.Context, f.id, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "2.0.0"})
	require.NoError(t, e)
	r := f.request("")
	r.Capability = "x-secfabric.default_target"
	r.Input = map[string]any{}
	r.TTL = ""
	_, e = f.s.Create(f.Context, r)
	var safe *auth.Error
	require.ErrorAs(t, e, &safe)
	require.Equal(t, "SF_GUARD_TARGET", safe.Code)
}
func TestProtectionAddedDuringApprovalBlocksExecution(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	c, e := f.s.Create(f.Context, f.request("192.0.2.60"))
	require.NoError(t, e)
	// Simulate an already approved but not yet dispatched persistent change.
	require.NoError(t, f.DB.Model(&model.Change{}).Where("id = ?", c.ID).Updates(map[string]any{"status": "approved"}).Error)
	_, e = f.s.SaveProtected(f.Context, 0, change.ProtectedInput{Kind: "ip", Value: "192.0.2.60", Reason: "newly protected"})
	require.NoError(t, e)
	require.NoError(t, f.s.RunOnce(context.Background()))
	c, e = f.s.Get(f.Context, c.ID)
	require.NoError(t, e)
	require.Equal(t, "failed", c.Status)
	require.Equal(t, "SF_GUARD_PROTECTED", c.Error)
}

func TestApprovalEligibilityChangesWithSettingAndPriorVote(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	c, e := f.s.Create(f.Context, f.request("192.0.2.61"))
	require.NoError(t, e)
	require.NoError(t, f.DB.Model(&model.Change{}).Where("id = ?", c.ID).Updates(map[string]any{"status": "pending_approval", "approvals_required": 2}).Error)
	c, e = f.s.Get(f.Context, c.ID)
	require.NoError(t, e)
	require.False(t, c.CanApprove)
	settings := change.DefaultSettings()
	settings.AllowSelfApproval = true
	require.NoError(t, f.s.UpdateSettings(f.Context, settings))
	c, e = f.s.Get(f.Context, c.ID)
	require.NoError(t, e)
	require.True(t, c.CanApprove)
	c, e = f.s.Decide(f.Context, c.ID, "approve", "exception explicitly reviewed")
	require.NoError(t, e)
	require.Equal(t, "pending_approval", c.Status)
	require.False(t, c.CanApprove)
	_, e = f.s.Decide(f.Context, c.ID, "approve", "second vote")
	require.Error(t, e)
	pending, e := f.s.Approvals(f.Context, "pending")
	require.NoError(t, e)
	require.Empty(t, pending)
	ctx := other(t, f, nil)
	c, e = f.s.Get(ctx, c.ID)
	require.NoError(t, e)
	require.True(t, c.CanApprove)
	c, e = f.s.Decide(ctx, c.ID, "approve", "independently reviewed")
	require.NoError(t, e)
	require.Equal(t, "succeeded", c.Status)
	var events []string
	require.NoError(t, f.DB.Model(&model.AuditLog{}).Pluck("action", &events).Error)
	require.Contains(t, events, "change.self_approved")
}

func TestAutomaticRollbackFailureCanBeRetried(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	f.fw.SetFaults(firewall.Faults{HideWrites: true, FailRollback: true})
	c, err := f.s.Create(f.Context, f.request("192.0.2.62"))
	require.NoError(t, err)
	require.Equal(t, "rollback_failed", c.Status)
	require.True(t, c.Drift)
	f.fw.SetFaults(firewall.Faults{})
	c, err = f.s.Rollback(f.Context, c.ID, "retry failed compensation", true)
	require.NoError(t, err)
	require.Equal(t, "rolled_back", c.Status)
	require.False(t, c.Drift)
	require.False(t, f.exists(t, "192.0.2.62"))
}

func TestExcludedPlanDevicesCannotLeakAcrossScopes(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	var row model.Device
	require.NoError(t, f.DB.First(&row, f.id).Error)
	down, err := f.devices.Create(f.Context, device.WriteInput{Name: "restricted-down", PackageName: row.PackageName, PackageVersion: row.PackageVersion, Labels: map[string]string{"zone": "restricted"}, Config: map[string]any{"base_url": decodeConfig(row.Config), "username": "demo"}, Secrets: map[string]any{"password": "fake-device-password"}})
	require.NoError(t, err)
	require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", down.ID).Update("health_status", "down").Error)
	r := f.request("192.0.2.63")
	r.Selector.DeviceIDs = append(r.Selector.DeviceIDs, down.ID)
	c, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Len(t, c.Targets, 1)
	require.Equal(t, "health_down", c.Plan[1].Excluded)
	scope := `{"labels":{"zone":["boundary"]}}`
	ctx := other(t, f, &scope)
	_, err = f.s.Get(ctx, c.ID)
	require.Error(t, err)
}

func TestDomainOverlapPrivatePermissionAndLifecycleAudit(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	_, err := f.s.SaveProtected(f.Context, 0, change.ProtectedInput{Kind: "domain", Value: "Example.com.", Reason: "critical identity"})
	require.NoError(t, err)
	r := f.request("")
	r.Capability = "network.block_domain"
	r.Input = map[string]any{"domain": "Login.EXAMPLE.com."}
	_, err = f.s.Create(f.Context, r)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_GUARD_PROTECTED", safe.Code)
	_, err = f.s.SaveProtected(f.Context, 0, change.ProtectedInput{Kind: "ip", Value: "192.0.2.8", Reason: "critical resolver"})
	require.NoError(t, err)
	_, err = f.s.Create(f.Context, f.request("192.0.2.0/24"))
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_GUARD_PROTECTED", safe.Code)
	ctx := other(t, f, nil)
	var u model.User
	var role model.Role
	require.NoError(t, f.DB.Where("username = ?", "reviewer").First(&u).Error)
	require.NoError(t, f.DB.Where("name = ?", "operator").First(&role).Error)
	require.NoError(t, f.DB.Model(&model.RoleBinding{}).Where("user_id = ?", u.ID).Update("role_id", role.ID).Error)
	r = f.request("10.0.0.2")
	r.AllowInternal = true
	_, err = f.s.Create(ctx, r)
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_GUARD_TARGET", safe.Code)
	c, err := f.s.Create(f.Context, f.request("192.0.2.65"))
	require.NoError(t, err)
	_, err = f.s.Rollback(f.Context, c.ID, "restore baseline", false)
	require.NoError(t, err)
	var events []string
	require.NoError(t, f.DB.Model(&model.AuditLog{}).Pluck("action", &events).Error)
	for _, event := range []string{"change.guard_rejected", "change.created", "change.prechecked", "change.planned", "change.approved", "change.applying", "change.verifying", "change.succeeded", "change.rolling_back", "change.rolled_back"} {
		require.Contains(t, events, event)
	}
}

func TestConcurrentChangesSerializeDeviceWrites(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	var active, peak atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && r.URL.Path == "/api/v1/blacklist" {
			n := active.Add(1)
			for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
			}
			defer active.Add(-1)
			time.Sleep(150 * time.Millisecond)
		}
		f.fw.ServeHTTP(w, r)
	}))
	defer server.Close()
	_, err := f.devices.Update(f.Context, f.id, device.WriteInput{Name: "serialized", Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secrets: map[string]any{"password": "fake-device-password"}})
	require.NoError(t, err)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, ip := range []string{"192.0.2.66", "192.0.2.67"} {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			c, e := f.s.Create(f.Context, f.request(ip))
			if e == nil && c.Status != "succeeded" {
				e = fmt.Errorf("status %s", c.Status)
			}
			results <- e
		}(ip)
	}
	wg.Wait()
	close(results)
	for e := range results {
		require.NoError(t, e)
	}
	require.EqualValues(t, 1, peak.Load())
}

func TestMutationWithoutRecoveryRequiresIndependentApproval(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	path := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 3.0.0"), 1)
		parts := strings.Split(string(files["tests/cases/firewall.yaml"]), "\n  - name:")
		kept := parts[:1]
		for _, part := range parts[1:] {
			if !strings.Contains(part, "\n    capability:") {
				kept = append(kept, part)
			}
		}
		files["tests/cases/firewall.yaml"] = []byte(strings.Join(kept, "\n  - name:"))
		testutil.UnbindReadonlyInterfaces(t, files)
		files["capabilities.yaml"] = []byte("bindings:\n- capability: network.block_ip\n  steps: [{id: add, operation: blocklist.add, input: {ip: '${cap.ip}'}}]\n  output: {applied: true}\n")
	})
	_, report := pkgspec.Load(path)
	require.Empty(t, report.Errors, report.String())
	_, err := registry.New(f.DB, f.Auth, true).Import(f.Context, path)
	require.NoError(t, err)
	_, err = f.devices.Switch(f.Context, f.id, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "3.0.0"})
	require.NoError(t, err)
	c, err := f.s.Create(f.Context, f.request("192.0.2.68"))
	require.NoError(t, err)
	require.Equal(t, "L2", c.Risk)
	require.Equal(t, "pending_approval", c.Status)
	require.False(t, f.exists(t, "192.0.2.68"))
}

func TestInterruptedExecutionWaitsForExpiredOwnerAndDoesNotReplay(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	c, err := f.s.Create(f.Context, f.request("192.0.2.69"))
	require.NoError(t, err)
	require.NoError(t, f.DB.Model(&model.Change{}).Where("id = ?", c.ID).Update("status", "applying").Error)
	require.NoError(t, f.DB.Model(&model.ChangeTarget{}).Where("change_id = ?", c.ID).Update("status", "applying").Error)
	owner := model.Lease{Name: fmt.Sprintf("change:%d", c.ID), Holder: "fake-old-owner", ExpiresAt: time.Now().UTC().Add(time.Hour)}
	require.NoError(t, f.DB.Create(&owner).Error)
	require.NoError(t, f.s.RunOnce(context.Background()))
	waiting, err := f.s.Get(f.Context, c.ID)
	require.NoError(t, err)
	require.Equal(t, "applying", waiting.Status)
	require.NoError(t, f.DB.Model(&model.Lease{}).Where("name = ?", owner.Name).Update("expires_at", time.Now().UTC().Add(-time.Minute)).Error)
	restarted := change.New(f.DB, f.Auth, f.devices, f.exec, change.Options{})
	require.NoError(t, restarted.RunOnce(context.Background()))
	recovered, err := restarted.Get(f.Context, c.ID)
	require.NoError(t, err)
	require.Equal(t, "failed", recovered.Status)
	require.Equal(t, "unknown", recovered.Targets[0].Status)
	require.True(t, recovered.Drift)
	require.Equal(t, c.Targets[0].Attempts, recovered.Targets[0].Attempts)
	// Interrupted compensation is surfaced for explicit retry using the saved namespace.
	require.NoError(t, f.DB.Model(&model.Change{}).Where("id = ?", c.ID).Update("status", "rolling_back").Error)
	require.NoError(t, f.DB.Model(&model.ChangeTarget{}).Where("change_id = ?", c.ID).Update("status", "rolling_back").Error)
	require.NoError(t, restarted.RunOnce(context.Background()))
	recovered, err = restarted.Get(f.Context, c.ID)
	require.NoError(t, err)
	require.Equal(t, "rollback_failed", recovered.Status)
	recovered, err = restarted.Rollback(f.Context, c.ID, "recover interrupted compensation", true)
	require.NoError(t, err)
	require.Equal(t, "rolled_back", recovered.Status)
	require.False(t, f.exists(t, "192.0.2.69"))
}
