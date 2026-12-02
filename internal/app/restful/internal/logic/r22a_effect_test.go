package logic

import (
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/app/restful/internal/types"
	"github.com/stretchr/testify/require"
)

func TestR22aWireContractRetainsCollaborationEffect(t *testing.T) {
	for _, effect := range []string{"collaboration", ""} {
		t.Run(effect, func(t *testing.T) {
			entry := map[string]any{"id": "ticket.create", "capability": "ticket.create"}
			if effect != "" {
				entry["effect"] = effect
			}
			capabilities, err := convert[types.CapabilitiesResponse](map[string]any{"items": []any{entry}}, nil)
			require.NoError(t, err)
			entry["id"] = 42
			detail, err := convert[types.ChangeDetail](entry, nil)
			require.NoError(t, err)
			assertWireEffect(t, capabilities.Items[0], effect)
			assertWireEffect(t, detail, effect)
		})
	}
}

func assertWireEffect(t *testing.T, result any, effect string) {
	t.Helper()
	raw, err := json.Marshal(result)
	require.NoError(t, err)
	var wire map[string]any
	require.NoError(t, json.Unmarshal(raw, &wire))
	if effect == "" {
		require.NotContains(t, wire, "effect")
		return
	}
	require.Equal(t, "collaboration", wire["effect"])
}
