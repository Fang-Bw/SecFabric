package sangfor

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func TestPackagesEvidenceAndOfflineCases(t *testing.T) {
	for _, version := range []string{"85", "48"} {
		t.Run(version, func(t *testing.T) {
			p, report := pkgspec.Load("../../../../../packages/firewall/sangfor-af-v8-0-" + version)
			require.Empty(t, report.Errors)
			for _, id := range []string{"config-blacklist", "config-address-group", "config-policy", "event-network-session"} {
				_, ok := p.Dataset(id)
				require.True(t, ok, "missing factual dataset %s", id)
			}
			for _, in := range p.Interfaces {
				require.Equal(t, "confirmed", in.Status, in.Operation)
				require.NotEmpty(t, in.Note, in.Operation)
			}
			result := pkgtest.Run(context.Background(), p, "")
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}

func TestPackagesAgainstVendorMock(t *testing.T) {
	for _, v := range []string{"85", "48"} {
		t.Run(v, func(t *testing.T) {
			p, report := pkgspec.Load("../../../../../packages/firewall/sangfor-af-v8-0-" + v)
			require.Empty(t, report.Errors)
			fixture := New(42, "fake-test-password").(*server)
			fixture.entries = append(fixture.entries, entry("192.0.2.89", "BLACK"))
			upstream := httptest.NewServer(fixture)
			defer upstream.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: "af-" + v, PackageRef: p, Config: map[string]any{"base_url": upstream.URL, "username": "demo", "block_group_uuid": "story-deny", "block_group_enforced": true, "interface_verified": true}, Secret: map[string]any{"password": "fake-test-password"}}
			ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC))
			for _, ds := range p.Datasets {
				result, err := e.Invoke(ctx, d, ds.Operation, nil, executor.WithLimit(5000))
				require.NoError(t, err, ds.ID)
				require.NotEmpty(t, result.Items, ds.ID)
				for _, raw := range result.Items {
					_, err := ds.Normalize(ctx, raw)
					require.NoError(t, err, ds.ID)
				}
				if ds.ID == "config-address-group" {
					require.Len(t, result.Items, 61)
					require.Equal(t, 2, result.Pages)
				}
			}
			query := runner.New(e)
			for _, cap := range []string{"device.health", "blocklist.read", "allowlist.read", "network.address_group.read", "network.policy.read"} {
				_, err := query.Execute(ctx, d, cap, nil, 0)
				require.NoError(t, err, cap)
			}
			state, err := query.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.88", "reason": "offline lifecycle test"}, nil)
			require.NoError(t, err)
			require.True(t, state.Verified)
			_, err = query.Rollback(ctx, d, "network.block_ip", state, nil)
			require.NoError(t, err)
			result, err := query.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.88"}, 0)
			require.NoError(t, err)
			require.Empty(t, result.Data.(map[string]any)["items"])
		})
	}
}
