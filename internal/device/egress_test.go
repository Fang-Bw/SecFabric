package device_test

import (
	"bytes"
	"encoding/json"
	"github.com/JimWen/secfabric/internal/testutil"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/stretchr/testify/require"
)

func withOutboundPolicy(t *testing.T, f fixture, entries ...string) *device.Service {
	t.Helper()
	policy, err := egress.New(egress.Config{Allowlist: entries})
	require.NoError(t, err)
	exec := executor.New(executor.Options{Egress: policy})
	t.Cleanup(exec.Close)
	key, err := secret.New(bytes.Repeat([]byte{7}, 32))
	require.NoError(t, err)
	return device.New(f.DB, f.Auth, f.registry, key, exec)
}

func requireEgressDenied(t *testing.T, err error) {
	t.Helper()
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_EGRESS_DENIED", safe.Code)
}

func TestEgressAllowlistRejectsDeviceCreateUpdateAndPackageSwitch(t *testing.T) {
	f := setup(t)
	saved, err := f.devices.Create(f.Context, f.input("existing"))
	require.NoError(t, err)
	f.devices = withOutboundPolicy(t, f, "device.example")
	_, err = f.devices.Create(f.Context, f.input("denied"))
	requireEgressDenied(t, err)
	_, err = f.devices.Update(f.Context, saved.ID, device.WriteInput{Name: "renamed"})
	requireEgressDenied(t, err)
	_, err = f.devices.Switch(f.Context, saved.ID, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: testutil.PackageVersion(t), DryRun: true})
	requireEgressDenied(t, err)
	input := f.input("allowed")
	input.Config["base_url"] = "https://device.example"
	allowed, err := f.devices.Create(f.Context, input)
	require.NoError(t, err)
	_, err = f.devices.Update(f.Context, allowed.ID, device.WriteInput{Config: f.input("bad").Config})
	requireEgressDenied(t, err)
	stillAllowed, err := f.devices.Get(f.Context, allowed.ID)
	require.NoError(t, err)
	require.Equal(t, "https://device.example", stillAllowed.Config["base_url"])
	var count int64
	require.NoError(t, f.DB.Model(&model.Device{}).Count(&count).Error)
	require.EqualValues(t, 2, count)
}

func TestEgressAllowlistBlocksHistoricalRowsAdHocProbesAndReconfiguration(t *testing.T) {
	f := setup(t)
	var requests atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1); w.WriteHeader(503) }))
	t.Cleanup(target.Close)
	input := f.input("historical")
	input.Config["base_url"] = target.URL
	saved, err := f.devices.Create(f.Context, input)
	require.NoError(t, err)
	f.devices = withOutboundPolicy(t, f, "device.example")
	_, err = f.devices.Invoke(f.Context, saved.ID, "system.info", nil)
	requireEgressDenied(t, err)
	probe, err := f.devices.Probe(f.Context, device.ProbeInput{DeviceID: saved.ID})
	require.NoError(t, err)
	require.False(t, probe.Success)
	require.Equal(t, "SF_EGRESS_DENIED", probe.Error.Code)
	probe, err = f.devices.Probe(f.Context, device.ProbeInput{PackageName: input.PackageName, PackageVersion: input.PackageVersion, Config: input.Config, Secrets: input.Secrets})
	require.NoError(t, err)
	require.False(t, probe.Success)
	require.Equal(t, "SF_EGRESS_DENIED", probe.Error.Code)
	// A row corrupted after validation must also be refused before any network I/O.
	input.Config["base_url"] = "http://device.example"
	allowed, err := f.devices.Create(f.Context, input)
	require.Error(t, err) // name uniqueness is still enforced
	input.Name = "reconfigured"
	allowed, err = f.devices.Create(f.Context, input)
	require.NoError(t, err)
	input.Config["base_url"] = target.URL
	raw, err := json.Marshal(input.Config)
	require.NoError(t, err)
	require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", allowed.ID).Update("config", string(raw)).Error)
	_, err = f.devices.Invoke(f.Context, allowed.ID, "system.info", nil)
	requireEgressDenied(t, err)
	require.Zero(t, requests.Load())
}
