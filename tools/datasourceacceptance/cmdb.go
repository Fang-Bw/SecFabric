package main

import "slices"

// These values belong to our independently authored local mocks. Inspect the
// standard ownership fields rather than accepting an echoed value in raw.
func cmdbOwnership(name string, data any) bool {
	result, _ := data.(map[string]any)
	items, _ := result["items"].([]any)
	return slices.ContainsFunc(items, func(value any) bool {
		item, _ := value.(map[string]any)
		ips, _ := item["ips"].([]any)
		if !slices.Contains(ips, any("192.0.2.10")) {
			return false
		}
		return cmdbOwnerMatches(name, item)
	})
}

func cmdbOwnerMatches(name string, item map[string]any) bool {
	switch name {
	case "blueking-cmdb-v3":
		return item["owner"] == "host-owner" && item["business_name"] == "Commerce"
	case "servicenow-cmdb":
		return item["owner"] == "Synthetic Owner" && item["owner_group"] == "Synthetic Operations" && item["department"] == "Synthetic Engineering"
	case "netbox-v4":
		return item["owner"] == "Alex Example" && item["owner_group"] == "Example Operations"
	case "veops-cmdb-v2":
		return item["owner"] == "secfabric-lab-host-owner" && item["business_name"] == "secfabric-lab-project" && item["department"] == "secfabric-lab-bu"
	case "ralph-v3":
		return item["owner"] == "synthetic-tech" && item["owner_group"] == "Synthetic Operations" && item["business_name"] == "Synthetic Inventory" && item["environment"] == "test"
	case "itop-cmdb-v3":
		contacts, _ := item["contacts"].([]any)
		names := []string{}
		for _, value := range contacts {
			contact, _ := value.(map[string]any)
			name, _ := contact["name"].(string)
			names = append(names, name)
		}
		return slices.Contains(names, "Synthetic Operator") && slices.Contains(names, "Synthetic Operations")
	}
	return false
}
