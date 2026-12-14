package query_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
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
	"gorm.io/gorm"
)

type fixture struct {
	testutil.Metadata
	q         *query.Service
	devices   *device.Service
	registry  *registry.Service
	ids       []int64
	firewalls []*firewall.Firewall
}

func setup(t *testing.T) fixture {
	t.Helper()
	f := fixture{Metadata: testutil.Setup(t)}
	reg := registry.New(f.DB, f.Auth, true)
	f.registry = reg
	_, err := reg.Import(f.Context, testutil.PackagePath(t))
	require.NoError(t, err)
	key, err := secret.New(bytes.Repeat([]byte{9}, 32))
	require.NoError(t, err)
	exec := executor.New(executor.Options{RetryDelay: time.Millisecond})
	t.Cleanup(exec.Close)
	f.devices = device.New(f.DB, f.Auth, reg, key, exec)
	f.q = query.New(f.DB, f.Auth, f.devices, exec, query.Options{Concurrency: 2, MaxRows: 3, MaxRowsPerDevice: 2})
	for i := 0; i < 3; i++ {
		fw := firewall.New(firewall.Options{Username: "demo", Password: "fake-query-password"})
		f.firewalls = append(f.firewalls, fw)
		server := httptest.NewServer(fw)
		t.Cleanup(server.Close)
		labels := map[string]string{"zone": "boundary"}
		if i == 2 {
			labels["zone"] = "internal"
		}
		input := device.WriteInput{Name: []string{"one", "two", "three"}[i], PackageName: "demo-firewall", PackageVersion: testutil.PackageVersion(t), Labels: labels, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secrets: map[string]any{"password": "fake-query-password"}}
		d, err := f.devices.Create(f.Context, input)
		require.NoError(t, err)
		f.ids = append(f.ids, d.ID)
		var row model.Device
		require.NoError(t, f.DB.First(&row, d.ID).Error)
		outbound, err := f.devices.Execution(f.Context, row)
		require.NoError(t, err)
		for _, ip := range []string{"192.0.2.1", "192.0.2.2", "192.0.2.3"} {
			_, err = exec.Invoke(f.Context, outbound, "blocklist.add", map[string]any{"ip": ip, "comment": "test"})
			require.NoError(t, err)
		}
	}
	return f
}
func TestUnifiedQueryPartialFailureLimitsAndAudit(t *testing.T) {
	f := setup(t)
	f.firewalls[2].SetFaults(firewall.Faults{Down: true})
	result, err := f.q.Execute(f.Context, query.Request{Capability: "blocklist.read"})
	require.NoError(t, err)
	require.Equal(t, 3, result.Summary.Matched)
	require.Equal(t, 2, result.Summary.OK)
	require.Equal(t, 1, result.Summary.Failed)
	require.True(t, result.Partial)
	require.True(t, result.Truncated)
	rows := 0
	for _, r := range result.Results {
		if r.Status == "ok" {
			rows += len(r.Data.(map[string]any)["items"].([]any))
		}
	}
	require.Equal(t, 3, rows)
	raw, err := json.Marshal(result)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "fake-query-password")
	var events []model.AuditLog
	require.NoError(t, f.DB.Where("action = ?", "query.capability").Find(&events).Error)
	require.Len(t, events, 1)
	require.NotContains(t, events[0].Detail, "192.0.2.1")
	require.Contains(t, events[0].Detail, "blocklist.read")
	_, err = f.q.Execute(f.Context, query.Request{Capability: "network.block_ip"})
	require.Error(t, err)
}
func TestQueryScopeUnionExplicitDenialAndTokenIntersection(t *testing.T) {
	f := setup(t)
	result, err := f.q.Execute(f.Context, query.Request{Capability: "device.health", Selector: query.Selector{DeviceIDs: []int64{f.ids[0]}}})
	require.NoError(t, err)
	require.Equal(t, 1, result.Summary.Matched)
	result, err = f.q.Execute(f.Context, query.Request{Capability: "device.health", Selector: query.Selector{Labels: map[string]string{"zone": "boundary"}, DeviceIDs: []int64{f.ids[2]}}})
	require.NoError(t, err)
	require.Equal(t, 3, result.Summary.Matched)
	token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: "scoped", Scopes: []string{rbac.QueryExecute}, Selector: `{"labels":{"zone":["boundary"]}}`})
	require.NoError(t, err)
	p, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), p)
	result, err = f.q.Execute(ctx, query.Request{Capability: "device.health"})
	require.NoError(t, err)
	require.Equal(t, 2, result.Summary.Matched)
	_, err = f.q.Execute(ctx, query.Request{Capability: "device.health", Selector: query.Selector{DeviceIDs: []int64{f.ids[2]}}})
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_SCOPE_DENIED", safe.Code)
	encoded, _ := json.Marshal(safe)
	require.NotContains(t, string(encoded), "deviceIds")
	require.Contains(t, string(encoded), "count")
	result, err = f.q.Execute(ctx, query.Request{Capability: "device.health", Selector: query.Selector{Labels: map[string]string{"zone": "internal"}}})
	require.NoError(t, err)
	require.Zero(t, result.Summary.Matched)
	entries, err := f.q.Capabilities(ctx)
	require.NoError(t, err)
	for _, entry := range entries {
		if entry.ID == "device.health" {
			require.Equal(t, 2, entry.DeviceCount)
			require.Equal(t, 1, entry.PackageCount)
		}
	}
}
func TestQueryTimeoutUnsupportedAndInvalidOutput(t *testing.T) {
	f := setup(t)
	f.firewalls[0].SetFaults(firewall.Faults{Delay: 100 * time.Millisecond})
	result, err := f.q.Execute(f.Context, query.Request{Capability: "device.health", Selector: query.Selector{DeviceIDs: []int64{f.ids[0]}}, Timeout: "20ms"})
	require.NoError(t, err)
	require.Equal(t, 1, result.Summary.Timeout)
	require.True(t, result.Partial)
	_, err = f.q.Execute(f.Context, query.Request{Capability: "device.health", Timeout: "300s"})
	require.Error(t, err)
	source := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 2.0.0"), 1)
		delete(files, "capabilities.yaml")
		testutil.UnbindReadonlyInterfaces(t, files)
		files["tests/cases/firewall.yaml"] = []byte(string(files["tests/cases/firewall.yaml"])[:bytes.Index(files["tests/cases/firewall.yaml"], []byte("  - name: block capability"))])
	})
	_, err = f.registry.Import(f.Context, source)
	require.NoError(t, err)
	_, err = f.devices.Switch(f.Context, f.ids[1], device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "2.0.0"})
	require.NoError(t, err)
	_, err = f.devices.Update(f.Context, f.ids[1], device.WriteInput{Secrets: map[string]any{"password": "env:SF_DEVICE_SECRET_R3_ABSENT_UNSUPPORTED"}})
	require.NoError(t, err)
	t.Setenv("SF_DEVICE_SECRET_R3_ABSENT_UNSUPPORTED", "")
	result, err = f.q.Execute(f.Context, query.Request{Capability: "blocklist.read", Selector: query.Selector{DeviceIDs: []int64{f.ids[1]}}})
	require.NoError(t, err)
	require.Equal(t, 1, result.Summary.Unsupported)
	require.True(t, result.Partial)
	invalid := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 3.0.0"), 1)
		files["capabilities.yaml"] = bytes.Replace(files["capabilities.yaml"], []byte("output: { status: ok"), []byte("output: { status: 123"), 1)
	})
	require.NoError(t, f.DB.Exec("INSERT INTO sf_setting(key,value) VALUES ('packages.runTestsOnImport','false')").Error)
	_, err = f.registry.Import(f.Context, invalid)
	require.NoError(t, err)
	_, err = f.devices.Switch(f.Context, f.ids[2], device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "3.0.0"})
	require.NoError(t, err)
	result, err = f.q.Execute(f.Context, query.Request{Capability: "device.health", Selector: query.Selector{DeviceIDs: []int64{f.ids[2]}}})
	require.NoError(t, err)
	require.Equal(t, "SF_OUTPUT_SCHEMA", result.Results[0].Error.Code)
}

func TestQueryGlobalQueueDoesNotConsumeDeviceTimeout(t *testing.T) {
	f := setup(t)
	exec := executor.New(executor.Options{RetryDelay: time.Millisecond})
	defer exec.Close()
	started, release := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	markStarted := sync.OnceFunc(func() { close(started) })
	var measuring atomic.Bool
	var active, peak atomic.Int32
	for i, id := range f.ids[:2] {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if measuring.Load() {
				n := active.Add(1)
				defer active.Add(-1)
				for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
				}
			}
			if measuring.Load() && i == 0 {
				markStarted()
				<-release
			}
			f.firewalls[i].ServeHTTP(w, r)
		}))
		t.Cleanup(server.Close)
		_, err := f.devices.Update(f.Context, id, device.WriteInput{Config: map[string]any{"base_url": server.URL, "username": "demo"}})
		require.NoError(t, err)
		row, err := f.devices.Row(f.Context, id, rbac.QueryExecute)
		require.NoError(t, err)
		outbound, err := f.devices.Execution(f.Context, row)
		require.NoError(t, err)
		_, err = exec.Invoke(f.Context, outbound, "system.info", nil)
		require.NoError(t, err)
	}
	measuring.Store(true)
	service := query.New(f.DB, f.Auth, f.devices, exec, query.Options{Concurrency: 1})
	// Observe the second query's metadata reads, including the exact deadline
	// supplied to device resolution after it gets a global slot. No response
	// latency or sleep duration is part of the assertion.
	type secondQueryKey struct{}
	supported := make(chan struct{})
	markSupported := sync.OnceFunc(func() { close(supported) })
	deadlines := make(chan time.Time, 8)
	require.NoError(t, f.DB.Callback().Query().After("gorm:query").Register("queue_deadline_probe", func(tx *gorm.DB) {
		if tx.Statement.Context.Value(secondQueryKey{}) != true {
			return
		}
		if strings.Contains(tx.Statement.SQL.String(), "sf_package_binding") {
			markSupported()
		}
		if deadline, ok := tx.Statement.Context.Deadline(); ok && tx.Statement.Table == "sf_package" {
			deadlines <- deadline
		}
	}))
	t.Cleanup(func() { _ = f.DB.Callback().Query().Remove("queue_deadline_probe") })
	results := make(chan query.Response, 2)
	failures := make(chan error, 2)
	const deviceTimeout = 5 * time.Second
	run := func(ctx context.Context, id int64) {
		r, err := service.Execute(ctx, query.Request{Capability: "device.health", Selector: query.Selector{DeviceIDs: []int64{id}}, DeviceTimeout: deviceTimeout.String(), Timeout: "30s"})
		results <- r
		failures <- err
	}
	go run(f.Context, f.ids[0])
	waitQuerySignal(t, started)
	go run(context.WithValue(f.Context, secondQueryKey{}, true), f.ids[1])
	waitQuerySignal(t, supported)
	releasedAt := time.Now()
	unblock()
	for range 2 {
		require.NoError(t, <-failures)
		require.Equal(t, 1, (<-results).Summary.OK)
	}
	require.EqualValues(t, 1, peak.Load(), "global slot must serialize distinct requests")
	require.NotEmpty(t, deadlines, "must observe the device resolution context")
	close(deadlines)
	for deadline := range deadlines {
		require.False(t, deadline.Before(releasedAt.Add(deviceTimeout)), "queue time must not consume the device timeout")
	}
}

func waitQuerySignal(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatal("query did not reach the synchronization point")
	}
}

func TestStoredLegacyPackageWithoutInterfacesContinuesQuerying(t *testing.T) {
	f := setup(t)
	var row model.PackageRecord
	require.NoError(t, f.DB.Where("name = ?", "demo-firewall").First(&row).Error)
	var files map[string][]byte
	require.NoError(t, json.Unmarshal([]byte(row.Spec), &files))
	delete(files, "interfaces.yaml")
	legacy, _ := pkgspec.FromFiles(files)
	encoded, err := json.Marshal(files)
	require.NoError(t, err)
	require.NoError(t, f.DB.Model(&row).Updates(map[string]any{"spec": string(encoded), "digest": legacy.Digest}).Error)
	result, err := f.q.Execute(f.Context, query.Request{Capability: "device.health"})
	require.NoError(t, err)
	require.Equal(t, 3, result.Summary.OK)
	require.Zero(t, result.Summary.Failed)
	for _, item := range result.Results {
		require.Equal(t, "ok", item.Status)
		require.Nil(t, item.Error)
	}
}

func TestQuerySelectorExcludeLabels(t *testing.T) {
	f := setup(t)
	result, err := f.q.Execute(f.Context, query.Request{
		Capability: "device.health",
		Selector:   query.Selector{ExcludeLabels: map[string]string{"zone": "internal"}},
	})
	require.NoError(t, err)
	require.Equal(t, 2, result.Summary.Matched)
	for _, r := range result.Results {
		require.NotEqual(t, f.ids[2], r.DeviceID)
	}

	result, err = f.q.Execute(f.Context, query.Request{
		Capability: "device.health",
		Selector: query.Selector{
			Labels:        map[string]string{"zone": "boundary"},
			ExcludeLabels: map[string]string{"zone": "boundary"},
		},
	})
	require.NoError(t, err)
	require.Zero(t, result.Summary.Matched)
}
