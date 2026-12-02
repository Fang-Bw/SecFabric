package oapi

import (
	"testing"

	"github.com/JimWen/secfabric/internal/capability"
	"github.com/stretchr/testify/require"
)

func TestR22aCollaborationNormalizationContract(t *testing.T) {
	d, ok := capability.Lookup("ticket.create")
	require.True(t, ok)
	declaration := normalizationDeclaration(d)
	envelope := declaration["envelopeFields"].(map[string]any)
	require.Contains(t, envelope["ttl"], "SF_GUARD_TTL")
	require.Contains(t, declaration["governance"], "collaboration")
	require.NotContains(t, declaration["governance"], "normalizes targets")
	device, _ := capability.Lookup("network.block_ip")
	require.Contains(t, normalizationDeclaration(device)["envelopeFields"].(map[string]any)["ttl"], "24h")
	doc, err := Document(capability.List())
	require.NoError(t, err)
	components := obj(obj(doc["components"])["schemas"])
	for _, id := range []string{"ticket.create", "ticket.comment", "ticket.update", "ticket.close", "ticket.read"} {
		require.Contains(t, components, id+".input")
		require.Contains(t, components, id+".output")
	}
}
