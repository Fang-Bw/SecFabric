package nsfocus

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"

	"github.com/stretchr/testify/require"
)

func TestBlockRollbackRejectsSameTargetReplacementIdentity(t *testing.T) {
	s, e, d := fixture(t)
	r := runner.New(e)
	ctx := context.Background()
	state, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.77", "reason": "fake creation A"}, nil)
	require.NoError(t, err)
	original := state.ApplySteps["patch"].(map[string]any)["data"].(map[string]any)["result"].([]any)[0].(map[string]any)["id"].(string)
	s.mu.Lock()
	policy := map[string]any{}
	for k, v := range s.rows[0] {
		if k != "id" {
			policy[k] = v
		}
	}
	s.mu.Unlock()
	_, err = e.Invoke(ctx, d, "policy.delete", map[string]any{"id": original})
	require.NoError(t, err)
	replacement, err := e.Invoke(ctx, d, "policy.create", map[string]any{"policy": policy})
	require.NoError(t, err)
	replacementID := replacement.Data.(map[string]any)["result"].([]any)[0].(map[string]any)["id"].(string)
	require.NotEqual(t, original, replacementID)
	rolled, err := r.Rollback(ctx, d, "network.block_ip", state, nil)
	require.Error(t, err)
	require.True(t, rolled.Drift)
	s.mu.Lock()
	require.Len(t, s.rows, 1)
	require.Equal(t, replacementID, s.rows[0]["id"])
	s.mu.Unlock()
}
func TestBlockRollbackRequiresPersistedCreationReceipt(t *testing.T) {
	for _, mode := range []string{"missing-step", "missing-data", "empty-data"} {
		t.Run(mode, func(t *testing.T) {
			_, e, d := fixture(t)
			r := runner.New(e)
			ctx := context.Background()
			state, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.77", "reason": "fake missing receipt"}, nil)
			require.NoError(t, err)
			switch mode {
			case "missing-step":
				delete(state.ApplySteps, "patch")
			case "missing-data":
				delete(state.ApplySteps["patch"].(map[string]any), "data")
			case "empty-data":
				state.ApplySteps["patch"].(map[string]any)["data"] = map[string]any{}
			}
			rolled, err := r.Rollback(ctx, d, "network.block_ip", state, nil)
			require.Error(t, err)
			require.True(t, rolled.Drift)
			current, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.77"}, 0)
			require.NoError(t, err)
			require.Len(t, current.Items, 1)
		})
	}
}
