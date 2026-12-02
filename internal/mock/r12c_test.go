package mock_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestR12cMutationResponsesPreserveEntryIdentity(t *testing.T) {
	e, d := r12cDevice(t, "firewall/threatbook-onesig-v2-5-3-20260321")
	result, err := e.Invoke(context.Background(), d, "inbound_blacklist.add", map[string]any{"ip": "192.0.2.220", "seconds": 3600})
	require.NoError(t, err)
	data := result.Data.(map[string]any)
	entry := data["entries"].([]any)[0].(map[string]any)
	require.EqualValues(t, 3600, entry["lifeCycleSeconds"])
	require.NotEmpty(t, entry["id"])
	raw := data["raw"].(map[string]any)["list"].([]any)[0].(map[string]any)
	require.Equal(t, raw["id"], entry["id"])
	require.EqualValues(t, 3600, raw["lifeCycle"])
}

func TestR12cSecGateTransportFailureClassifiesUnavailable(t *testing.T) {
	wrap := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v1.0/rest/" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	e, d := r12cDevice(t, "firewall/qianxin-secgate3600-v3-6-6-0", wrap)
	_, err := e.Invoke(context.Background(), d, "deny_list.list", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_UNAVAILABLE")
}

func TestR12cSecGateIncompleteReadRefusesMutation(t *testing.T) {
	for _, response := range []string{`{"head":{"error_code":0,"total":2},"data":[]}`, `{"head":{"error_code":0,"total":1},"data":[{"ip_start":"192.0.2.229","ip_end":"192.0.2.229","desc":"secfabric","schedule":"always","enable":"disable"}]}`} {
		t.Run(response, func(t *testing.T) {
			var writes atomic.Int32
			wrap := func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, err := io.ReadAll(r.Body)
					require.NoError(t, err)
					r.Body = io.NopCloser(bytes.NewReader(body))
					if bytes.Contains(body, []byte("get_blacklist_config")) {
						w.Header().Set("Content-Type", "application/json")
						_, _ = w.Write([]byte(response))
						return
					}
					if bytes.Contains(body, []byte("add_blacklist")) || bytes.Contains(body, []byte("delete_blacklist")) {
						writes.Add(1)
					}
					next.ServeHTTP(w, r)
				})
			}
			e, d := r12cDevice(t, "firewall/qianxin-secgate3600-v3-6-6-0", wrap)
			cap := "network.block_ip"
			if bytes.Contains([]byte(response), []byte("disable")) {
				cap = "network.unblock_ip"
			}
			input := map[string]any{"ip": "192.0.2.229", "reason": "fake incomplete read"}
			if cap == "network.block_ip" {
				input["ttl"] = "1h"
			}
			_, err := runner.New(e).Apply(context.Background(), d, cap, input, nil)
			require.Error(t, err)
			require.Zero(t, writes.Load(), "unsafe reads must never authorize writes")
		})
	}
}

func r12cDevice(t *testing.T, path string, wrap ...func(http.Handler) http.Handler) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load(filepath.Join("../../packages", path))
	require.Empty(t, report.Errors, report.String())
	h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-r12c-password"})
	require.NoError(t, err)
	var handler http.Handler = h
	for _, w := range wrap {
		handler = w(handler)
	}
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	config := map[string]any{"base_url": s.URL, "tls_verify": true, "lang": "zh-CN", "username": "demo", "block_group_id": "17", "block_group_uuid": "story-deny", "block_group_enforced": true, "interface_verified": true, "policy_enforced": true, "project_id": "fake-project", "policy_id": "fake-policy"}
	secret := map[string]any{"password": "fake-r12c-password", "username": "demo", "app_id": "fake-mock-api-id", "app_secret": "fake-r12c-password", "api_key": "fake-mock-api-key", "api_secret": "fake-r12c-password", "api_token": "fake-r12c-password", "api_id": "fake-mock-api-id", "secret_id": "demo", "secret_key": "fake-r12c-password", "ak": "fake-mock-ak", "sk": "fake-r12c-password"}
	return e, executor.Device{ID: path, PackageRef: p, Config: config, Secret: secret}
}

func TestR12cVerifyFailureCompensatesAndRollbackFailureDrifts(t *testing.T) {
	for _, failRollback := range []bool{false, true} {
		t.Run(map[bool]string{false: "compensated", true: "drift"}[failRollback], func(t *testing.T) {
			var changed, hidden atomic.Bool
			var fail atomic.Bool
			fail.Store(failRollback)
			wrap := func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method == "POST" && r.URL.Path == "/v3/blacklist/inbound/list" && changed.Load() && !hidden.Swap(true) {
						w.Header().Set("Content-Type", "application/json")
						_ = json.NewEncoder(w).Encode(map[string]any{"responseCode": 0, "verboseMsg": "ok", "data": map[string]any{"list": []any{}, "total": 0, "pageNo": 1, "pageSize": 100}})
						return
					}
					if r.Method == "DELETE" && fail.Load() {
						w.WriteHeader(503)
						return
					}
					next.ServeHTTP(w, r)
					if r.Method == "POST" && r.URL.Path == "/v3/blacklist/inbound" {
						changed.Store(true)
					}
				})
			}
			e, d := r12cDevice(t, "firewall/threatbook-onesig-v2-5-3-20260321", wrap)
			r := runner.New(e)
			ctx := context.Background()
			state, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.227", "reason": "fake verification fault", "ttl": "1h"}, nil)
			require.Error(t, err)
			require.Equal(t, failRollback, state.Drift)
			if failRollback {
				require.Equal(t, "rollback_failed", state.Status)
				fail.Store(false)
				state, err = r.Rollback(ctx, d, "network.block_ip", state, nil)
				require.NoError(t, err)
				require.False(t, state.Drift)
			}
			result, err := e.Invoke(ctx, d, "inbound_blacklist.list", map[string]any{"search": "192.0.2.227"})
			require.NoError(t, err)
			require.Empty(t, result.Items)
		})
	}
}

func TestR12cBlockLifecycle(t *testing.T) {
	for _, path := range []string{"waf/chaitin-safeline-v1-0-0", "firewall/sangfor-af-v8-0-85", "firewall/sangfor-af-v8-0-48", "firewall/qianxin-secgate3600-v3-6-6-0", "firewall/threatbook-onesig-v2-5-3-20260321", "firewall/threatbook-onesig-v2-5-3-20250710", "waf/huaweicloud-waf"} {
		t.Run(path, func(t *testing.T) {
			e, d := r12cDevice(t, path)
			r := runner.New(e)
			ctx := context.Background()
			input := map[string]any{"ip": "192.0.2.222", "reason": "fake-r12c-change", "ttl": "1h"}
			block, err := r.Apply(ctx, d, "network.block_ip", input, nil)
			require.NoError(t, err)
			require.True(t, block.Verified)
			require.NotNil(t, block.Before)
			repeated, err := r.Apply(ctx, d, "network.block_ip", input, nil)
			require.NoError(t, err)
			_, err = r.Rollback(ctx, d, "network.block_ip", repeated, nil)
			require.NoError(t, err)
			got, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": input["ip"]}, 0)
			require.NoError(t, err)
			require.Len(t, got.Items, 1)
			delete(input, "ttl")
			unblock, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
			require.NoError(t, err)
			require.True(t, unblock.Verified)
			_, err = r.Rollback(ctx, d, "network.unblock_ip", unblock, nil)
			require.NoError(t, err)
			got, err = r.Execute(ctx, d, "blocklist.read", map[string]any{"target": input["ip"]}, 0)
			require.NoError(t, err)
			require.Len(t, got.Items, 1)
		})
	}
}

func TestR12cAddressGroupLifecycle(t *testing.T) {
	for _, path := range []string{"waf/chaitin-safeline-v1-0-0", "firewall/sangfor-af-v8-0-85", "firewall/sangfor-af-v8-0-48"} {
		t.Run(path, func(t *testing.T) {
			e, d := r12cDevice(t, path)
			r := runner.New(e)
			ctx := context.Background()
			group := "story-deny"
			if path[0:3] == "waf" {
				group = "17"
			}
			input := map[string]any{"group": group, "member": "192.0.2.223", "reason": "fake-r12c-group"}
			added, err := r.Apply(ctx, d, "network.address_group.add_member", input, nil)
			require.NoError(t, err)
			require.True(t, added.Verified)
			removed, err := r.Apply(ctx, d, "network.address_group.remove_member", input, nil)
			require.NoError(t, err)
			require.True(t, removed.Verified)
			_, err = r.Rollback(ctx, d, "network.address_group.remove_member", removed, nil)
			require.NoError(t, err)
			_, err = r.Rollback(ctx, d, "network.address_group.add_member", added, nil)
			require.NoError(t, err)
		})
	}
}

func TestR12cIrreversibleResponses(t *testing.T) {
	cases := []struct {
		path, cap string
		input     map[string]any
		verified  bool
	}{
		{"identity/sangfor-atrust-v3", "identity.session.kickout", map[string]any{"account": "sf-user-10", "reason": "fake-r12c-response"}, true},
		{"edr/huorong-edr-v1-0", "host.isolate", map[string]any{"host": "10.20.0.10", "mode": "network", "reason": "fake-r12c-response"}, false},
		{"edr/huorong-edr-v1-0", "endpoint.scan", map[string]any{"host": "10.20.0.10", "reason": "fake-r12c-response"}, false},
		{"edr/huorong-edr-v1-0", "host.release", map[string]any{"host": "10.20.0.10", "reason": "fake-r12c-response"}, false},
		{"firewall/sangfor-af-v8-0-85", "network.session.block", map[string]any{"ip": "203.0.113.66", "destination": "10.20.0.10", "protocol": 6, "sourcePort": 45100, "destinationPort": 443, "reason": "fake-r12c-response"}, true},
	}
	for _, c := range cases {
		t.Run(c.cap, func(t *testing.T) {
			e, d := r12cDevice(t, c.path)
			b, ok := runner.Binding(d.PackageRef, c.cap)
			require.True(t, ok)
			require.NotEmpty(t, b.Irreversible)
			require.Equal(t, "L2", b.Risk)
			s, err := runner.New(e).Apply(context.Background(), d, c.cap, c.input, nil)
			require.NoError(t, err)
			require.Equal(t, c.verified, s.Verified)
			require.Empty(t, b.Rollback)
		})
	}
}

func TestR12cRemainingReadSupport(t *testing.T) {
	cases := map[string][]string{
		"edr/huorong-edr-v1-0":                       {"x-huorong.online_macs.read", "x-huorong.client_details.read"},
		"identity/sangfor-atrust-v3":                 {"x-sangfor.device_details.read", "x-sangfor.user_details.read", "x-sangfor.group_details.read", "x-sangfor.role_details.read", "x-sangfor.resource_details.read", "x-sangfor.directory_details.read"},
		"firewall/threatbook-onesig-v2-5-3-20260321": {"x-threatbook.assets.read", "x-threatbook.asset_groups.read", "x-threatbook.global_blacklist.read", "x-threatbook.global_whitelist.read", "x-threatbook.http_blacklist.read"},
		"firewall/threatbook-onesig-v2-5-3-20250710": {"x-threatbook.assets.read", "x-threatbook.asset_groups.read", "x-threatbook.global_blacklist.read", "x-threatbook.global_whitelist.read", "x-threatbook.http_blacklist.read"},
		"firewall/sangfor-af-v8-0-85":                {"x-sangfor.block_time.read", "x-sangfor.policy_details.read"},
		"firewall/sangfor-af-v8-0-48":                {"x-sangfor.block_time.read", "x-sangfor.policy_details.read"},
	}
	for path, ids := range cases {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors, report.String())
			for _, id := range ids {
				b, ok := runner.Binding(p, id)
				require.True(t, ok, id)
				require.NotEmpty(t, b.Steps)
			}
		})
	}
}

func TestR12cOneSIGRollbackNeverDeletesReplacement(t *testing.T) {
	e, d := r12cDevice(t, "firewall/threatbook-onesig-v2-5-3-20260321")
	r := runner.New(e)
	ctx := context.Background()
	input := map[string]any{"ip": "192.0.2.224", "reason": "fake-r12c-change", "ttl": "1h"}
	state, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	list, err := e.Invoke(ctx, d, "inbound_blacklist.list", map[string]any{"search": input["ip"]})
	require.NoError(t, err)
	id := list.Items[0].(map[string]any)["id"]
	_, err = e.Invoke(ctx, d, "inbound_blacklist.remove", map[string]any{"ids": []any{id}})
	require.NoError(t, err)
	_, err = e.Invoke(ctx, d, "inbound_blacklist.add", map[string]any{"ip": input["ip"]})
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "network.block_ip", state, nil)
	require.Error(t, err, "replacement must remain and require drift review")
	list, err = e.Invoke(ctx, d, "inbound_blacklist.list", map[string]any{"search": input["ip"]})
	require.NoError(t, err)
	require.Len(t, list.Items, 1)
	require.NotEqual(t, id, list.Items[0].(map[string]any)["id"])
}
