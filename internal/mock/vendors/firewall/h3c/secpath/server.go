// Package mockvendor simulates the documented H3C RESTCONF read surface.
package mockvendor

import (
	"encoding/json"
	"net/http"
)

var paths = map[string]bool{
	"/restconf/data/comware-device:Device/Base":                          true,
	"/restconf/data/comware-securityzone:SecurityZone/Zones":             true,
	"/restconf/data/comware-securityzone:SecurityZone/ZonePairs":         true,
	"/restconf/data/comware-securitypolicies:SecurityPolicies/IPv4Rules": true,
	"/restconf/data/comware-oms:OMS/IPv4Groups":                          true,
	"/restconf/data/comware-oms:OMS/ServGroups":                          true,
	"/restconf/data/comware-session:SESSION/Sessions":                    true,
	"/restconf/data/comware-ifmgr:Ifmgr/Interfaces":                      true,
	"/restconf/data/comware-acl:ACL/Groups":                              true,
	"/restconf/data/comware-nat:NAT/Static/StaticMappings":               true,
}

// New has no preconfigured addresses or domains.
func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "demo" || pass != credential {
			http.Error(w, "unauthorized", 401)
			return
		}
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if !paths[r.URL.Path] {
			http.NotFound(w, r)
			return
		}
		var body any = map[string]any{"items": []any{}}
		if r.URL.Path == "/restconf/data/comware-device:Device/Base" {
			body = map[string]any{"comware-device:Device": map[string]any{"Base": map[string]any{"name": "fixture-appliance", "version": "test-only"}}}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(body); err != nil {
			return
		}
	})
}
