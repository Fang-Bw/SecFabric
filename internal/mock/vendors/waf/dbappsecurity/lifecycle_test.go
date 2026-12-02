package dbappsecurity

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
	p, report := pkgspec.Load("../../../../../packages/waf/dbappsecurity-mingyu-waf")
	require.Empty(t, report.Errors, report.String())
	s := New(17, "fake-r13b-password").(*server)
	upstream := httptest.NewServer(s)
	t.Cleanup(upstream.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	d := executor.Device{ID: "test-dbappsecurity", PackageRef: p, Config: map[string]any{"base_url": upstream.URL, "username": "demo", "interface_verified": true, "tls_verify": false, "policy_id": "secfabric-policy", "policy_name": "secfabric-deny", "policy_owned": true, "policy_enforced": true}, Secret: map[string]any{"password": "fake-r13b-password"}}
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
	s.blocks[0]["description"] = "foreign replacement"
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

func TestWritesRejectForeignRulesAllowRulesAndUnknownFields(t *testing.T) {
	for _, mode := range []string{"foreign", "allow", "unknown", "duplicate"} {
		t.Run(mode, func(t *testing.T) {
			s, e, d := fixture(t)
			r := runner.New(e)
			ctx := context.Background()
			input := map[string]any{"ip": "192.0.2.77", "reason": "fake conflict"}
			_, err := r.Apply(ctx, d, "network.block_ip", input, nil)
			require.NoError(t, err)
			s.mu.Lock()
			switch mode {
			case "foreign":
				s.blocks[0]["description"] = "foreign"
			case "allow":
				s.allows = append(s.allows, s.blocks[0])
			case "unknown":
				s.blocks[0]["unobservedOption"] = true
			case "duplicate":
				s.blocks = append(s.blocks, s.blocks[0])
			}
			before := len(s.blocks)
			s.mu.Unlock()
			_, err = r.Apply(ctx, d, "network.unblock_ip", input, nil)
			require.Error(t, err)
			s.mu.Lock()
			require.Len(t, s.blocks, before)
			s.mu.Unlock()
		})
	}
}

func TestReadCapabilityDoesNotInventUnconditionalBlockFromNegatedOrAllowRule(t *testing.T) {
	s, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	_, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.77", "reason": "fake conditional rule"}, nil)
	require.NoError(t, err)
	s.mu.Lock()
	s.blocks[0]["action"] = map[string]any{"name": "allow"}
	s.mu.Unlock()
	out, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.77"}, 0)
	require.NoError(t, err)
	require.Empty(t, out.Items)
}

func TestIdempotentBlockStillChecksAllowConflict(t *testing.T) {
	s, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	input := map[string]any{"ip": "192.0.2.77", "reason": "fake idempotence safety"}
	_, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	s.mu.Lock()
	s.allows = append(s.allows, s.blocks[0])
	s.mu.Unlock()
	_, err = r.Apply(ctx, d, "network.block_ip", input, nil)
	require.Error(t, err)
}
