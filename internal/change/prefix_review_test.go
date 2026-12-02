package change_test

import (
	"encoding/json"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestPrefixWidthRiskAndRejectionBoundaries(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	for _, tc := range []struct{ target, risk, code string }{
		{"64.1.2.3", "L1", ""}, {"64.1.2.3/32", "L1", ""}, {"64.1.2.0/24", "L1", ""},
		{"64.1.0.0/20", "L2", ""}, {"64.1.0.0/16", "L2", ""}, {"64.0.0.0/12", "", "SF_GUARD_TARGET_BROAD"},
		{"128.0.0.0/2", "", "SF_GUARD_TARGET_BROAD"}, {"0.0.0.0/0", "", "SF_GUARD_TARGET_BROAD"},
		{"2001:db8:1234::1", "L1", ""}, {"2001:db8:1234::/64", "L1", ""},
		{"2001:db8:1234::/52", "L2", ""}, {"2001:db8:1234::/48", "L2", ""}, {"2001:db8:1230::/44", "", "SF_GUARD_TARGET_BROAD"},
		{"::ffff:64.1.0.0/116", "L2", ""}, {"::ffff:64.0.0.0/108", "", "SF_GUARD_TARGET_BROAD"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			r := f.request(tc.target)
			r.DryRun = true
			c, err := f.s.Create(f.Context, r)
			if tc.code != "" {
				var safe *auth.Error
				require.ErrorAs(t, err, &safe)
				require.Equal(t, tc.code, safe.Code)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.risk, c.Risk)
			if tc.risk == "L2" {
				raw, _ := json.Marshal(c.Plan)
				require.Contains(t, string(raw), "broad_prefix")
			}
		})
	}
}

func prefixSettings(t *testing.T, raw string) change.Settings {
	t.Helper()
	s := change.DefaultSettings()
	require.NoError(t, json.Unmarshal([]byte(raw), &s))
	return s
}

func TestPrefixSettingsValidateAndTakeEffect(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	for _, raw := range []string{
		`{"guards":{"escalatePrefixV4":15,"rejectPrefixV4":16}}`,
		`{"guards":{"escalatePrefixV4":33}}`, `{"guards":{"rejectPrefixV4":-1}}`,
		`{"guards":{"escalatePrefixV6":47,"rejectPrefixV6":48}}`,
		`{"guards":{"escalatePrefixV6":129}}`, `{"guards":{"rejectPrefixV6":-1}}`,
	} {
		require.Error(t, f.s.UpdateSettings(f.Context, prefixSettings(t, raw)), raw)
	}
	require.NoError(t, f.s.UpdateSettings(f.Context, prefixSettings(t, `{"guards":{"escalatePrefixV4":28,"rejectPrefixV4":24,"escalatePrefixV6":80,"rejectPrefixV6":64}}`)))
	for _, target := range []string{"64.1.2.0/24", "2001:db8:1234::/64"} {
		r := f.request(target)
		r.DryRun = true
		c, err := f.s.Create(f.Context, r)
		require.NoError(t, err)
		require.Equal(t, "L2", c.Risk)
	}
	r := f.request("64.1.0.0/20")
	r.DryRun = true
	_, err := f.s.Create(f.Context, r)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_GUARD_TARGET_BROAD", safe.Code)
}
