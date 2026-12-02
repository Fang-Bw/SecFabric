package demo_test

import (
	"bytes"
	"context"
	"fmt"
	examples "github.com/JimWen/secfabric/examples/packages"
	"regexp"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/demo"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR26BuiltinDemoNamesFollowVendorProductFormat(t *testing.T) {
	f := testutil.Setup(t)
	reg, devices, exec, _ := batchServices(t, f)
	sim, err := demo.StartWithOptions(f.Context, reg, devices, exec, demo.Options{Devices: 3, DataSources: true})
	require.NoError(t, err)
	t.Cleanup(sim.Close)
	page, err := devices.List(f.Context, device.Filter{})
	require.NoError(t, err)
	require.Equal(t, 9, page.Total)
	for _, d := range page.Items {
		require.True(t, strings.HasPrefix(d.Name, "secfabric ") && strings.HasSuffix(d.Name, "（模拟）"), d.Name)
	}
}

func TestDemoInitializesThreeDevicesAndRestartsIdempotently(t *testing.T) {
	exerciseDemo(t, testutil.Setup(t))
}

func TestPostgresDemoPackagesDevicesAndQuery(t *testing.T) {
	exerciseDemo(t, testutil.Postgres(t))
}

func exerciseDemo(t *testing.T, f testutil.Metadata) {
	t.Helper()
	reg := registry.New(f.DB, f.Auth, true)
	key, err := secret.New(bytes.Repeat([]byte{10}, 32))
	require.NoError(t, err)
	exec := executor.New(executor.Options{})
	defer exec.Close()
	devices := device.New(f.DB, f.Auth, reg, key, exec)
	queries := query.New(f.DB, f.Auth, devices, exec, query.Options{})
	for i := 0; i < 2; i++ {
		sim, err := demo.Start(f.Context, reg, devices, exec)
		require.NoError(t, err)
		page, err := devices.List(f.Context, device.Filter{})
		require.NoError(t, err)
		require.Equal(t, 3, page.Total)
		result, err := queries.Execute(f.Context, query.Request{Capability: "blocklist.read"})
		require.NoError(t, err)
		require.Equal(t, 2, result.Summary.OK)
		require.Equal(t, 1, result.Summary.Failed)
		require.True(t, result.Partial)
		for _, r := range result.Results {
			if r.Status == "ok" {
				require.NotEmpty(t, r.Data.(map[string]any)["items"])
			}
		}
		sim.Close()
	}
}

func TestDemoBatchOptionsControlCountAndFault(t *testing.T) {
	for _, options := range []demo.Options{{Devices: 4, FaultDevice: 0}, {Devices: 4, FaultDevice: 2}, {Devices: 1, FaultDevice: 0}} {
		t.Run(fmt.Sprintf("%d-devices-fault-%d", options.Devices, options.FaultDevice), func(t *testing.T) {
			f := testutil.Setup(t)
			reg, devices, exec, queries := batchServices(t, f)
			sim, err := demo.StartWithOptions(f.Context, reg, devices, exec, options)
			require.NoError(t, err)
			t.Cleanup(sim.Close)
			require.Empty(t, sim.VendorInstructions())
			page, err := devices.List(f.Context, device.Filter{})
			require.NoError(t, err)
			require.Equal(t, options.Devices, page.Total)
			result, err := queries.Execute(f.Context, query.Request{Capability: "blocklist.read"})
			require.NoError(t, err)
			failed := 0
			if options.FaultDevice > 0 {
				failed = 1
			}
			require.Equal(t, options.Devices-failed, result.Summary.OK)
			require.Equal(t, failed, result.Summary.Failed)
			for _, row := range result.Results {
				if row.Status != "ok" {
					require.Equal(t, fmt.Sprintf("secfabric 防火墙 %d（模拟）", options.FaultDevice), row.DeviceName)
				}
			}
		})
	}
}

func TestDemoBatchOptionsRejectInvalidCountsBeforeStarting(t *testing.T) {
	for _, options := range []demo.Options{{Devices: 0}, {Devices: -1}, {Devices: 1001}, {Devices: 3, FaultDevice: -1}, {Devices: 3, FaultDevice: 4}} {
		require.Error(t, options.Validate())
		sim, err := demo.StartWithOptions(context.Background(), nil, nil, nil, options)
		require.Error(t, err)
		require.Nil(t, sim)
	}
	require.NoError(t, (demo.Options{Devices: 100, FaultDevice: 0}).Validate())
}

func batchServices(t *testing.T, f testutil.Metadata) (*registry.Service, *device.Service, *executor.Executor, *query.Service) {
	t.Helper()
	reg := registry.New(f.DB, f.Auth, true)
	key, err := secret.New(bytes.Repeat([]byte{10}, 32))
	require.NoError(t, err)
	exec := executor.New(executor.Options{})
	t.Cleanup(exec.Close)
	devices := device.New(f.DB, f.Auth, reg, key, exec)
	return reg, devices, exec, query.New(f.DB, f.Auth, devices, exec, query.Options{})
}

func TestDemoOfflineDeviceUsesSameTransportFailureForProbeAndQuery(t *testing.T) {
	f := testutil.Setup(t)
	reg, devices, exec, queries := batchServices(t, f)
	sim, err := demo.Start(f.Context, reg, devices, exec)
	require.NoError(t, err)
	t.Cleanup(sim.Close)
	result, err := queries.Execute(f.Context, query.Request{Capability: "blocklist.read"})
	require.NoError(t, err)
	for _, row := range result.Results {
		if row.DeviceName != "secfabric 防火墙 3（模拟）" {
			continue
		}
		require.NotNil(t, row.Error)
		require.Equal(t, "SF_UPSTREAM_HTTP", row.Error.Code)
		probe, err := devices.Probe(f.Context, device.ProbeInput{DeviceID: row.DeviceID})
		require.NoError(t, err)
		require.False(t, probe.Success)
		require.Equal(t, row.Error.Code, probe.Error.Code)
	}
}

func TestDemoUpgradeRetainsOldImmutablePackageAndDeviceIdentity(t *testing.T) {
	f := testutil.Setup(t)
	reg, devices, exec, queries := batchServices(t, f)
	files, err := examples.DemoFiles()
	require.NoError(t, err)
	// Recreate the previous package contract without presentation annotations.
	files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 1.0.0"), 1)
	files["connector.yaml"] = regexp.MustCompile(`, x-sf-title: \{[^}]+\}`).ReplaceAll(files["connector.yaml"], nil)
	imported, err := reg.ImportSystemFiles(f.Context, files)
	require.NoError(t, err)
	require.NoError(t, devices.InitializeDemo(f.Context, device.WriteInput{Name: "demo-fw-1", PackageName: "demo-firewall", PackageVersion: "1.0.0", Labels: map[string]string{"secfabric.demo": "true"}, Config: map[string]any{"base_url": "http://127.0.0.1:1", "username": "demo"}, Secrets: map[string]any{"password": "fake-old-demo-device-secret"}}))
	before, err := devices.List(f.Context, device.Filter{})
	require.NoError(t, err)
	require.Equal(t, 1, before.Total)
	sim, err := demo.Start(f.Context, reg, devices, exec)
	require.NoError(t, err)
	t.Cleanup(sim.Close)
	after, err := devices.List(f.Context, device.Filter{})
	require.NoError(t, err)
	require.Equal(t, 3, after.Total)
	for _, row := range after.Items {
		require.Equal(t, testutil.PackageVersion(t), row.PackageVersion)
		if row.Name == "secfabric 防火墙 1（模拟）" {
			require.Equal(t, before.Items[0].ID, row.ID)
		}
	}
	_, previous, err := reg.Active(f.Context, "demo-firewall", "1.0.0")
	require.NoError(t, err)
	require.Equal(t, imported.Package.Digest, previous.Digest)
	result, err := queries.Execute(f.Context, query.Request{Capability: "blocklist.read"})
	require.NoError(t, err)
	require.Equal(t, 2, result.Summary.OK)
	require.Equal(t, 1, result.Summary.Failed)
}
