package capability

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR22aTicketContracts(t *testing.T) {
	for _, id := range []string{"ticket.create", "ticket.comment", "ticket.update", "ticket.close", "ticket.read"} {
		t.Run(id, func(t *testing.T) {
			d, ok := Lookup(id)
			require.True(t, ok)
			assertFieldTitles(t, d.Input)
			assertFieldTitles(t, d.Output)
			if id == "ticket.read" {
				require.Equal(t, "readonly", d.Kind)
				require.Equal(t, "L0", d.Risk)
				return
			}
			require.Equal(t, "mutation", d.Kind)
			require.Equal(t, "L1", d.Risk)
			b, err := json.Marshal(d)
			require.NoError(t, err)
			var encoded map[string]any
			require.NoError(t, json.Unmarshal(b, &encoded))
			require.Equal(t, "collaboration", encoded["effect"])
			require.Contains(t, d.Input["required"], "reason")
			fields, err := TargetFields(d.Input)
			require.NoError(t, err)
			require.Empty(t, fields)
			require.NotContains(t, d.Input["properties"], "ttl")
		})
	}
}
