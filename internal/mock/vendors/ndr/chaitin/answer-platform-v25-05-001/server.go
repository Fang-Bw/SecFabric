package mockvendor

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/ndr/chaitin/protocol"
	"net/http"
)

// New creates an isolated fixture for authenticated read operations and managed block rules.
func New(seed int64, credential string) http.Handler {
	return protocol.New(seed, credential, true, map[string]bool{
		"AlarmService.GetAlarm":                true,
		"AlarmService.SearchAlarmList":         true,
		"AssetService.GetAgentGroups":          true,
		"AssetService.GetAssetList":            true,
		"FirewallService.BatchCreateBlackList": true,
		"FirewallService.DeleteBlackList":      true,
		"FirewallService.SearchBlackList":      true,
		"FirewallService.SearchFirewall":       true,
		"HeraAccountNoAuthService.Login":       true,
		"HeraAccountNoAuthService.Logout":      true,
		"OpsService.GetBaseInfo":               true,
		"RulesService.CreateBlockRules":        true,
		"RulesService.SearchBlockRules":        true,
		"RulesService.UpdateBlockRules":        true,
		"RulesService.UpdateBlockRulesStatus":  true,
	})
}
