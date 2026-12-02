package f5

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"

	"github.com/stretchr/testify/require"
)

func TestUnblockCannotClaimRestorationOfUnobservedExceptionFields(t *testing.T) {
	s, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	_, err := e.Invoke(ctx, d, "exception.block", map[string]any{"ip": "192.0.2.77", "description": "operator note requiring preservation"})
	require.NoError(t, err)
	s.mu.Lock()
	s.rows[0]["unobservedVendorOption"] = "operator-controlled"
	s.mu.Unlock()
	b, ok := runner.Binding(d.PackageRef, "network.unblock_ip")
	require.True(t, ok)
	require.Equal(t, "L2", b.Risk)
	require.NotEmpty(t, b.Irreversible)
	require.Empty(t, b.Rollback)
	require.NotNil(t, b.Snapshot)
	require.NotNil(t, b.Verify)
	state, err := r.Apply(ctx, d, "network.unblock_ip", map[string]any{"ip": "192.0.2.77", "reason": "explicit irreversible removal"}, nil)
	require.NoError(t, err)
	require.True(t, state.Verified)
	_, err = r.Rollback(ctx, d, "network.unblock_ip", state, nil)
	require.ErrorContains(t, err, "SF_ROLLBACK_UNAVAILABLE")
	s.mu.Lock()
	require.Empty(t, s.rows)
	s.mu.Unlock()
	_, err = r.Plan(ctx, d, "network.unblock_ip", map[string]any{"ip": "192.0.2.77", "reason": "TTL cannot imply restoration", "ttl": "1h"})
	require.Error(t, err)
}
