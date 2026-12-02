package mock_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/stretchr/testify/require"
)

// Threat telemetry must remain actionable: neither story IOC starts on a
// device's deny/allow inventory. Exercise every registered package's list
// bindings, including vendor-specific lists and managed address groups.
func TestR12eStoryTargetsAreNotPreseeded(t *testing.T) {
	paths := append([]string{"demo/demo-firewall", "waf/huaweicloud-waf"}, vendorPackages...)
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			e, d := r12cDevice(t, path)
			for _, binding := range d.PackageRef.Bindings {
				if !strings.HasSuffix(binding.Capability, ".read") || !strings.Contains(binding.Capability, "list") && !strings.Contains(binding.Capability, "address_group") {
					continue
				}
				result, err := runner.New(e).Execute(context.Background(), d, binding.Capability, nil, 0)
				require.NoError(t, err, binding.Capability)
				raw, err := json.Marshal(result.Data)
				require.NoError(t, err)
				require.NotContains(t, string(raw), "203.0.113.66", binding.Capability)
				require.NotContains(t, string(raw), "c2.attack.example", binding.Capability)
			}
		})
	}
}
