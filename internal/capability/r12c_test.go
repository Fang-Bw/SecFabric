package capability

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR12cMutationContracts(t *testing.T) {
	for _, id := range []string{"network.address_group.add_member", "network.address_group.remove_member", "identity.session.kickout", "network.session.block", "endpoint.scan"} {
		t.Run(id, func(t *testing.T) {
			d, ok := Lookup(id)
			require.True(t, ok)
			require.Equal(t, "mutation", d.Kind)
			require.NotEmpty(t, d.Title["zh"])
			require.NotEmpty(t, d.Title["en"])
			assertFieldTitles(t, d.Input)
			assertFieldTitles(t, d.Output)
			fields, err := TargetFields(d.Input)
			require.NoError(t, err)
			require.NotEmpty(t, fields)
			if id == "identity.session.kickout" || id == "network.session.block" {
				require.Equal(t, "L2", d.Risk)
			} else {
				require.Equal(t, "L1", d.Risk)
			}
		})
	}
}
