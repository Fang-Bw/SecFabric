// Package itop implements a synthetic read-only iTop REST/JSON 1.3 contract.
package itop

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

const ciFields = "id,name,finalclass,org_id,organization_name,business_criticity"

var outputFields = map[string]string{"Server": ciFields + ",managementip,osfamily_name", "VirtualMachine": ciFields + ",managementip,osfamily_name", "ApplicationSolution": ciFields, "lnkContactToFunctionalCI": "id,functionalci_id,contact_id", "Contact": "id,name,friendlyname,finalclass,email"}
var clause = regexp.MustCompile(`^(managementip|name|id|org_id) = ("[A-Za-z0-9_.:-]+"|[0-9]+)$`)
var ids = regexp.MustCompile(`^(functionalci_id|id) IN \(([0-9]+(?:,[0-9]+)*)\)$`)

type query struct {
	Operation string `json:"operation"`
	Class     string `json:"class"`
	Key       string `json:"key"`
	Fields    string `json:"output_fields"`
}

// New returns a fresh mock; it never connects to a running iTop instance.
func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/webservices/rest.php" {
			http.NotFound(w, r)
			return
		}
		if len(r.URL.Query()) != 1 || r.URL.Query().Get("version") != "1.3" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") || r.ParseForm() != nil {
			http.Error(w, "invalid REST 1.3 request", 400)
			return
		}
		if !authenticated(r, credential) {
			http.Error(w, "authentication required", 401)
			return
		}
		var q query
		decoder := json.NewDecoder(strings.NewReader(r.PostForm.Get("json_data")))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&q) != nil || decoder.Decode(new(any)) != io.EOF || q.Operation != "core/get" || outputFields[q.Class] == "" || q.Fields != outputFields[q.Class] {
			http.Error(w, "invalid core/get request", 400)
			return
		}
		rows, ok := filter(records(q.Class), q)
		if !ok {
			http.Error(w, "unsupported OQL", 400)
			return
		}
		objects := map[string]any{}
		for _, r := range rows {
			class := r["finalclass"].(string)
			id := r["id"].(string)
			objects[class+"::"+id] = map[string]any{"code": 0, "class": class, "key": id, "fields": r}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "synthetic result", "objects": objects})
	})
}
func authenticated(r *http.Request, credential string) bool {
	if token := r.Header.Get("Auth-Token"); token != "" {
		return token == credential && len(r.PostForm) == 1
	}
	return len(r.PostForm) == 3 && r.PostForm.Get("auth_user") == "demo" && r.PostForm.Get("auth_pwd") == credential
}
func filter(rows []map[string]any, q query) ([]map[string]any, bool) {
	rest, ok := strings.CutPrefix(q.Key, "SELECT "+q.Class)
	if !ok {
		return nil, false
	}
	if rest == "" {
		return rows, true
	}
	where, ok := strings.CutPrefix(rest, " WHERE ")
	if !ok {
		return nil, false
	}
	for _, part := range strings.Split(where, " AND ") {
		key, values, ok := predicate(part)
		if !ok {
			return nil, false
		}
		result := []map[string]any{}
		for _, r := range rows {
			value, exists := r[key].(string)
			if !exists {
				return nil, false
			}
			if values[value] {
				result = append(result, r)
			}
		}
		rows = result
	}
	return rows, true
}
func predicate(text string) (string, map[string]bool, bool) {
	if match := ids.FindStringSubmatch(text); match != nil {
		values := map[string]bool{}
		for _, id := range strings.Split(match[2], ",") {
			values[id] = true
		}
		return match[1], values, true
	}
	match := clause.FindStringSubmatch(text)
	if match == nil {
		return "", nil, false
	}
	value := match[2]
	if strings.HasPrefix(value, "\"") {
		var err error
		value, err = strconv.Unquote(value)
		if err != nil {
			return "", nil, false
		}
	}
	return match[1], map[string]bool{value: true}, true
}
func asset(id, class, name, ip string) map[string]any {
	r := map[string]any{"id": id, "finalclass": class, "name": name, "org_id": "1", "organization_name": "Synthetic Organization", "business_criticity": "high"}
	if class != "ApplicationSolution" {
		r["managementip"] = ip
		r["osfamily_name"] = "Linux"
	}
	return r
}
func records(class string) []map[string]any {
	switch class {
	case "Server":
		return []map[string]any{asset("101", class, "synthetic-server", "192.0.2.10")}
	case "VirtualMachine":
		return []map[string]any{asset("102", class, "synthetic-vm", "192.0.2.11")}
	case "ApplicationSolution":
		return []map[string]any{asset("201", class, "Synthetic Payments", "")}
	case "lnkContactToFunctionalCI":
		return []map[string]any{{"id": "301", "finalclass": class, "functionalci_id": "101", "contact_id": "401"}, {"id": "302", "finalclass": class, "functionalci_id": "101", "contact_id": "402"}}
	case "Contact":
		return []map[string]any{{"id": "401", "finalclass": "Person", "name": "Operator", "friendlyname": "Synthetic Operator", "email": "operator@example.test"}, {"id": "402", "finalclass": "Team", "name": "Synthetic Operations", "friendlyname": "Synthetic Operations", "email": "operations@example.test"}}
	default:
		return []map[string]any{}
	}
}
