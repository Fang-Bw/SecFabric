// Package netbox provides a synthetic NetBox 4.x REST API fixture.
// Request and response contracts are based on the official v4.5 documentation;
// all inventory and contact data below are independently authored test data.
package netbox

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

type simulator struct {
	credential string
	rows       map[string][]map[string]any
}

func New(_ int64, credential string) http.Handler {
	return &simulator{credential: credential, rows: inventory()}
}

func (s *simulator) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	prefix := "Token "
	if strings.HasPrefix(s.credential, "nbt_") {
		prefix = "Bearer "
	}
	if r.Header.Get("Authorization") != prefix+s.credential {
		respond(w, 403, map[string]any{"detail": "Invalid credentials"})
		return
	}
	if r.Method != http.MethodGet {
		respond(w, 405, map[string]any{"detail": "Read-only fixture"})
		return
	}
	if r.URL.Path == "/api/status/" {
		if len(r.URL.Query()) != 0 {
			respond(w, 400, map[string]any{"detail": "Unexpected status parameter"})
			return
		}
		respond(w, 200, map[string]any{"netbox-version": "4.5.0", "plugins": map[string]any{}})
		return
	}
	rows, ok := s.rows[r.URL.Path]
	if !ok {
		respond(w, 404, map[string]any{"detail": "Unknown endpoint"})
		return
	}
	limit, offset, err := validateQuery(r.URL.Path, r.URL.Query())
	if err != nil {
		respond(w, 400, map[string]any{"detail": err.Error()})
		return
	}
	filtered := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if matches(row, r.URL.Query()) {
			filtered = append(filtered, row)
		}
	}
	count := len(filtered)
	start := min(offset, count)
	end := min(start+limit, count)
	var next, previous any
	if end < count {
		q := r.URL.Query()
		q.Set("offset", strconv.Itoa(end))
		next = r.URL.Path + "?" + q.Encode()
	}
	if start > 0 {
		q := r.URL.Query()
		q.Set("offset", strconv.Itoa(max(0, start-limit)))
		previous = r.URL.Path + "?" + q.Encode()
	}
	respond(w, 200, map[string]any{"count": count, "next": next, "previous": previous, "results": filtered[start:end]})
}

func validateQuery(path string, q url.Values) (int, int, error) {
	allowed := []string{"limit", "offset", "ordering"}
	switch path {
	case "/api/dcim/devices/", "/api/virtualization/virtual-machines/":
		allowed = append(allowed, "id", "name")
	case "/api/ipam/ip-addresses/":
		allowed = append(allowed, "id", "address")
	case "/api/tenancy/contact-assignments/":
		allowed = append(allowed, "object_type", "object_id")
	default:
		allowed = append(allowed, "id")
	}
	for k := range q {
		if !slices.Contains(allowed, k) {
			return 0, 0, fmt.Errorf("unsupported query parameter %s", k)
		}
	}
	limit, e1 := strconv.Atoi(q.Get("limit"))
	offset, e2 := strconv.Atoi(q.Get("offset"))
	if e1 != nil || e2 != nil || limit < 1 || limit > 1000 || offset < 0 || q.Get("ordering") != "id" {
		return 0, 0, fmt.Errorf("limit, nonnegative offset and ordering=id are required")
	}
	for _, key := range []string{"id", "object_id"} {
		for _, value := range q[key] {
			id, err := strconv.Atoi(value)
			if err != nil || id < 0 {
				return 0, 0, fmt.Errorf("invalid object identifier")
			}
		}
	}
	return limit, offset, nil
}

func matches(row map[string]any, q url.Values) bool {
	for _, key := range []string{"id", "object_id", "object_type", "name"} {
		values := q[key]
		if len(values) > 0 && values[0] != "" && !slices.Contains(values, fmt.Sprint(row[key])) {
			return false
		}
	}
	if address := q.Get("address"); address != "" && strings.Split(fmt.Sprint(row["address"]), "/")[0] != strings.Split(address, "/")[0] {
		return false
	}
	return true
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func common(id int, name string) map[string]any {
	return map[string]any{"id": id, "name": name, "display": name, "description": "Synthetic NetBox inventory", "created": "2025-01-01T00:00:00Z", "last_updated": "2026-10-01T00:00:00Z", "tags": []any{}, "custom_fields": map[string]any{"unmapped_field": "preserved"}}
}
func reference(id int, name string) map[string]any {
	return map[string]any{"id": id, "name": name, "display": name}
}
func ipReference(id int, address string) map[string]any {
	return map[string]any{"id": id, "address": address, "display": address, "family": map[string]any{"value": 4, "label": "IPv4"}}
}
func inventory() map[string][]map[string]any {
	tenant := common(301, "Example Operations")
	tenant["slug"] = "example-operations"
	tenant["group"] = reference(302, "Example Organization")
	device := common(101, "edge-alpha")
	vm := common(201, "vm-alpha")
	for _, host := range []map[string]any{device, vm} {
		host["tenant"] = reference(301, "Example Operations")
		host["site"] = reference(401, "Example Site")
		host["platform"] = reference(501, "Linux")
		host["role"] = reference(601, "Compute")
		host["primary_ip4"] = ipReference(11, "192.0.2.10/24")
		host["primary_ip6"] = nil
		host["status"] = map[string]any{"value": "active", "label": "Active"}
	}
	device["device_type"] = reference(701, "Synthetic Rack Server")
	device["location"] = nil
	vm["cluster"] = reference(702, "Synthetic Cluster")
	vm["device"] = nil
	ip1 := ipRow(11, "192.0.2.10/24", 401, "dcim.interface", 101, "device", 101, "edge-alpha")
	ip2 := ipRow(12, "192.0.2.10/24", 402, "virtualization.vminterface", 201, "virtual_machine", 201, "vm-alpha")
	ip1["nat_outside"] = []any{ipReference(13, "198.51.100.10/32")}
	ip3 := ipRow(13, "198.51.100.10/32", 401, "", 0, "", 0, "")
	ip3["nat_inside"] = ipReference(11, "192.0.2.10/24")
	contact := common(801, "Alex Example")
	contact["email"] = "alex@example.invalid"
	contact["phone"] = "+1-555-0100"
	contact["groups"] = []any{reference(802, "Example Responders")}
	contact["title"] = "Operations contact"
	assignment := func(id int, typ string, object int, priority string) map[string]any {
		return map[string]any{"id": id, "object_type": typ, "object_id": object, "contact": reference(801, "Alex Example"), "role": reference(803, "Operations"), "priority": map[string]any{"value": priority, "label": priority}, "tags": []any{}, "custom_fields": map[string]any{}}
	}
	return map[string][]map[string]any{
		"/api/dcim/devices/": {device}, "/api/virtualization/virtual-machines/": {vm}, "/api/ipam/ip-addresses/": {ip1, ip2, ip3},
		"/api/tenancy/tenants/": {tenant}, "/api/tenancy/contacts/": {contact}, "/api/tenancy/contact-assignments/": {assignment(901, "dcim.device", 101, "primary"), assignment(902, "virtualization.virtualmachine", 201, "primary"), assignment(903, "tenancy.tenant", 301, "secondary")},
	}
}
func ipRow(id int, address string, vrf int, typ string, interfaceID int, assignedKey string, hostID int, name string) map[string]any {
	r := common(id, "")
	delete(r, "name")
	r["address"] = address
	r["family"] = map[string]any{"value": 4, "label": "IPv4"}
	r["dns_name"] = name
	r["vrf"] = reference(vrf, "VRF "+strconv.Itoa(vrf))
	r["tenant"] = reference(301, "Example Operations")
	r["status"] = map[string]any{"value": "active", "label": "Active"}
	r["role"] = nil
	r["nat_inside"] = nil
	r["nat_outside"] = []any{}
	r["assigned_object_type"] = nil
	r["assigned_object_id"] = nil
	r["assigned_object"] = nil
	if assignedKey != "" {
		r["assigned_object_type"] = typ
		r["assigned_object_id"] = interfaceID
		r["assigned_object"] = map[string]any{"id": interfaceID, "name": "eth0", assignedKey: reference(hostID, name)}
	}
	return r
}
