// Package servicenow implements a synthetic, read-only Table API v2 contract.
package servicenow

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const ciFields = "sys_id,sys_class_name,name,ip_address,fqdn,owned_by,support_group,department,location,sys_updated_on"

var tableFields = map[string]string{"cmdb_ci_server": ciFields, "cmdb_ci_service": ciFields + ",busines_criticality", "cmdb_ci_business_app": ciFields, "cmdb_rel_ci": "sys_id,parent,child"}

// New returns a fresh mock. All names, identities and credentials are synthetic.
func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth_token.do" {
			login(w, r, credential)
			return
		}
		table := strings.TrimPrefix(r.URL.Path, "/api/now/v2/table/")
		fields, ok := tableFields[table]
		if !ok || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		user, password, basic := r.BasicAuth()
		if !(basic && user == "demo" && password == credential) && r.Header.Get("Authorization") != "Bearer "+credential+"-session" {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		offset, limit, valid := page(r.URL.Query(), fields)
		if !valid {
			http.Error(w, "invalid table query", http.StatusBadRequest)
			return
		}
		rows, valid := filterRows(records(table), r.URL.Query().Get("sysparm_query"))
		if !valid {
			http.Error(w, "invalid encoded query", http.StatusBadRequest)
			return
		}
		start := min(offset, len(rows))
		end := min(start+limit, len(rows))
		w.Header().Set("Content-Type", "application/json")
		if end < len(rows) {
			next := *r.URL
			query := next.Query()
			query.Set("sysparm_offset", strconv.Itoa(offset+limit))
			next.RawQuery = query.Encode()
			w.Header().Set("Link", "<"+next.String()+">;rel=\"next\"")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"result": rows[start:end]})
	})
}

func login(w http.ResponseWriter, r *http.Request, credential string) {
	if r.Method != http.MethodPost || r.URL.RawQuery != "" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") || r.ParseForm() != nil {
		http.Error(w, "invalid token request", 400)
		return
	}
	f := r.PostForm
	grant := f.Get("grant_type")
	if f.Get("client_id") != "fake-client" || f.Get("client_secret") != credential {
		http.Error(w, "invalid client", 401)
		return
	}
	passwordGrant := grant == "password" && f.Get("username") == "demo" && f.Get("password") == credential && len(f) == 5
	clientGrant := grant == "client_credentials" && len(f) == 3
	if !passwordGrant && !clientGrant {
		http.Error(w, "invalid grant", 401)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"access_token": credential + "-session", "token_type": "Bearer", "expires_in": 1800})
}

func page(q url.Values, fields string) (int, int, bool) {
	offset, e1 := strconv.Atoi(q.Get("sysparm_offset"))
	limit, e2 := strconv.Atoi(q.Get("sysparm_limit"))
	valid := e1 == nil && e2 == nil && offset >= 0 && limit > 0 && limit <= 500 && len(q) == 6 && q.Get("sysparm_fields") == fields && q.Get("sysparm_display_value") == "all" && q.Get("sysparm_exclude_reference_link") == "true" && strings.HasSuffix(q.Get("sysparm_query"), "ORDERBYsys_id")
	return offset, limit, valid
}

func filterRows(rows []map[string]any, query string) ([]map[string]any, bool) {
	parts := strings.Split(query, "^")
	if parts[len(parts)-1] != "ORDERBYsys_id" {
		return nil, false
	}
	for _, part := range parts[:len(parts)-1] {
		key, value, isIN := condition(part)
		if key == "" {
			return nil, false
		}
		result := []map[string]any{}
		for _, row := range rows {
			if matches(row, key, value, isIN) {
				result = append(result, row)
			}
		}
		rows = result
	}
	return rows, true
}
func condition(part string) (string, string, bool) {
	for _, key := range []string{"sys_id", "child"} {
		if value, ok := strings.CutPrefix(part, key+"IN"); ok && value != "" {
			return key, value, true
		}
	}
	key, value, ok := strings.Cut(part, "=")
	if ok && value != "" && (key == "sys_id" || key == "name" || key == "ip_address") {
		return key, value, false
	}
	return "", "", false
}
func matches(row map[string]any, key, value string, isIN bool) bool {
	field, ok := row[key].(map[string]any)
	if !ok {
		return false
	}
	actual, _ := field["value"].(string)
	if !isIN {
		return actual == value
	}
	for _, v := range strings.Split(value, ",") {
		if v == actual {
			return true
		}
	}
	return false
}
func field(value string, display ...string) map[string]any {
	label := value
	if len(display) > 0 {
		label = display[0]
	}
	return map[string]any{"value": value, "display_value": label}
}
func ci(id, class, name, ip string) map[string]any {
	return map[string]any{"sys_id": field(id), "sys_class_name": field(class), "name": field(name), "ip_address": field(ip), "fqdn": field(name + ".example.test"), "owned_by": field(strings.Repeat("d", 32), "Synthetic Owner"), "support_group": field(strings.Repeat("e", 32), "Synthetic Operations"), "department": field(strings.Repeat("f", 32), "Synthetic Engineering"), "location": field(strings.Repeat("1", 32), "Synthetic Lab"), "sys_updated_on": field("2026-10-18 01:02:03")}
}
func records(table string) []map[string]any {
	switch table {
	case "cmdb_ci_server":
		return []map[string]any{ci(strings.Repeat("a", 32), table, "synthetic-server", "192.0.2.10"), ci(strings.Repeat("d", 32), table, "synthetic-server-2", "192.0.2.12"), ci(strings.Repeat("e", 32), table, "synthetic-server-3", "192.0.2.13")}
	case "cmdb_ci_service":
		r := ci(strings.Repeat("b", 32), table, "Synthetic Payments", "")
		r["busines_criticality"] = field("2 - somewhat critical")
		return []map[string]any{r}
	case "cmdb_ci_business_app":
		return []map[string]any{ci(strings.Repeat("c", 32), table, "Synthetic Application", "")}
	case "cmdb_rel_ci":
		return []map[string]any{{"sys_id": field(strings.Repeat("2", 32)), "parent": field(strings.Repeat("b", 32), "Synthetic Payments"), "child": field(strings.Repeat("a", 32), "synthetic-server")}}
	default:
		return []map[string]any{}
	}
}
