package mock_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

var r13aPackages = map[string]int{
	"hillstone-fw-v5-5-r4": 4, "hillstone-fw-v5-5-r6": 4, "hillstone-fw-v5-5-r10": 4,
	"dptech-fw-v4-6-10": 10, "sangfor-af-v8-0-45": 4, "sangfor-af-v8-0-95": 21, "sangfor-af-v8-0-35r1": 4,
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestR13aNativePackagesAndOfflineEvidence(t *testing.T) {
	for name, count := range r13aPackages {
		t.Run(name, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages/firewall", name))
			require.Empty(t, report.Errors, report.String())
			require.GreaterOrEqual(t, len(p.Operations), count)
			require.Contains(t, p.Catalog.Sources, "octobus", "historical source remains after additional vendor documentation")
			require.NotContains(t, p.Catalog.Tags, "需求清单")
			require.Equal(t, "firewall", p.Catalog.Category)
			for _, op := range p.Operations {
				require.Contains(t, op.SourceRef, "octobus@fe5f59b:services/")
			}
			for _, entry := range p.Interfaces {
				require.Equal(t, "confirmed", entry.Status)
				require.NotEmpty(t, entry.Note)
			}
			_, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-r13a-password"})
			require.NoError(t, err)
			result := pkgtest.Run(context.Background(), p, "")
			require.NotEmpty(t, result.Cases)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

func TestR13aGovernedBlockAndGroupLifecycle(t *testing.T) {
	for _, name := range []string{"hillstone-fw-v5-5-r6", "hillstone-fw-v5-5-r10", "dptech-fw-v4-6-10", "sangfor-af-v8-0-35r1", "sangfor-af-v8-0-95"} {
		t.Run(name, func(t *testing.T) {
			e, d := r12cDevice(t, "firewall/"+name)
			d.Config["managed_group"] = "secfabric-deny"
			d.Config["policy_name"] = "secfabric-deny"
			r := runner.New(e)
			ctx := context.Background()
			input := map[string]any{"ip": "203.0.113.66", "reason": "fake-r13a-story", "ttl": "1h"}
			read := func(count int) {
				result, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": input["ip"]}, 0)
				require.NoError(t, err)
				require.Len(t, result.Items, count)
			}
			read(0)
			first, err := r.Apply(ctx, d, "network.block_ip", input, nil)
			require.NoError(t, err)
			require.True(t, first.Verified)
			require.NotNil(t, first.Before)
			read(1)
			repeat, err := r.Apply(ctx, d, "network.block_ip", input, nil)
			require.NoError(t, err)
			_, err = r.Rollback(ctx, d, "network.block_ip", repeat, nil)
			require.NoError(t, err)
			read(1)
			delete(input, "ttl")
			removed, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
			require.NoError(t, err)
			require.True(t, removed.Verified)
			read(0)
			_, err = r.Rollback(ctx, d, "network.unblock_ip", removed, nil)
			require.NoError(t, err)
			read(1)
			_, err = r.Rollback(ctx, d, "network.block_ip", first, nil)
			require.NoError(t, err)
			read(0)
			if _, ok := runner.Binding(d.PackageRef, "network.address_group.add_member"); !ok {
				return
			}
			member := map[string]any{"group": "secfabric-deny", "member": "192.0.2.223", "reason": "fake-r13a-member"}
			added, err := r.Apply(ctx, d, "network.address_group.add_member", member, nil)
			require.NoError(t, err)
			require.True(t, added.Verified)
			deleted, err := r.Apply(ctx, d, "network.address_group.remove_member", member, nil)
			require.NoError(t, err)
			require.True(t, deleted.Verified)
			_, err = r.Rollback(ctx, d, "network.address_group.remove_member", deleted, nil)
			require.NoError(t, err)
			_, err = r.Rollback(ctx, d, "network.address_group.add_member", added, nil)
			require.NoError(t, err)
			member["group"] = "unmanaged"
			_, err = r.Apply(ctx, d, "network.address_group.add_member", member, nil)
			require.Error(t, err)
		})
	}
}

// Empty optional fields change some appliance request semantics; compare the
// entire transmitted object instead of the offline matcher's subset checks.
func TestR13aNativeAddressCreateOmitsUnspecifiedFields(t *testing.T) {
	var sent map[string]any
	wrap := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/ipgroups") {
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				require.NoError(t, json.Unmarshal(body, &sent))
				r.Body = io.NopCloser(bytes.NewReader(body))
			}
			next.ServeHTTP(w, r)
		})
	}
	e, d := r12cDevice(t, "firewall/sangfor-af-v8-0-95", wrap)
	input := map[string]any{"name": "secfabric-new", "ipRanges": []any{map[string]any{"start": "192.0.2.223", "end": "192.0.2.223"}}}
	_, err := e.Invoke(context.Background(), d, "address.create", input)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"name": "secfabric-new", "businessType": "IP", "addressType": "IPV4", "ipRanges": input["ipRanges"]}, sent)
}

func TestR13aRollbackPreservesConcurrentGroupMembers(t *testing.T) {
	for _, name := range []string{"hillstone-fw-v5-5-r6", "hillstone-fw-v5-5-r10", "dptech-fw-v4-6-10"} {
		t.Run(name, func(t *testing.T) {
			e, d := r12cDevice(t, "firewall/"+name)
			d.Config["managed_group"] = "secfabric-deny"
			r := runner.New(e)
			ctx := context.Background()
			first, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.220", "reason": "fake-owned-target", "ttl": "1h"}, nil)
			require.NoError(t, err)
			_, err = r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.221", "reason": "fake-concurrent-target", "ttl": "1h"}, nil)
			require.NoError(t, err)
			_, err = r.Rollback(ctx, d, "network.block_ip", first, nil)
			require.NoError(t, err)
			result, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.221"}, 0)
			require.NoError(t, err)
			require.Len(t, result.Items, 1)
			result, err = r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.220"}, 0)
			require.NoError(t, err)
			require.Empty(t, result.Items)
		})
	}
}

func TestR13aRollbackRejectsChangedBlacklistOwnership(t *testing.T) {
	for _, name := range []string{"sangfor-af-v8-0-35r1", "sangfor-af-v8-0-95"} {
		t.Run(name, func(t *testing.T) {
			e, d := r12cDevice(t, "firewall/"+name)
			ctx := context.Background()
			r := runner.New(e)
			state, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.220", "reason": "fake-owned-target", "ttl": "1h"}, nil)
			require.NoError(t, err)
			input := map[string]any{"url": "192.0.2.220", "type": "BLACK"}
			if strings.HasSuffix(name, "95") {
				input = map[string]any{"targets": []any{"192.0.2.220"}}
			}
			_, err = e.Invoke(ctx, d, "blacklist.delete", input)
			require.NoError(t, err)
			input["description"] = "operator-owned replacement"
			_, err = e.Invoke(ctx, d, "blacklist.create", input)
			require.NoError(t, err)
			_, err = r.Rollback(ctx, d, "network.block_ip", state, nil)
			require.Error(t, err)
			result, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.220"}, 0)
			require.NoError(t, err)
			require.Len(t, result.Items, 1)
			raw, err := json.Marshal(result.Data)
			require.NoError(t, err)
			require.Contains(t, string(raw), "operator-owned replacement")
		})
	}
}

func TestR13aIrreversibleSessionLifecycle(t *testing.T) {
	e, d := r12cDevice(t, "firewall/sangfor-af-v8-0-95")
	ctx := context.Background()
	r := runner.New(e)
	input := map[string]any{"ip": "203.0.113.66", "destination": "10.20.0.10", "protocol": 6, "sourcePort": 45100, "destinationPort": 443, "reason": "fake-session-containment"}
	state, err := r.Apply(ctx, d, "network.session.block", input, nil)
	require.NoError(t, err)
	require.True(t, state.Verified)
	require.NotNil(t, state.Before)
	_, err = r.Rollback(ctx, d, "network.session.block", state, nil)
	require.ErrorContains(t, err, "SF_ROLLBACK_UNAVAILABLE")
}
