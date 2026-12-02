package mock_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func m1Device(t *testing.T, path string, handler ...http.Handler) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load(filepath.Join("../../packages", path))
	require.Empty(t, report.Errors, report.String())
	h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-m1-password"})
	require.NoError(t, err)
	var upstream http.Handler = h
	if len(handler) > 0 {
		upstream = handler[0]
	}
	s := httptest.NewServer(upstream)
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: "m1-inventory", PackageRef: p,
		Config: map[string]any{"base_url": s.URL, "username": "demo", "tls_verify": false, "interface_verified": true, "block_group_enforced": true, "block_group_uuid": "story-deny", "device_type": "api", "auth_token": "CMCC_NFV"},
		Secret: map[string]any{"username": "demo", "password": "fake-m1-password", "authorization": "fake-m1-password-session"},
	}
}

func TestM1InventoryDatasets(t *testing.T) {
	for _, tc := range []struct {
		path, dataset string
		rows, pages   int
	}{
		{"firewall/sangfor-af-v8-0-35r1", "config-blacklist", 51, 2},
		{"firewall/sangfor-af-v8-0-48", "config-blacklist", 51, 2},
		{"firewall/sangfor-af-v8-0-85", "config-blacklist", 51, 2},
		{"firewall/sangfor-af-v8-0-95", "config-blacklist", 51, 2},
		{"firewall/qianxin-secgate3600-v3-6-6-0", "config-blacklist", 2, 1},
		{"waf/nsfocus-waf-v6-0-7", "config-policy", 2, 1},
	} {
		t.Run(tc.path, func(t *testing.T) {
			m1AssertDataset(t, tc.path, tc.dataset, tc.rows, tc.pages)
		})
	}
}

func m1AssertDataset(t *testing.T, path, dataset string, rows, pages int) {
	t.Helper()
	e, d := m1Device(t, path)
	ds, ok := d.PackageRef.Dataset(dataset)
	require.True(t, ok)
	ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 8, 4, 0, 0, 0, time.UTC))
	result, err := e.Invoke(ctx, d, ds.Operation, nil, executor.WithLimit(5000))
	require.NoError(t, err)
	require.Len(t, result.Items, rows)
	require.Equal(t, pages, result.Pages)
	seen := map[string]bool{}
	for _, raw := range result.Items {
		row, err := ds.Normalize(ctx, raw)
		require.NoError(t, err)
		encoded, err := json.Marshal(row)
		require.NoError(t, err)
		require.NotContains(t, seen, string(encoded), "no duplicate page rows")
		seen[string(encoded)] = true
	}
	read, err := runner.New(e).Execute(ctx, d, "blocklist.read", map[string]any{"target": "203.0.113.66"}, 0)
	require.NoError(t, err)
	require.Empty(t, read.Items, "the response story target must remain absent")
}

func TestM1RemovalRestoresState(t *testing.T) {
	for _, path := range []string{
		"firewall/sangfor-af-v8-0-35r1", "firewall/sangfor-af-v8-0-48", "firewall/sangfor-af-v8-0-85", "firewall/sangfor-af-v8-0-95",
		"firewall/qianxin-secgate3600-v3-6-6-0", "waf/nsfocus-waf-v6-0-7", "waf/dbappsecurity-mingyu-waf",
	} {
		t.Run(path, func(t *testing.T) {
			e, d := m1Device(t, path)
			r, ctx := runner.New(e), context.Background()
			input := map[string]any{"ip": "198.51.100.201", "reason": "fake M1 restore test"}
			_, err := r.Plan(ctx, d, "network.unblock_ip", input)
			require.NoError(t, err)
			state, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
			require.NoError(t, err)
			require.True(t, state.Verified)
			require.True(t, m1Wrote(d.PackageRef, state.Steps), "remove must send a mutation")
			absent, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
			require.NoError(t, err)
			require.False(t, m1Wrote(d.PackageRef, absent.Steps), "absent target stays idempotent")
			restored, err := r.Rollback(ctx, d, "network.unblock_ip", state, nil)
			require.NoError(t, err)
			require.True(t, m1Wrote(d.PackageRef, restored.RollbackSteps))
			again, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
			require.NoError(t, err)
			require.True(t, m1Wrote(d.PackageRef, again.Steps), "restored object is actually present")
			d.Config["interface_verified"] = false
			_, err = r.Plan(ctx, d, "network.unblock_ip", input)
			require.Error(t, err, "mock inventory cannot bypass precheck")
		})
	}
}

func m1Wrote(p *pkgspec.Package, steps []runner.StepRecord) bool {
	for _, step := range steps {
		op, _ := p.Operation(step.Operation)
		if step.Status == "succeeded" && op.Kind == "mutation" {
			return true
		}
	}
	return false
}

func TestM1ReadonlyInventory(t *testing.T) {
	for _, tc := range []struct {
		path, capability string
		input            map[string]any
	}{
		{"ids-ips/nsfocus-nips-v5-6-r11", "blocklist.read", nil},
		{"ids-ips/venus-ips-v6079", "blocklist.read", nil},
		{"waf/venus-maf", "x-venus.sites.read", map[string]any{"page_size": 2}},
		{"waf/dbappsecurity-mingyu-waf", "blocklist.read", nil},
	} {
		t.Run(tc.path, func(t *testing.T) {
			e, d := m1Device(t, tc.path)
			result, err := runner.New(e).Execute(context.Background(), d, tc.capability, tc.input, 0)
			require.NoError(t, err)
			require.GreaterOrEqual(t, len(result.Items), 2)
		})
	}
}

func TestM1MingyuAllowlistRefusesWrites(t *testing.T) {
	h, err := mock.New("waf/dbappsecurity-mingyu-waf-allowlist", mock.Options{Seed: 42, Credential: "fake-m1-password"})
	require.NoError(t, err)
	e, d := m1Device(t, "waf/dbappsecurity-mingyu-waf", h)
	r, ctx := runner.New(e), context.Background()
	result, err := r.Execute(ctx, d, "allowlist.read", nil, 0)
	require.NoError(t, err)
	require.Len(t, result.Items, 2)
	for _, cap := range []string{"network.block_ip", "network.unblock_ip"} {
		state, err := r.Apply(ctx, d, cap, map[string]any{"ip": "198.51.100.201", "reason": "fake M1 unsafe overlap"}, nil)
		require.Error(t, err)
		require.False(t, m1Wrote(d.PackageRef, state.Steps))
	}
}

func TestM1HistoricalFixturesRemainCLIOnly(t *testing.T) {
	for _, path := range []string{
		"firewall/sangfor-af-v8-0-35r1", "firewall/sangfor-af-v8-0-48", "firewall/sangfor-af-v8-0-85", "firewall/sangfor-af-v8-0-95",
		"waf/nsfocus-waf-v6-0-7", "waf/dbappsecurity-mingyu-waf",
	} {
		t.Run(path, func(t *testing.T) {
			_, err := mock.New(path, mock.Options{Seed: 42, Credential: "fake-m1-legacy"})
			require.NoError(t, err, "old CLI identity remains usable")
			require.Nil(t, m1Definition(t, path).Demo, "only the package-selected inventory opts into demo")
		})
	}
}

func TestM1HistoricalDemoIdentitiesStayPopulated(t *testing.T) {
	for _, path := range []string{"firewall/qianxin-secgate3600-v3-6-6-0", "ids-ips/nsfocus-nips-v5-6-r11", "ids-ips/venus-ips-v6079"} {
		t.Run(path, func(t *testing.T) {
			e, d := m1Device(t, path)
			require.Equal(t, path, d.PackageRef.Catalog.Mock, "existing demo identities remain catalog-selected")
			require.NotNil(t, m1Definition(t, path).Demo)
			result, err := runner.New(e).Execute(context.Background(), d, "blocklist.read", nil, 0)
			require.NoError(t, err)
			require.GreaterOrEqual(t, len(result.Items), 2)
		})
	}
}

func m1Definition(t *testing.T, id string) mock.Definition {
	t.Helper()
	for _, definition := range mock.List() {
		if definition.ID == id {
			return definition
		}
	}
	t.Fatalf("missing mock definition %s", id)
	return mock.Definition{}
}
