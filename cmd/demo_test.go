package cmd

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDemoBatchFlagsPreserveDefaults(t *testing.T) {
	command := demoCommand()
	count, err := command.Flags().GetInt("devices")
	require.NoError(t, err)
	require.Equal(t, 3, count)
	faulty, err := command.Flags().GetInt("fault-device")
	require.NoError(t, err)
	require.Equal(t, 3, faulty)
	require.NoError(t, command.Flags().Set("devices", "100"))
	require.NoError(t, command.Flags().Set("fault-device", "0"))
	require.Nil(t, serveCommand().Flags().Lookup("devices"))
}

func TestDemoRejectsInvalidFlagsBeforeOpeningMetadata(t *testing.T) {
	for _, flags := range [][]string{{"--devices", "0"}, {"--devices", "1001"}, {"--devices", "1", "--fault-device", "3"}, {"--fault-device", "-1"}} {
		command := demoCommand()
		command.SilenceUsage, command.SilenceErrors = true, true
		command.SetArgs(flags)
		require.Error(t, command.Execute())
	}
}

func TestDemoDataSearchHint(t *testing.T) {
	require.Contains(t, demoInstructions(true), "/data-search")
	require.Contains(t, demoInstructions(true), "event/process_start")
	require.Contains(t, demoInstructions(true), "host_ip=10.20.0.10 pname=curl")
	require.NotContains(t, demoInstructions(false), "event/process_start")
}

func TestDemoInstructionsUseCurrentMenuPaths(t *testing.T) {
	require.Contains(t, demoInstructions(false), "数据查询 › 能力查询")
	require.Contains(t, demoInstructions(true), "数据查询 › 数据检索")
}

func TestDemoVendorsOptIn(t *testing.T) {
	command := demoCommand()
	enabled, err := command.Flags().GetBool("vendors")
	require.NoError(t, err)
	require.False(t, enabled)
	require.NoError(t, command.Flags().Set("vendors", "true"))
	require.Nil(t, serveCommand().Flags().Lookup("vendors"))
}
