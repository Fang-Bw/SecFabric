package mock_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

// Catch empty registered inventories and sample inputs that select only an
// absent story target. The audit executes the package against a fresh server.
func TestM2CoreReadCoverage(t *testing.T) {
	for _, path := range []string{
		"ndr/chaitin-answer-platform-v25-05-001",
		"firewall/threatbook-onesig-v2-5-3-20250710",
		"firewall/threatbook-onesig-v2-5-3-20260321",
		"hids/qingteng-hids-v3-4",
	} {
		t.Run(path, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, report.Errors, report.String())
			result := mockaudit.AuditPackage(context.Background(), catalog.Entry{}, p)
			for _, check := range result.Checks {
				if check.Kind == "readonly" || check.Kind == "dataset" || check.Kind == "probe" {
					require.Equal(t, "ok", check.Status, "%s: %+v", check.ID, check)
				}
			}
		})
	}
}

func TestM2CoreRemovalNeedsManagedState(t *testing.T) {
	for _, path := range []string{"waf/chaitin-safeline-v1-0-0", "firewall/threatbook-onesig-v2-5-3-20250710", "firewall/threatbook-onesig-v2-5-3-20260321"} {
		t.Run(path, func(t *testing.T) {
			e, d := r12cDevice(t, path)
			r := runner.New(e)
			ctx := context.Background()
			input := map[string]any{"ip": "192.0.2.223", "reason": "fake M2 lifecycle", "ttl": "1h"}
			before, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": input["ip"]}, 0)
			require.NoError(t, err)
			require.Empty(t, before.Items, "story target must start absent")
			_, err = r.Plan(ctx, d, "network.block_ip", input)
			require.NoError(t, err)
			added, err := r.Apply(ctx, d, "network.block_ip", input, nil)
			require.NoError(t, err)
			require.True(t, added.Verified)
			delete(input, "ttl")
			_, err = r.Plan(ctx, d, "network.unblock_ip", input)
			require.NoError(t, err)
			removed, err := r.Apply(ctx, d, "network.unblock_ip", input, nil)
			require.NoError(t, err)
			require.True(t, removed.Verified)
			m2CoreMutationRan(t, d.PackageRef, removed.Steps)
			restored, err := r.Rollback(ctx, d, "network.unblock_ip", removed, nil)
			require.NoError(t, err)
			m2CoreMutationRan(t, d.PackageRef, restored.RollbackSteps)
			after, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": input["ip"]}, 0)
			require.NoError(t, err)
			require.Len(t, after.Items, 1)
			_, err = r.Apply(ctx, d, "network.unblock_ip", input, nil)
			require.NoError(t, err)
			after, err = r.Execute(ctx, d, "blocklist.read", map[string]any{"target": input["ip"]}, 0)
			require.NoError(t, err)
			require.Empty(t, after.Items)
		})
	}
}

func m2CoreMutationRan(t *testing.T, p *pkgspec.Package, steps []runner.StepRecord) {
	t.Helper()
	for _, step := range steps {
		op, ok := p.Operation(step.Operation)
		if ok && op.Kind == "mutation" && step.Status == "succeeded" {
			return
		}
	}
	t.Fatalf("no successful mutation in %+v", steps)
}

func TestM2SafelineGroupRemovalRestoresMember(t *testing.T) {
	e, d := r12cDevice(t, "waf/chaitin-safeline-v1-0-0")
	r := runner.New(e)
	ctx := context.Background()
	input := map[string]any{"group": "17", "member": "192.0.2.223", "reason": "fake M2 group lifecycle"}
	before, err := r.Execute(ctx, d, "blocklist.read", nil, 0)
	require.NoError(t, err)
	require.Empty(t, before.Items, "the incident group intentionally starts empty")
	_, err = r.Plan(ctx, d, "network.address_group.add_member", input)
	require.NoError(t, err)
	added, err := r.Apply(ctx, d, "network.address_group.add_member", input, nil)
	require.NoError(t, err)
	require.True(t, added.Verified)
	_, err = r.Plan(ctx, d, "network.address_group.remove_member", input)
	require.NoError(t, err)
	removed, err := r.Apply(ctx, d, "network.address_group.remove_member", input, nil)
	require.NoError(t, err)
	require.True(t, removed.Verified)
	m2CoreMutationRan(t, d.PackageRef, removed.Steps)
	restored, err := r.Rollback(ctx, d, "network.address_group.remove_member", removed, nil)
	require.NoError(t, err)
	m2CoreMutationRan(t, d.PackageRef, restored.RollbackSteps)
	after, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": input["member"]}, 0)
	require.NoError(t, err)
	require.Len(t, after.Items, 1)
	_, err = r.Rollback(ctx, d, "network.address_group.add_member", added, nil)
	require.NoError(t, err)
	after, err = r.Execute(ctx, d, "blocklist.read", nil, 0)
	require.NoError(t, err)
	require.Empty(t, after.Items)
}
