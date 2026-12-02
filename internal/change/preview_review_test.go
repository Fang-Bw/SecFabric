package change_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestPreviewIncludesIntentRecoveryAndRiskReasons(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	s := change.DefaultSettings()
	s.ApprovalsRequired = 2
	require.NoError(t, f.s.UpdateSettings(f.Context, s))
	r := f.request("64.1.0.0/20")
	r.DryRun = true
	c, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.NotNil(t, c.ExpireAt)
	require.WithinDuration(t, f.now.Add(time.Hour), *c.ExpireAt, time.Microsecond)
	require.EqualValues(t, 2, c.ApprovalsRequired)
	raw, err := json.Marshal(c)
	require.NoError(t, err)
	var view map[string]any
	require.NoError(t, json.Unmarshal(raw, &view))
	require.Equal(t, "1h0m0s", view["ttl"])
	require.Equal(t, []any{map[string]any{"kind": "ip-or-cidr", "value": "64.1.0.0/20"}}, view["targetValues"])
	plan := view["plan"].([]any)[0].(map[string]any)
	require.Contains(t, plan["riskReasons"], "broad_prefix")
	require.Equal(t, "blocklist.remove", plan["rollbackSteps"].([]any)[0].(map[string]any)["operation"])
}

func TestPreviewReportsOnlyCountForOutOfScopeDevices(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	_, err := f.devices.Create(f.Context, device.WriteInput{Name: "secret-outside-name", PackageName: "demo-firewall", PackageVersion: testutil.PackageVersion(t), Labels: map[string]string{"zone": "private"}, Config: map[string]any{"base_url": "http://127.0.0.1:1", "username": "demo"}, Secrets: map[string]any{"password": "fake-password"}})
	require.NoError(t, err)
	scope := `{"labels":{"zone":["boundary"]}}`
	r := f.request("192.0.2.45")
	r.DryRun = true
	r.Selector.DeviceIDs = nil
	c, err := f.s.Create(other(t, f, &scope), r)
	require.NoError(t, err)
	raw, err := json.Marshal(c)
	require.NoError(t, err)
	var view map[string]any
	require.NoError(t, json.Unmarshal(raw, &view))
	require.Equal(t, float64(1), view["excludedScope"])
	require.NotContains(t, string(raw), "secret-outside-name")
}
