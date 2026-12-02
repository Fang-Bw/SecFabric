package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCMDBOwnershipAcceptanceRejectsEmptyOrRawOnlyOwnership(t *testing.T) {
	for _, name := range []string{"blueking-cmdb-v3", "servicenow-cmdb", "netbox-v4", "itop-cmdb-v3"} {
		require.False(t, cmdbOwnership(name, map[string]any{"items": []any{}}))
		require.False(t, cmdbOwnership(name, map[string]any{"items": []any{map[string]any{
			"ips": []any{"192.0.2.10"}, "raw": map[string]any{"owner": "Synthetic Owner"},
		}}}))
	}
	for name, item := range map[string]map[string]any{
		"blueking-cmdb-v3": {"owner": "host-owner", "business_name": "Commerce"},
		"servicenow-cmdb":  {"owner": "Synthetic Owner", "owner_group": "Synthetic Operations", "department": "Synthetic Engineering"},
		"netbox-v4":        {"owner": "Alex Example", "owner_group": "Example Operations"},
		"itop-cmdb-v3":     {"contacts": []any{map[string]any{"name": "Synthetic Operator"}, map[string]any{"name": "Synthetic Operations"}}},
	} {
		item["ips"] = []any{"192.0.2.10"}
		require.True(t, cmdbOwnership(name, map[string]any{"items": []any{item}}), name)
		item["ips"] = []any{"192.0.2.99"}
		require.False(t, cmdbOwnership(name, map[string]any{"items": []any{item}}), name)
	}
}
