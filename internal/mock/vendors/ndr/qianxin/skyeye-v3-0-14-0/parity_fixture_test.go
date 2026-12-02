package mockvendor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParityFixturesProvideRequiredReferenceBindings(t *testing.T) {
	for _, name := range []string{"alarm.list", "alarm.pcap", "alarm.packet", "network_log.search"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("../../../../../../packages/ndr/qianxin-skyeye-v3-0-14-0/tests/parity", name+".json")
			body, err := os.ReadFile(path)
			require.NoError(t, err)
			var fixture struct {
				Reference struct {
					Config map[string]string `json:"config"`
					Secret map[string]string `json:"secret"`
				} `json:"reference"`
				SFP struct {
					Config map[string]any    `json:"config"`
					Secret map[string]string `json:"secret"`
				} `json:"sfp"`
			}
			require.NoError(t, json.Unmarshal(body, &fixture))
			// Required names are validated before the reference resolves its runtime aliases.
			require.Equal(t, "$upstream", fixture.Reference.Config["skyeye_domain"])
			require.NotEmpty(t, fixture.Reference.Config["skyeye_staff_name"])
			require.Equal(t, fixture.SFP.Config["staff_name"], fixture.Reference.Config["skyeye_staff_name"])
			require.NotEmpty(t, fixture.Reference.Secret["skyeye_csrf_token"])
			require.Equal(t, fixture.SFP.Secret["csrf_token"], fixture.Reference.Secret["skyeye_csrf_token"])
		})
	}
}

func TestNetworkLogParityInputsFollowCompleteContracts(t *testing.T) {
	body, err := os.ReadFile("../../../../../../packages/ndr/qianxin-skyeye-v3-0-14-0/tests/parity/network_log.search.json")
	require.NoError(t, err)
	var fixture struct {
		Reference struct {
			Input map[string]string `json:"input"`
		} `json:"reference"`
		SFP struct {
			Input map[string]any `json:"input"`
		} `json:"sfp"`
	}
	// Every reference input field, including optional fields, has string type.
	require.NoError(t, json.Unmarshal(body, &fixture), "all reference network-log input values must be strings")
	require.Equal(t, map[string]string{
		"start_time": "1791244800000", "end_time": "1791331200000",
		"index": "fixture-index", "category": "traffic", "mode": "normal",
		"offset": "0", "limit": "200",
	}, fixture.Reference.Input)
	require.Equal(t, map[string]any{
		"start_time": "1791244800000", "end_time": "1791331200000",
		"index": "fixture-index", "category": "traffic", "mode": "normal",
		"offset": float64(0), "limit": float64(200),
	}, fixture.SFP.Input)
}
