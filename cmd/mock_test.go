package cmd

import (
	"bytes"
	"context"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestMockCLIUsesCatalogIDAndFaults(t *testing.T) {
	command := mockCommand()
	require.NotNil(t, command.Flags().Lookup("fault"))
	var out bytes.Buffer
	command.SetOut(&out)
	command.SetErr(&out)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	command.SetArgs([]string{"demo/demo-firewall", "--seed", "42", "--fault", "none"})
	require.NoError(t, command.ExecuteContext(ctx))
	require.Contains(t, out.String(), "Mock demo/demo-firewall: http://127.0.0.1:")
}
func TestMockCLIRejectsUnknownFaultAndExternalListener(t *testing.T) {
	for _, args := range [][]string{{"hids", "--fault", "invalid"}, {"hids", "--listen", "0.0.0.0:0"}, {"missing"}} {
		c := mockCommand()
		c.SetArgs(args)
		c.SetOut(&bytes.Buffer{})
		c.SetErr(&bytes.Buffer{})
		err := c.Execute()
		require.Error(t, err)
		require.False(t, strings.Contains(err.Error(), "address already in use"))
	}
}
