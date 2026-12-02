package huaweicloud

import "net/http"

// NewInventory adds unrelated allow rules and one managed deny rule to the
// original story scene. It is an explicit CLI scenario, not audit-only
// behavior; credentials, seed and request timing never select the fixture.
func NewInventory(seed int64, credential string) http.Handler {
	s := New(seed, credential).(*server)
	s.rules = append(s.rules,
		rule("inventory-allow-1", "192.0.2.241", 1),
		rule("inventory-allow-2", "192.0.2.242", 1),
	)
	managed := rule("inventory-managed-deny", "192.0.2.240", 0)
	managed["name"] = "octo-block-192-0-2-240"
	managed["description"] = "secfabric:synthetic inventory"
	s.rules = append(s.rules, managed)
	return s
}
