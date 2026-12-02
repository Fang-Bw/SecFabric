package query_test

import (
	"testing"

	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestCustomReadonlyCapabilityImportQueryAndActiveLifecycle(t *testing.T) {
	f := setup(t)
	imported, err := f.registry.Import(f.Context, testutil.CustomPackage(t, "2.0.0", "string"))
	require.NoError(t, err)
	_, err = f.devices.Switch(f.Context, f.ids[0], device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "2.0.0"})
	require.NoError(t, err)
	request := query.Request{Capability: "x-secfabric.logs.read", Selector: query.Selector{DeviceIDs: []int64{f.ids[0]}}, Input: map[string]any{"filter": "test"}}
	result, err := f.q.Execute(f.Context, request)
	require.NoError(t, err)
	require.Equal(t, 1, result.Summary.OK)
	require.Len(t, result.Results[0].Data.(map[string]any)["items"], 2)
	entries, err := f.q.Capabilities(f.Context)
	require.NoError(t, err)
	found := false
	for _, entry := range entries {
		if entry.ID == request.Capability {
			found = true
			require.Equal(t, "Read logs", entry.Title["en"])
			require.Equal(t, 1, entry.DeviceCount)
		}
	}
	require.True(t, found)
	request.Input["filter"] = 7
	_, err = f.q.Execute(f.Context, request)
	var executionError *executor.Error
	require.ErrorAs(t, err, &executionError)
	require.Equal(t, "SF_INPUT_INVALID", executionError.Code)
	_, err = f.registry.SetStatus(f.Context, imported.Package.ID, "disabled")
	require.NoError(t, err)
	request.Input = nil
	_, err = f.q.Execute(f.Context, request)
	require.ErrorAs(t, err, &executionError)
	require.Equal(t, "SF_CAPABILITY_NOT_FOUND", executionError.Code)
	entries, err = f.q.Capabilities(f.Context)
	require.NoError(t, err)
	for _, entry := range entries {
		require.NotEqual(t, request.Capability, entry.ID)
	}
	_, err = f.registry.SetStatus(f.Context, imported.Package.ID, "active")
	require.NoError(t, err)
	result, err = f.q.Execute(f.Context, request)
	require.NoError(t, err)
	require.Equal(t, 1, result.Summary.OK)
}
