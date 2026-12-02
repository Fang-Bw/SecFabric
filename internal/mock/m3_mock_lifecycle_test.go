package mock_test

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/stretchr/testify/require"
)

func TestM3DemoStatefulUnblockRestoresOriginalEntry(t *testing.T) {
	e, d := m3Device(t, "demo/demo-firewall")
	r := runner.New(e)
	ctx := context.Background()
	input := map[string]any{"ip": "192.0.2.223", "reason": "M3 lifecycle", "ttl": "1h"}
	require.Empty(t, m3Invoke(t, e, d, "blocklist.list", nil).Items)
	plan, err := r.Plan(ctx, d, "network.block_ip", input)
	require.NoError(t, err)
	require.Equal(t, "planned", plan.Status)
	block, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	require.True(t, block.Verified)
	original := m3Invoke(t, e, d, "blocklist.list", nil).Items
	require.Len(t, original, 1)
	delete(input, "ttl")
	_, err = r.Plan(ctx, d, "network.unblock_ip", input)
	require.NoError(t, err)
	unblock, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
	require.NoError(t, err)
	require.True(t, unblock.Verified)
	m3ActualMutation(t, d, unblock.Steps)
	require.Empty(t, m3Invoke(t, e, d, "blocklist.list", nil).Items)
	restored, err := r.Rollback(ctx, d, "network.unblock_ip", unblock, nil)
	require.NoError(t, err)
	m3ActualMutation(t, d, restored.RollbackSteps)
	require.Equal(t, original, m3Invoke(t, e, d, "blocklist.list", nil).Items, "expiry and comment must survive rollback")
	_, err = r.Rollback(ctx, d, "network.block_ip", block, nil)
	require.NoError(t, err)
	require.Empty(t, m3Invoke(t, e, d, "blocklist.list", nil).Items)
}

func m3ActualMutation(t *testing.T, d executor.Device, steps []runner.StepRecord) {
	t.Helper()
	count := 0
	for _, step := range steps {
		operation, _ := d.PackageRef.Operation(step.Operation)
		if operation.Kind == "mutation" && step.Status == "succeeded" {
			count++
		}
	}
	require.Positive(t, count, "at least one write must reach the executor")
}

func TestM3HuaweiInventoryUnblockRestoresOwnedRule(t *testing.T) {
	e, d := m3DeviceWithMock(t, "waf/huaweicloud-waf", "waf/huaweicloud-waf-inventory")
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 17
		}
	}
	r := runner.New(e)
	ctx := context.Background()
	read := func(target string) []any {
		result, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": target}, 0)
		require.NoError(t, err)
		return result.Items
	}
	require.Empty(t, read("203.0.113.66"), "story target must start unblocked")
	allow, err := r.Execute(ctx, d, "allowlist.read", map[string]any{"target": "203.0.113.66"}, 0)
	require.NoError(t, err)
	require.Empty(t, allow.Items, "story target must not be pre-allowed")
	before := read("192.0.2.240")
	require.Len(t, before, 1)
	input := map[string]any{"ip": "192.0.2.240", "reason": "M3 inventory unblock"}
	d.Config["interface_verified"] = false
	_, err = r.Plan(ctx, d, "network.unblock_ip", input)
	require.ErrorContains(t, err, "SF_PRECHECK_FAILED")
	require.Equal(t, before, read("192.0.2.240"))
	d.Config["interface_verified"] = true
	_, err = r.Plan(ctx, d, "network.unblock_ip", input)
	require.NoError(t, err)
	removed, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
	require.NoError(t, err)
	require.True(t, removed.Verified)
	m3ActualMutation(t, d, removed.Steps)
	require.Empty(t, read("192.0.2.240"))
	restored, err := r.Rollback(ctx, d, "network.unblock_ip", removed, nil)
	require.NoError(t, err)
	m3ActualMutation(t, d, restored.RollbackSteps)
	after := read("192.0.2.240")
	require.Len(t, after, 1)
	oldRule := before[0].(map[string]any)["raw"].(map[string]any)
	newRule := after[0].(map[string]any)["raw"].(map[string]any)
	for _, field := range []string{"name", "addr", "description", "white"} {
		require.Equal(t, oldRule[field], newRule[field], field)
	}
}

func TestM3HuaweiInventoryReadCoverage(t *testing.T) {
	e, d := m3DeviceWithMock(t, "waf/huaweicloud-waf", "waf/huaweicloud-waf-inventory")
	for i := range d.PackageRef.Operations {
		if d.PackageRef.Operations[i].Pagination != nil {
			d.PackageRef.Operations[i].Pagination.PageSize = 17
		}
	}
	m3Invoke(t, e, d, d.PackageRef.Probe.Operation, d.PackageRef.Probe.Input)
	for _, ds := range d.PackageRef.Datasets {
		result := m3Invoke(t, e, d, ds.Operation, nil)
		require.NotEmpty(t, result.Items, ds.ID)
		for _, raw := range result.Items {
			_, err := ds.Normalize(context.Background(), raw)
			require.NoError(t, err, ds.ID)
		}
	}
	r := runner.New(e)
	allow, err := r.Execute(context.Background(), d, "allowlist.read", nil, 0)
	require.NoError(t, err)
	require.Len(t, allow.Items, 2)
	rules, err := r.Execute(context.Background(), d, "waf.rule.read", map[string]any{"siteId": "fake-site-00"}, 0)
	require.NoError(t, err)
	require.Len(t, rules.Items, 63)
}
