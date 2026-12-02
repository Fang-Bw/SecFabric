package device_test

import (
	"bytes"
	"context"
	"encoding/json"
	"gorm.io/gorm"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/demo/firewall"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

type fixture struct {
	testutil.Metadata
	devices        *device.Service
	registry       *registry.Service
	server         *httptest.Server
	fw             *firewall.Firewall
	packageVersion string
}

func setup(t *testing.T) fixture {
	t.Helper()
	f := fixture{Metadata: testutil.Setup(t), packageVersion: testutil.PackageVersion(t)}
	f.registry = registry.New(f.DB, f.Auth, true)
	_, err := f.registry.Import(f.Context, testutil.PackagePath(t))
	require.NoError(t, err)
	key, err := secret.New(bytes.Repeat([]byte{7}, 32))
	require.NoError(t, err)
	exec := executor.New(executor.Options{})
	t.Cleanup(exec.Close)
	f.devices = device.New(f.DB, f.Auth, f.registry, key, exec)
	f.fw = firewall.New(firewall.Options{Username: "demo", Password: "fake-device-password"})
	f.server = httptest.NewServer(f.fw)
	t.Cleanup(f.server.Close)
	return f
}
func (f fixture) input(name string) device.WriteInput {
	return device.WriteInput{Name: name, PackageName: "demo-firewall", PackageVersion: f.packageVersion, Labels: map[string]string{"zone": "boundary"}, Config: map[string]any{"base_url": f.server.URL, "username": "demo"}, Secrets: map[string]any{"password": "fake-device-password"}}
}
func safeJSON(t *testing.T, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	require.NotContains(t, string(b), "fake-device-password")
	require.NotContains(t, string(b), "fake-new-password")
}
func TestDeviceCredentialsCRUDSchemaAndAudit(t *testing.T) {
	f := setup(t)
	d, err := f.devices.Create(f.Context, f.input("first"))
	require.NoError(t, err)
	safeJSON(t, d)
	require.Equal(t, "set", d.Secrets["password"])
	var stored model.Device
	require.NoError(t, f.DB.First(&stored, d.ID).Error)
	require.NotContains(t, string(stored.SecretCipher), "fake-device-password")
	require.NotEmpty(t, stored.SecretKeyID)
	d, err = f.devices.Update(f.Context, d.ID, device.WriteInput{Name: "renamed"})
	require.NoError(t, err)
	require.Equal(t, "set", d.Secrets["password"])
	safeJSON(t, d)
	probe, err := f.devices.Probe(f.Context, device.ProbeInput{DeviceID: d.ID})
	require.NoError(t, err)
	require.True(t, probe.Success)
	require.Equal(t, "1.0.0-demo", probe.ProductVersion)
	safeJSON(t, probe)
	_, err = f.devices.Update(f.Context, d.ID, device.WriteInput{Secrets: map[string]any{"password": nil}})
	require.Error(t, err, "required credential cannot be cleared")
	d, err = f.devices.Update(f.Context, d.ID, device.WriteInput{Secrets: map[string]any{"password": "fake-new-password"}})
	require.NoError(t, err)
	safeJSON(t, d)
	result, err := f.devices.Probe(f.Context, device.ProbeInput{DeviceID: d.ID})
	require.NoError(t, err)
	require.False(t, result.Success)
	safeJSON(t, result)
	bad := f.input("bad")
	bad.Config["password"] = "fake-device-password"
	_, err = f.devices.Create(f.Context, bad)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "fake-device-password")
	bad = f.input("bad")
	bad.Labels = map[string]string{"BAD KEY": "x"}
	_, err = f.devices.Create(f.Context, bad)
	require.Error(t, err)
	bad = f.input("bad")
	bad.Config["base_url"] = "not a uri"
	_, err = f.devices.Create(f.Context, bad)
	require.Error(t, err)
	page, err := f.devices.List(f.Context, device.Filter{})
	require.NoError(t, err)
	require.Equal(t, 1, page.Total)
	safeJSON(t, page)
	_, err = f.devices.Create(f.Context, f.input("renamed"))
	require.Error(t, err)
	require.NoError(t, f.devices.Delete(f.Context, d.ID))
	_, err = f.devices.Get(f.Context, d.ID)
	require.Error(t, err)
	var events []model.AuditLog
	require.NoError(t, f.DB.Where("resource_kind = ?", "device").Find(&events).Error)
	require.NotEmpty(t, events)
	safeJSON(t, events)
}
func TestDeviceProbeAdHocScopesAndDisabledPackage(t *testing.T) {
	f := setup(t)
	input := f.input("ad-hoc")
	report, err := f.devices.Probe(f.Context, device.ProbeInput{PackageName: input.PackageName, PackageVersion: input.PackageVersion, Config: input.Config, Secrets: input.Secrets})
	require.NoError(t, err)
	require.True(t, report.Success)
	var count int64
	require.NoError(t, f.DB.Model(&model.Device{}).Count(&count).Error)
	require.Zero(t, count)
	d, err := f.devices.Create(f.Context, input)
	require.NoError(t, err)
	token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: "internal", Scopes: []string{rbac.DeviceRead, rbac.QueryExecute}, Selector: `{"labels":{"zone":["internal"]}}`})
	require.NoError(t, err)
	p, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), p)
	_, err = f.devices.Get(ctx, d.ID)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, 404, safe.Status)
	page, err := f.devices.List(ctx, device.Filter{})
	require.NoError(t, err)
	require.Zero(t, page.Total)
	_, err = f.devices.Invoke(ctx, d.ID, "system.info", nil)
	require.ErrorAs(t, err, &safe)
	require.Equal(t, 404, safe.Status)
	_, err = f.devices.Invoke(f.Context, d.ID, "blocklist.add", map[string]any{"ip": "192.0.2.1"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "change")
	packages, err := f.registry.List(f.Context, registry.Filter{})
	require.NoError(t, err)
	_, err = f.registry.SetStatus(f.Context, packages.Items[0].ID, "disabled")
	require.NoError(t, err)
	_, err = f.devices.Invoke(f.Context, d.ID, "system.info", nil)
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_PACKAGE_DISABLED", safe.Code)
}
func TestDeviceVersionPreviewAndOptionalSecretClear(t *testing.T) {
	f := setup(t)
	source := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 1.1.0"), 1)
		files["connector.yaml"] = append(files["connector.yaml"], []byte("\n")...)
		files["operations/firewall.yaml"] = bytes.Replace(files["operations/firewall.yaml"], []byte("en: System information"), []byte("en: Updated system information"), 1)
	})
	_, err := f.registry.Import(f.Context, source)
	require.NoError(t, err)
	d, err := f.devices.Create(f.Context, f.input("switch"))
	require.NoError(t, err)
	preview, err := f.devices.Switch(f.Context, d.ID, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "1.1.0", DryRun: true})
	require.NoError(t, err)
	require.True(t, preview.DryRun)
	require.Equal(t, []string{"system.info"}, preview.Operations.Changed)
	require.Empty(t, preview.Capabilities.Changed)
	before, err := f.devices.Get(f.Context, d.ID)
	require.NoError(t, err)
	require.Equal(t, testutil.PackageVersion(t), before.PackageVersion)
	changed, err := f.devices.Switch(f.Context, d.ID, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "1.1.0"})
	require.NoError(t, err)
	require.Equal(t, "1.1.0", changed.Device.PackageVersion)
	optional := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 1.2.0"), 1)
		files["connector.yaml"] = []byte(strings.Replace(string(files["connector.yaml"]), "    tls_verify:", "    optional_secret: { type: string, x-sf-secret: true }\n    tls_verify:", 1))
	})
	_, err = f.registry.Import(f.Context, optional)
	require.NoError(t, err)
	_, err = f.devices.Switch(f.Context, d.ID, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "1.2.0"})
	require.NoError(t, err)
	d, err = f.devices.Update(f.Context, d.ID, device.WriteInput{Secrets: map[string]any{"optional_secret": "fake-new-password"}})
	require.NoError(t, err)
	require.Equal(t, "set", d.Secrets["optional_secret"])
	d, err = f.devices.Update(f.Context, d.ID, device.WriteInput{Secrets: map[string]any{"optional_secret": nil}})
	require.NoError(t, err)
	require.NotContains(t, d.Secrets, "optional_secret")
	t.Setenv("SF_DEVICE_SECRET_R3_PASSWORD", "fake-device-password")
	d, err = f.devices.Update(f.Context, d.ID, device.WriteInput{Secrets: map[string]any{"password": "env:SF_DEVICE_SECRET_R3_PASSWORD"}})
	require.NoError(t, err)
	safeJSON(t, d)
	report, err := f.devices.Probe(f.Context, device.ProbeInput{DeviceID: d.ID})
	require.NoError(t, err)
	require.True(t, report.Success)
	t.Setenv("SF_DEVICE_SECRET_R3_PASSWORD", "")
	report, err = f.devices.Probe(f.Context, device.ProbeInput{DeviceID: d.ID})
	require.NoError(t, err)
	require.False(t, report.Success)
	require.Equal(t, "SF_SECRET_UNRESOLVED", report.Error.Code)
}

func TestAdHocProbeAuditContainsOnlyResultMetadata(t *testing.T) {
	f := setup(t)
	input := f.input("unsaved")
	result, err := f.devices.Probe(f.Context, device.ProbeInput{PackageName: input.PackageName, PackageVersion: input.PackageVersion, Config: input.Config, Secrets: input.Secrets})
	require.NoError(t, err)
	require.True(t, result.Success)
	var events []model.AuditLog
	require.NoError(t, f.DB.Where("action = ?", "device.probe").Find(&events).Error)
	require.Len(t, events, 1)
	require.Contains(t, events[0].Detail, "success")
	require.NotContains(t, events[0].Detail, f.server.URL)
	safeJSON(t, events)
	var count int64
	require.NoError(t, f.DB.Model(&model.Device{}).Count(&count).Error)
	require.Zero(t, count)
}

func TestDeviceMutationRollsBackIfAuditCannotBeWritten(t *testing.T) {
	f := setup(t)
	require.NoError(t, f.DB.Exec("CREATE TRIGGER reject_r3_audit BEFORE INSERT ON sf_audit_log BEGIN SELECT RAISE(ABORT, 'fake audit unavailable'); END").Error)
	_, err := f.devices.Create(f.Context, f.input("rollback"))
	require.Error(t, err)
	var count int64
	require.NoError(t, f.DB.Model(&model.Device{}).Count(&count).Error)
	require.Zero(t, count)
}

func TestFailedProbeMeasuresCredentialResolutionElapsedTime(t *testing.T) {
	f := setup(t)
	input := f.input("probe-failure")
	input.Secrets["password"] = "env:SF_DEVICE_SECRET_R7_MISSING"
	t.Setenv("SF_DEVICE_SECRET_R7_MISSING", "")
	require.NoError(t, f.DB.Callback().Query().Before("gorm:query").Register("r7_probe_delay", func(*gorm.DB) { time.Sleep(25 * time.Millisecond) }))
	t.Cleanup(func() { _ = f.DB.Callback().Query().Remove("r7_probe_delay") })
	result, err := f.devices.Probe(f.Context, device.ProbeInput{PackageName: input.PackageName, PackageVersion: input.PackageVersion, Config: input.Config, Secrets: input.Secrets})
	require.NoError(t, err)
	require.False(t, result.Success)
	require.NotNil(t, result.Error)
	require.GreaterOrEqual(t, result.LatencyMs, int64(25))
}

func TestFailedProbeMeasuresUpstreamElapsedTime(t *testing.T) {
	f := setup(t)
	input := f.input("slow-failure")
	d, err := f.devices.Create(f.Context, input)
	require.NoError(t, err)
	f.fw.SetFaults(firewall.Faults{Down: true, Delay: 30 * time.Millisecond})
	for _, probe := range []device.ProbeInput{
		{DeviceID: d.ID},
		{PackageName: input.PackageName, PackageVersion: input.PackageVersion, Config: input.Config, Secrets: input.Secrets},
	} {
		result, err := f.devices.Probe(f.Context, probe)
		require.NoError(t, err)
		require.False(t, result.Success)
		require.Equal(t, "SF_UPSTREAM_HTTP", result.Error.Code)
		require.GreaterOrEqual(t, result.LatencyMs, int64(30))
	}
}
