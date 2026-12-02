package device_test

import (
	"testing"

	"github.com/JimWen/secfabric/internal/device"
	"github.com/stretchr/testify/require"
)

func TestR16aVendorDemoMetadataRenameDoesNotDuplicateDevice(t *testing.T) {
	f := setup(t)
	input := f.input("Old vendor product name")
	input.Labels = map[string]string{"secfabric.demo": "true", "site": "vendor-demo"}
	require.NoError(t, f.devices.InitializeDemo(f.Context, input))
	before, err := f.devices.List(f.Context, device.Filter{})
	require.NoError(t, err)
	input.Name = "Canonical vendor product name"
	require.NoError(t, f.devices.InitializeDemo(f.Context, input))
	after, err := f.devices.List(f.Context, device.Filter{})
	require.NoError(t, err)
	require.Len(t, after.Items, 1)
	require.Equal(t, before.Items[0].ID, after.Items[0].ID)
	require.Equal(t, input.Name, after.Items[0].Name)
}

func TestR26CMDBDemoRenameRetainsIdentity(t *testing.T) {
	f := setup(t)
	input := f.input("Example CMDB (mock)")
	input.Labels = map[string]string{"secfabric.demo": "true", "site": "cmdb-demo", "vendor": "example"}
	require.NoError(t, f.devices.InitializeDemo(f.Context, input))
	before, err := f.devices.List(f.Context, device.Filter{})
	require.NoError(t, err)
	input.Name = "示例 CMDB（模拟）"
	require.NoError(t, f.devices.InitializeDemo(f.Context, input))
	after, err := f.devices.List(f.Context, device.Filter{})
	require.NoError(t, err)
	require.Len(t, after.Items, 1)
	require.Equal(t, before.Items[0].ID, after.Items[0].ID)
	require.Equal(t, input.Name, after.Items[0].Name)
}

func TestR16aVendorDemoDoesNotMatchRealDevicesOrOtherDemoKinds(t *testing.T) {
	f := setup(t)
	for _, name := range []string{"Real device", "Builtin demo"} {
		input := f.input(name)
		if name == "Builtin demo" {
			input.Labels = map[string]string{"secfabric.demo": "true"}
		}
		_, err := f.devices.Create(f.Context, input)
		require.NoError(t, err)
	}
	input := f.input("Vendor demo")
	input.Labels = map[string]string{"secfabric.demo": "true", "site": "vendor-demo"}
	require.NoError(t, f.devices.InitializeDemo(f.Context, input))
	page, err := f.devices.List(f.Context, device.Filter{})
	require.NoError(t, err)
	require.Len(t, page.Items, 3)
}

func TestR16aVendorDemoRejectsNameOccupiedByOtherDemoKind(t *testing.T) {
	f := setup(t)
	input := f.input("Occupied name")
	input.Labels = map[string]string{"secfabric.demo": "true", "site": "data-demo"}
	_, err := f.devices.Create(f.Context, input)
	require.NoError(t, err)
	input.Labels["site"] = "vendor-demo"
	require.Error(t, f.devices.InitializeDemo(f.Context, input))
	page, err := f.devices.List(f.Context, device.Filter{})
	require.NoError(t, err)
	require.Equal(t, "data-demo", page.Items[0].Labels["site"])
}

func TestR16aVendorDemoRejectsDuplicateIdentityEvenWithMatchingName(t *testing.T) {
	f := setup(t)
	input := f.input("Old name")
	input.Labels = map[string]string{"secfabric.demo": "true", "site": "vendor-demo"}
	_, err := f.devices.Create(f.Context, input)
	require.NoError(t, err)
	input.Name = "Canonical name"
	_, err = f.devices.Create(f.Context, input)
	require.NoError(t, err)
	require.Error(t, f.devices.InitializeDemo(f.Context, input))
}
