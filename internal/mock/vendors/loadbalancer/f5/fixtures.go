package f5

func object(partition, name string, fields map[string]any) map[string]any {
	fields["name"], fields["partition"], fields["fullPath"] = name, partition, "/"+partition+"/"+name
	return fields
}
func members(rows ...map[string]any) map[string]any { return map[string]any{"items": rows} }
func collections() map[string][]map[string]any {
	return map[string][]map[string]any{
		"/mgmt/tm/ltm/virtual": {
			object("Common", "web", map[string]any{"destination": "/Common/192.0.2.10:443", "pool": "/Common/web-pool", "enabled": true, "ipProtocol": "tcp", "source": "0.0.0.0/0", "translateAddress": "enabled", "translatePort": "enabled", "sourceAddressTranslation": map[string]any{"type": "snat", "pool": "/Common/sources"}}),
			object("TenantA", "web", map[string]any{"destination": "/TenantA/192.0.2.20:8443", "pool": "/TenantA/web-pool", "disabled": true, "ipProtocol": "tcp", "sourceAddressTranslation": map[string]any{"type": "automap"}}),
			object("Common", "ipv6", map[string]any{"destination": "/Common/2001:db8::10.443", "pool": "/Common/ipv6-pool", "enabled": true, "ipProtocol": "tcp"}),
		},
		"/mgmt/tm/ltm/pool": {
			object("Common", "web-pool", map[string]any{"membersReference": members(object("Common", "10.0.0.11:443", map[string]any{"address": "10.0.0.11", "state": "up", "session": "user-enabled"}), object("Common", "10.0.0.12:443", map[string]any{"address": "10.0.0.12", "state": "user-down", "session": "user-disabled"}))}),
			object("TenantA", "web-pool", map[string]any{"membersReference": members(object("TenantA", "10.1.0.11:8443", map[string]any{"address": "10.1.0.11", "state": "up"}))}),
			object("Common", "ipv6-pool", map[string]any{"membersReference": members(object("Common", "2001:db8:1::11.443", map[string]any{"address": "2001:db8:1::11", "state": "up"}))}),
		},
		"/mgmt/tm/ltm/nat": {object("Common", "static-web", map[string]any{"originatingAddress": "10.0.0.30", "translationAddress": "192.0.2.30", "enabled": true, "vlans": []string{"/Common/internal"}})},
		"/mgmt/tm/ltm/snat": {
			object("TenantA", "egress", map[string]any{"origins": []map[string]any{{"name": "10.1.0.0/24"}}, "snatpool": "/TenantA/egress-pool"}),
			object("Common", "automatic", map[string]any{"origins": []map[string]any{{"name": "10.0.0.0/24"}}, "automap": true}),
		},
		"/mgmt/tm/ltm/snat-translation": {
			object("TenantA", "198.51.100.20", map[string]any{"address": "198.51.100.20"}),
			object("TenantA", "198.51.100.21", map[string]any{"address": "198.51.100.21"}),
			object("Common", "198.51.100.10", map[string]any{"address": "198.51.100.10"}),
		},
		"/mgmt/tm/ltm/snatpool": {
			object("TenantA", "egress-pool", map[string]any{"members": []string{"/TenantA/198.51.100.20", "/TenantA/198.51.100.21"}}),
			object("Common", "sources", map[string]any{"members": []string{"/Common/198.51.100.10"}}),
		},
		"/mgmt/tm/gtm/wideip/a": {
			object("Common", "app.example.test", map[string]any{"enabled": true, "pools": []map[string]any{{"name": "/Common/global-web", "order": 0}, {"name": "/Common/global-backup", "order": 1}}}),
			object("TenantA", "app.example.test", map[string]any{"enabled": true, "pools": []map[string]any{{"name": "/TenantA/global-web", "order": 0}}}),
		},
		"/mgmt/tm/gtm/wideip/aaaa":  {object("Common", "v6.example.test", map[string]any{"enabled": true, "pools": []map[string]any{{"name": "/Common/global-v6"}}})},
		"/mgmt/tm/gtm/wideip/cname": {object("Common", "alias.example.test", map[string]any{"enabled": true, "pools": []map[string]any{{"name": "/Common/aliases"}}})},
		"/mgmt/tm/gtm/pool/a": {
			object("Common", "global-web", map[string]any{"membersReference": members(map[string]any{"name": "/Common/dc:/Common/web"})}),
			object("Common", "global-backup", map[string]any{"membersReference": members(map[string]any{"name": "/Common/dc:/Common/backup"})}),
			object("TenantA", "global-web", map[string]any{"membersReference": members(map[string]any{"name": "/TenantA/dc:/TenantA/web"})}),
		},
		"/mgmt/tm/gtm/pool/aaaa":  {object("Common", "global-v6", map[string]any{"membersReference": members(map[string]any{"name": "/Common/dc:/Common/ipv6"})})},
		"/mgmt/tm/gtm/pool/cname": {object("Common", "aliases", map[string]any{"membersReference": members(map[string]any{"name": "app.example.test"})})},
		"/mgmt/tm/gtm/server": {
			object("Common", "dc", map[string]any{"virtualServersReference": members(map[string]any{"name": "/Common/web", "destination": "192.0.2.10:443"}, map[string]any{"name": "/Common/backup", "destination": "192.0.2.11:443"}, map[string]any{"name": "/Common/ipv6", "destination": "2001:db8::10.443"})}),
			object("TenantA", "dc", map[string]any{"virtualServersReference": members(map[string]any{"name": "/TenantA/web", "destination": "192.0.2.20:8443"})}),
		},
	}
}
