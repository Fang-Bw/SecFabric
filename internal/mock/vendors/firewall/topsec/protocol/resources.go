package protocol

import (
	"maps"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

type resourceKey struct{ family, scope, name string }
type resourceContract struct{ method, path, family, action, scopeField string }

// Paths and resource identities are independent protocol facts. An operation's
// command name is never itself an object identity: add/modify/delete act on the
// same named resource within its family and security-policy scope.
var signedResources = map[string]resourceContract{
	"waf_ip_group_show":             {"GET", "/home/default/show/", "ip", "show", ""},
	"waf_ip_group_add":              {"POST", "/home/default/add/", "ip", "add", ""},
	"waf_ip_group_delete":           {"POST", "/home/default/delete/", "ip", "delete", ""},
	"waf_server_policy_show":        {"GET", "/home/default/show/", "server", "show", ""},
	"waf_server_policy_add":         {"POST", "/home/default/add/", "server", "add", ""},
	"waf_server_policy_modify":      {"POST", "/home/default/modify/", "server", "modify", ""},
	"waf_server_policy_delete":      {"POST", "/home/default/delete/", "server", "delete", ""},
	"waf_url_rewrite_show_name":     {"GET", "/home/default/show/", "custom", "show", "security-policy"},
	"waf_user_policy_delete":        {"POST", "/home/default/delete/", "custom", "delete", "security-policy"},
	"waf_defence_policy_show":       {"GET", "/home/default/show/", "defence", "show", "security-policy"},
	"waf_rule_action_show_ruletype": {"GET", "/home/default/show/", "rule-actions", "show", "security-policy"},
	"/SE/Security/userDefinedAdd/":  {"POST", "/SE/Security/userDefinedAdd/", "custom", "add", "security_policy"},
	"/SE/Security/userDefinedEdit/": {"POST", "/SE/Security/userDefinedEdit/", "custom", "modify", "security_policy"},
	"/SE/builtRule/showList/":       {"GET", "/SE/builtRule/showList/", "built-rules", "show", "security_policy"},
	"/SE/builtRule/searchList/":     {"GET", "/SE/builtRule/searchList/", "built-rules", "show", "security_policy"},
}
var reusableResources = map[string]resourceContract{
	"waf_ip_group_add":          {"POST", "/api/v1/ip_group_add", "ip", "add", ""},
	"waf_ip_group_delete":       {"POST", "/api/v1/ip_group_delete", "ip", "delete", ""},
	"waf_ip_group_show":         {"POST", "/api/v1/ip_group_show", "ip", "show", ""},
	"waf_user_policy_ui_add":    {"POST", "/api/v1/user_policy_add", "custom", "add", "security-policy"},
	"waf_user_policy_delete":    {"POST", "/api/v1/user_policy_delete", "custom", "delete", "security-policy"},
	"waf_user_policy_modify_ui": {"POST", "/api/v1/user_policy_modify", "custom", "modify", "security-policy"},
	"waf_url_rewrite_show_name": {"POST", "/api/v1/user_policy_show", "custom", "show", "security-policy"},
}

func validSignedFields(form url.Values, command string) bool {
	for field := range form {
		if strings.HasPrefix(field, "commands[") && !knownCommandField(field, command) {
			return false
		}
	}
	return true
}
func knownCommandField(field, command string) bool {
	fields, known := commandOrder[command]
	if !known {
		return false
	}
	prefix := "commands[0][" + command + "]"
	if len(fields) == 0 {
		return field == prefix
	}
	for _, name := range fields {
		if field == prefix+"["+name+"]" {
			return true
		}
	}
	return false
}
func (s *server) resourceResponse(w http.ResponseWriter, contract resourceContract, values map[string]string, reusable bool) {
	key := resourceKey{family: contract.family, scope: values[contract.scopeField], name: values["name"]}
	if contract.scopeField != "" && strings.TrimSpace(key.scope) == "" {
		reject(w, 400)
		return
	}
	if contract.action == "show" {
		rows := s.resourceRows(key)
		reply(w, map[string]any{"result": resourceResult(true, reusable), "rows": rows, "total": len(rows)})
		return
	}
	if strings.TrimSpace(key.name) == "" {
		reject(w, 400)
		return
	}
	ok := s.mutateResource(contract.action, key, values)
	reply(w, map[string]any{"result": resourceResult(ok, reusable)})
}
func resourceResult(ok, reusable bool) any {
	if !reusable {
		return ok
	}
	if ok {
		return "success"
	}
	return "failed"
}
func (s *server) mutateResource(action string, key resourceKey, values map[string]string) bool {
	prior, exists := s.resources[key]
	switch action {
	case "add":
		if exists {
			return false
		}
		s.resources[key] = maps.Clone(values)
	case "modify":
		if !exists {
			return false
		}
		next := maps.Clone(prior)
		maps.Copy(next, values)
		s.resources[key] = next
	case "delete":
		if !exists {
			return false
		}
		delete(s.resources, key)
	default:
		return false
	}
	return true
}
func (s *server) resourceRows(query resourceKey) []map[string]string {
	rows := []map[string]string{}
	for key, value := range s.resources {
		if key.family != query.family || key.scope != query.scope {
			continue
		}
		if query.name != "" && key.name != query.name {
			continue
		}
		rows = append(rows, maps.Clone(value))
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i]["name"] < rows[j]["name"] })
	return rows
}
