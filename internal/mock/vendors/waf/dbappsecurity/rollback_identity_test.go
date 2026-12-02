package dbappsecurity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
	original := state.ApplySteps["patch"].(map[string]any)["data"].(map[string]any)["_pk"].(string)
	_, err = e.Invoke(ctx, d, "block.delete", map[string]any{"id": original})
	require.NoError(t, err)
	s.mu.Lock()
	require.Empty(t, s.blocks)
	s.mu.Unlock()
	rule := map[string]any{"name": "secfabric-192.0.2.77", "description": "secfabric:managed", "effect_time_range": "", "cond_suites": []any{map[string]any{"cond_terms": []any{map[string]any{"field": "sip", "operator": "exact match", "operand": []any{"192.0.2.77"}, "neg": false}}}}, "action": map[string]any{"name": "deny"}, "adapt_new_app": "all_apps", "apps": []any{}, "enable": true}
	replacement, err := e.Invoke(ctx, d, "block.create", map[string]any{"rule": rule})
	require.NoError(t, err)
	replacementID := replacement.Data.(map[string]any)["_pk"].(string)
	require.NotEqual(t, original, replacementID)
	rolled, err := r.Rollback(ctx, d, "network.block_ip", state, nil)
	require.Error(t, err)
	require.True(t, rolled.Drift)
	s.mu.Lock()
	require.Len(t, s.blocks, 1)
	require.Equal(t, replacementID, s.blocks[0]["_pk"])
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

func TestBlockDoesNotVerifyWithoutCreationReceipt(t *testing.T) {
	s, e, d := fixture(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		recorded := httptest.NewRecorder()
		s.ServeHTTP(recorded, req)
		payload := recorded.Body.Bytes()
		if req.Method == http.MethodPost && req.URL.Path == "/api/v1/security/basic_rules/" {
			var body map[string]any
			if json.Unmarshal(payload, &body) != nil {
				t.Error("invalid synthetic JSON response")
				return
			}
			delete(body["data"].(map[string]any), "_pk")
			var err error
			payload, err = json.Marshal(body)
			if err != nil {
				t.Error(err)
				return
			}
		}
		for key, values := range recorded.Header() {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(recorded.Code)
		_, _ = w.Write(payload)
	}))
	defer upstream.Close()
	d.Config["base_url"] = upstream.URL
	r := runner.New(e)
	ctx := context.Background()
	state, err := r.Apply(ctx, d, "network.block_ip", map[string]any{"ip": "192.0.2.77", "reason": "fake lost creation receipt"}, nil)
	require.Error(t, err)
	require.False(t, state.Verified)
	require.True(t, state.Drift)
	current, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.77"}, 0)
	require.NoError(t, err)
	require.Len(t, current.Items, 1, "unproven creation must not be deleted")
}
