package dbappsecurity

import (
	"fmt"
	"net/http"
)

// NewInventory keeps the allowlist empty, as required by the mutation guard.
func NewInventory(seed int64, credential string) http.Handler {
	s := New(seed, credential).(*server)
	s.blocks = inventoryRules("deny")
	return s
}

// NewAllowlistInventory demonstrates readable allows and refusal of unsafe writes.
func NewAllowlistInventory(seed int64, credential string) http.Handler {
	s := NewInventory(seed, credential).(*server)
	s.allows = inventoryRules("allow")
	return s
}

func inventoryRules(action string) []map[string]any {
	rows := []map[string]any{}
	for i := 1; i <= 2; i++ {
		ip := fmt.Sprintf("198.51.100.%d", 200+i)
		rows = append(rows, map[string]any{
			"_pk": fmt.Sprintf("m1-%s-%d", action, i), "name": "secfabric-" + ip,
			"description": "secfabric:managed", "effect_time_range": "", "enable": true,
			"action": map[string]any{"name": action}, "adapt_new_app": "all_apps", "apps": []any{},
			"cond_suites": []any{map[string]any{"cond_terms": []any{map[string]any{"field": "sip", "operator": "exact match", "operand": []any{ip}, "neg": false}}}},
		})
	}
	return rows
}
