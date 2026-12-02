package nsfocus

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"

	"github.com/stretchr/testify/require"
)

func fixture(t *testing.T) (*server, *executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load("../../../../../packages/waf/nsfocus-waf-v6-0-7")
	require.Empty(t, report.Errors, report.String())
	s := New(17, "fake-r13b-password").(*server)
	upstream := httptest.NewServer(s)
	t.Cleanup(upstream.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	d := executor.Device{ID: "test-nsfocus", PackageRef: p, Config: map[string]any{"base_url": upstream.URL, "username": "demo", "interface_verified": true, "tls_verify": false, "policy_id": "secfabric-policy", "policy_name": "secfabric-deny", "policy_owned": true, "policy_enforced": true}, Secret: map[string]any{"password": "fake-r13b-password"}}
	return s, e, d
}
func TestGovernedLifecycleAndConcurrentTargetPreservation(t *testing.T) {
	_, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	for _, ds := range d.PackageRef.Datasets {
		result, err := e.Invoke(ctx, d, ds.Operation, nil)
		require.NoError(t, err)
		for _, raw := range result.Items {
			_, err = ds.Normalize(ctx, raw)
			require.NoError(t, err)
		}
	}
	_, err := r.Execute(ctx, d, "device.health", nil, 0)
	require.NoError(t, err)
	read := func(ip string, count int) {
		out, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": ip}, 0)
		require.NoError(t, err)
		require.Len(t, out.Items, count)
	}
	ip := "192.0.2.77"
	input := map[string]any{"ip": ip, "reason": "fake lifecycle"}
	read(ip, 0)
	first, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	require.True(t, first.Verified)
	require.NotNil(t, first.Before)
	read(ip, 1)
	repeated, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "network.block_ip", repeated, nil)
	require.NoError(t, err)
	read(ip, 1)
	_, err = r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.78", "reason": "fake concurrent target"}, nil)
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "network.block_ip", first, nil)
	require.NoError(t, err)
	read(ip, 0)
	read("192.0.2.78", 1)
	_, err = r.Rollback(ctx, d, "network.block_ip", first, nil)
	require.NoError(t, err, "already removed original ID is an idempotent rollback")
	removable, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	require.True(t, removable.Verified)
	removed, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
	require.NoError(t, err)
	require.True(t, removed.Verified)
	read(ip, 0)
	_, err = r.Rollback(ctx, d, "network.unblock_ip", removed, nil)
	require.NoError(t, err)
	read(ip, 1)
	_, err = r.Rollback(ctx, d, "network.block_ip", removable, nil)
	require.Error(t, err, "unblock rollback creates a new identity; an older block must not delete it")
	read(ip, 1)
	d.Config["interface_verified"] = false
	_, err = r.Apply(ctx, d, "network.block_ip", input, nil)
	require.Error(t, err)
}
func TestRollbackRejectsChangedOwnershipOrState(t *testing.T) {
	s, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	state, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.77", "reason": "fake lifecycle"}, nil)
	require.NoError(t, err)
	s.mu.Lock()
	s.rows[0]["name"] = "foreign replacement"
	s.mu.Unlock()
	_, err = r.Rollback(ctx, d, "network.block_ip", state, nil)
	require.Error(t, err)
}
func TestMockRejectsAuthenticationAndUnknownRoutes(t *testing.T) {
	s, _, _ := fixture(t)
	for _, path := range []string{"/unproven", "/rest/v2/l4acl"} {
		req := httptest.NewRequest("GET", path, nil)
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		require.GreaterOrEqual(t, rec.Code, 400)
	}
}

func TestWritesRejectComplexSelectorsAndRestoreIndexConflict(t *testing.T) {
	s, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	input := map[string]any{"ip": "192.0.2.77", "reason": "fake conflict"}
	_, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	removed, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
	require.NoError(t, err)
	_, err = r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.78", "reason": "fake index occupancy"}, nil)
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "network.unblock_ip", removed, nil)
	require.Error(t, err)
	s.mu.Lock()
	require.Len(t, s.rows, 1)
	s.rows[0]["protocol"] = "6"
	s.mu.Unlock()
	_, err = r.Apply(ctx, d, "network.unblock_ip", map[string]any{"ip": "192.0.2.78", "reason": "fake complex selector"}, nil)
	require.Error(t, err)
}

func TestListMethodSupportsNativeSinglePolicyRead(t *testing.T) {
	s, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	_, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.77", "reason": "fake detail"}, nil)
	require.NoError(t, err)
	s.mu.Lock()
	id := s.rows[0]["id"].(string)
	s.mu.Unlock()
	out, err := e.Invoke(ctx, d, "policy.get", map[string]any{"id": id})
	require.NoError(t, err)
	require.Equal(t, id, out.Data.(map[string]any)["id"])
}

func TestReadCapabilityDoesNotMislabelSubnetAsExactAddress(t *testing.T) {
	s, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	_, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.77", "reason": "fake subnet"}, nil)
	require.NoError(t, err)
	s.mu.Lock()
	s.rows[0]["iptables"].([]any)[0].(map[string]any)["src"].(map[string]any)["iplist"].([]any)[0].(map[string]any)["mask"] = "255.255.255.0"
	s.mu.Unlock()
	out, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.77"}, 0)
	require.NoError(t, err)
	require.Empty(t, out.Items)
}

func TestBlockRefusesExistingAllowPolicyWithUnprovenPrecedence(t *testing.T) {
	s, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	_, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.78", "reason": "fake allow seed"}, nil)
	require.NoError(t, err)
	s.mu.Lock()
	s.rows[0]["action"] = "1"
	s.mu.Unlock()
	_, err = r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.77", "reason": "fake allow conflict"}, nil)
	require.Error(t, err)
	s.mu.Lock()
	require.Len(t, s.rows, 1)
	s.mu.Unlock()
}

func TestIdempotentBlockStillChecksPolicyPrecedence(t *testing.T) {
	s, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	input := map[string]any{"ip": "192.0.2.77", "reason": "fake idempotence safety"}
	_, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	_, err = r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.78", "reason": "fake foreign allow"}, nil)
	require.NoError(t, err)
	s.mu.Lock()
	s.rows[1]["action"] = "1"
	s.mu.Unlock()
	_, err = r.Apply(ctx, d, "network.block_ip", input, nil)
	require.Error(t, err)
}

func TestUnblockMissingTargetRollbackIsNoOp(t *testing.T) {
	_, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	state, err := r.Apply(ctx, d, "network.unblock_ip", map[string]any{"ip": "192.0.2.77", "reason": "fake absent target"}, nil)
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "network.unblock_ip", state, nil)
	require.NoError(t, err)
}
