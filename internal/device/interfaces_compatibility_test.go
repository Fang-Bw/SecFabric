package device_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestLegacyInterfacesAllowsExecutionAndVersionSwitch(t *testing.T) {
	f := setup(t)
	next := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+f.input("legacy").PackageVersion), []byte("version: 2.0.0"), 1)
	})
	_, err := f.registry.Import(f.Context, next)
	require.NoError(t, err)
	dev, err := f.devices.Create(f.Context, f.input("legacy"))
	require.NoError(t, err)
	var row model.PackageRecord
	require.NoError(t, f.DB.Where("name = ? AND version = ?", "demo-firewall", f.input("legacy").PackageVersion).First(&row).Error)
	var files map[string][]byte
	require.NoError(t, json.Unmarshal([]byte(row.Spec), &files))
	delete(files, "interfaces.yaml")
	files["operations/legacy-sensitive.yaml"] = []byte("operations: [{id: get.captcha, kind: readonly, input: {type: object}, request: {method: GET, path: /captcha}}]")
	// Reconstruct the immutable bytes and digest stored before interfaces existed.
	old, _ := pkgspec.FromFiles(files)
	data, err := json.Marshal(files)
	require.NoError(t, err)
	require.NoError(t, f.DB.Model(&row).Updates(map[string]any{"spec": string(data), "digest": old.Digest}).Error)
	_, err = f.devices.Invoke(f.Context, dev.ID, "system.info", nil)
	require.NoError(t, err)
	preview, err := f.devices.Switch(f.Context, dev.ID, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "2.0.0", DryRun: true})
	require.NoError(t, err)
	require.True(t, preview.DryRun)
	require.Contains(t, preview.Operations.Removed, "get.captcha", "unclassified legacy operations remain raw until explicitly classified")
	require.NoError(t, f.DB.Model(&row).Update("digest", "invalid-digest").Error)
	_, err = f.devices.Switch(f.Context, dev.ID, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "2.0.0", DryRun: true})
	require.Error(t, err, "version switching must not bypass original stored digest")
	require.NoError(t, f.DB.Model(&row).Update("digest", old.Digest).Error)
	switched, err := f.devices.Switch(f.Context, dev.ID, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "2.0.0"})
	require.NoError(t, err)
	require.Equal(t, "2.0.0", switched.Device.PackageVersion)
	_, err = f.devices.Invoke(f.Context, dev.ID, "system.info", nil)
	require.NoError(t, err)
}
