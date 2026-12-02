package mock_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func b2Device(t *testing.T, name string) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load(filepath.Join("../../packages", name))
	require.Empty(t, report.Errors, report.String())
	h, err := mock.New(name, mock.Options{Credential: "fake-b2-test-secret"})
	require.NoError(t, err)
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	policy, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.1/32"}})
	require.NoError(t, err)
	e := executor.New(executor.Options{Egress: policy})
	t.Cleanup(e.Close)
	d := executor.Device{ID: name, PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true, "username": "demo", "scope": "zones", "scope_id": "fixture-zone", "zone_id": "fixture-zone", "interface_verified": true, "managed_book": true, "book_enforced": true, "book_name": "secfabric-blocks", "region": "cn-beijing", "access_key_id": "fake-id", "access_key": "fake-id", "secret_id": "fake-id", "instance_id": "fake-instance", "group_name": "secfabric-managed", "policy_name": "secfabric-policy", "vdom": ""}, Secret: map[string]any{"password": "fake-b2-test-secret", "api_token": "fake-b2-test-secret", "token": "fake-b2-test-secret", "secret_key": "fake-b2-test-secret", "secret_access_key": "fake-b2-test-secret"}}
	if name == "firewall/qianxin-secgate3600-v3-6-6-0" {
		d.Secret["username"] = "demo"
	}
	return e, d
}
func TestB2NativeSignaturesAndAuthRejectWrongSecrets(t *testing.T) {
	for name := range b2Packages {
		t.Run(name, func(t *testing.T) {
			e, d := b2Device(t, name)
			if name == "firewall/fortinet-fw" { // Named group probe requires an existing object.
				_, err := e.Invoke(context.Background(), d, "group.create", map[string]any{"group": "secfabric-managed", "members": []any{}})
				require.NoError(t, err)
			}
			_, err := e.Invoke(context.Background(), d, d.PackageRef.Probe.Operation, d.PackageRef.Probe.Input)
			require.NoError(t, err)
			d.ID += "-wrong"
			for key := range d.Secret {
				d.Secret[key] = "fake-wrong-secret"
			}
			_, err = e.Invoke(context.Background(), d, d.PackageRef.Probe.Operation, d.PackageRef.Probe.Input)
			require.Error(t, err)
		})
	}
}
func TestB2GovernedWAFWriteLifecycle(t *testing.T) {
	for _, name := range []string{"waf/cloudflare-waf", "waf/fortinet-waf"} {
		t.Run(name, func(t *testing.T) {
			e, d := b2Device(t, name)
			r := runner.New(e)
			ctx := context.Background()
			input := map[string]any{"ip": "203.0.113.79", "reason": "fake-b2-lifecycle"}
			read := func(n int) {
				out, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": input["ip"]}, 0)
				require.NoError(t, err)
				require.Len(t, out.Items, n)
			}
			read(0)
			state, err := r.Apply(ctx, d, "network.block_ip", input, nil)
			require.NoError(t, err)
			require.True(t, state.Verified)
			read(1)
			repeated, err := r.Apply(ctx, d, "network.block_ip", input, nil)
			require.NoError(t, err)
			require.True(t, repeated.Verified)
			read(1)
			if name == "waf/cloudflare-waf" {
				_, err = r.Rollback(ctx, d, "network.block_ip", repeated, nil)
				require.NoError(t, err)
				read(1)
				_, err = r.Rollback(ctx, d, "network.block_ip", state, nil)
				require.NoError(t, err)
				read(0)
				_, err = r.Apply(ctx, d, "network.block_ip", input, nil)
				require.NoError(t, err)
			}
			removed, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
			require.NoError(t, err)
			require.True(t, removed.Verified)
			read(0)
			binding, ok := runner.Binding(d.PackageRef, "network.unblock_ip")
			require.True(t, ok)
			require.NotNil(t, binding.Irreversible)
			require.Empty(t, binding.Rollback)
			d.Config["interface_verified"] = false
			_, err = r.Plan(ctx, d, "network.block_ip", input)
			require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
		})
	}
}
func TestB2CloudflareRollbackPreservesRecreatedRule(t *testing.T) {
	e, d := b2Device(t, "waf/cloudflare-waf")
	r := runner.New(e)
	ctx := context.Background()
	input := map[string]any{"ip": "192.0.2.211", "reason": "fake-b2-concurrent"}
	first, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	_, err = r.Apply(ctx, d, "network.unblock_ip", input, nil)
	require.NoError(t, err)
	_, err = r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "network.block_ip", first, nil)
	require.Error(t, err)
	out, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": input["ip"]}, 0)
	require.NoError(t, err)
	require.Len(t, out.Items, 1)
}
func TestB2CloudflarePaginationAndTruncatedWriteRefusal(t *testing.T) {
	e, d := b2Device(t, "waf/cloudflare-waf")
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_, err := e.Invoke(ctx, d, "rules.create", map[string]any{"ip": fmt.Sprintf("192.0.2.%d", 110+i), "safe": true})
		require.NoError(t, err)
	}
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 2
		}
	}
	out, err := e.Invoke(ctx, d, "rules.list", map[string]any{})
	require.NoError(t, err)
	require.Len(t, out.Items, 3)
	require.False(t, out.Truncated)
	// Two same-target rows force a second page; maxPages=1 must never permit mutation.
	_, err = e.Invoke(ctx, d, "rules.create", map[string]any{"ip": "192.0.2.110", "safe": true})
	require.NoError(t, err)
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 1
			d.PackageRef.Operations[i].Pagination.MaxPages = 1
		}
	}
	_, err = runner.New(e).Apply(ctx, d, "network.unblock_ip", map[string]any{"ip": "192.0.2.110", "reason": "fake-b2-truncated"}, nil)
	require.Error(t, err)
}

func TestB2FortinetRequiresEnforcedDenyBook(t *testing.T) {
	e, d := b2Device(t, "waf/fortinet-waf")
	d.Config["book_enforced"] = false
	_, err := runner.New(e).Plan(context.Background(), d, "network.block_ip", map[string]any{"ip": "192.0.2.51", "reason": "fake-unconfirmed-policy"})
	require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
}
func TestB2QianxinPolicyMockRetainsNativeState(t *testing.T) {
	e, d := b2Device(t, "firewall/qianxin-secgate3600-v3-6-6-0")
	ctx := context.Background()
	_, err := e.Invoke(ctx, d, "policy.replace", map[string]any{"policies": []any{map[string]any{"name": "secfabric-new", "action": "deny"}}})
	require.NoError(t, err)
	rows, err := e.Invoke(ctx, d, "policy.list", map[string]any{})
	require.NoError(t, err)
	require.Len(t, rows.Items, 1)
	require.Equal(t, "secfabric-new", rows.Items[0].(map[string]any)["name"])
	require.Equal(t, "deny", rows.Items[0].(map[string]any)["action"])
}

func TestB2LeadsecAcceptsAuthorizationWithoutOptionalCookie(t *testing.T) {
	e, d := b2Device(t, "waf/leadsec-waf")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/mgr/login" {
			_, _ = w.Write([]byte(`{"code":0,"data":{"authorization":"fake-session-only"}}`))
			return
		}
		if r.Header.Get("Authorization") != "fake-session-only" {
			w.WriteHeader(401)
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"data":{"blacklist":[],"enable":1}}`))
	}))
	defer server.Close()
	d.Config["base_url"] = server.URL
	_, err := e.Invoke(context.Background(), d, "blacklist.list", map[string]any{})
	require.NoError(t, err)
}

func TestB2CloudflareMockKeepsScopesSeparate(t *testing.T) {
	e, d := b2Device(t, "waf/cloudflare-waf")
	ctx := context.Background()
	_, err := e.Invoke(ctx, d, "rules.create", map[string]any{"ip": "192.0.2.73", "safe": true})
	require.NoError(t, err)
	d.ID += "-other-zone"
	d.Config["scope_id"] = "other-zone"
	result, err := e.Invoke(ctx, d, "rules.list", map[string]any{})
	require.NoError(t, err)
	require.Empty(t, result.Items)
}

func TestB2CloudflareOwnershipChangeBetweenReadsPreventsDelete(t *testing.T) {
	e, d := b2Device(t, "waf/cloudflare-waf")
	var reads, writes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "DELETE" {
			writes.Add(1)
			_, _ = w.Write([]byte(`{"success":true,"result":{}}`))
			return
		}
		if writes.Load() > 0 {
			_, _ = w.Write([]byte(`{"success":true,"result":[],"result_info":{"total_count":0}}`))
			return
		}
		notes := "secfabric:managed"
		if reads.Add(1) >= 3 {
			notes = "manual-owner"
		}
		_, _ = fmt.Fprintf(w, `{"success":true,"result":[{"id":"fixture-owned","mode":"block","configuration":{"target":"ip","value":"192.0.2.73"},"notes":%q}],"result_info":{"total_count":1}}`, notes)
	}))
	defer server.Close()
	d.Config["base_url"] = server.URL
	_, err := runner.New(e).Apply(context.Background(), d, "network.unblock_ip", map[string]any{"ip": "192.0.2.73", "reason": "fake-concurrent-owner"}, nil)
	require.Error(t, err)
	require.Zero(t, writes.Load())
}
