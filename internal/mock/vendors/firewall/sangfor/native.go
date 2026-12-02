package sangfor

import (
	"net/http"
	"slices"
	"strings"
)

// NewVersion enables only the additional request shapes of the native packages.
// Legacy flocks adapters retain their existing obj-envelope protocol.
func NewVersion(version string, seed int64, credential string) http.Handler {
	s := New(seed, credential).(*server)
	s.version = version
	s.blockTime = "1d"
	s.blocked = []map[string]any{}
	return s
}
func (s *server) native(w http.ResponseWriter, r *http.Request, route string) bool {
	switch {
	case route == "whiteblacklist" && r.Method == "POST":
		s.nativeBlacklist(w, r)
	case strings.HasPrefix(route, "whiteblacklist/"):
		s.nativeEntry(w, r, strings.TrimPrefix(route, "whiteblacklist/"))
	case route == "blockip":
		s.nativeBlocks(w, r)
	case route == "blockiptime":
		s.nativeTime(w, r)
	case route == "ipgroups" && r.Method == "POST":
		s.nativeGroupCreate(w, r)
	case strings.HasPrefix(route, "ipgroups/") && r.Method == "DELETE":
		name := strings.TrimPrefix(route, "ipgroups/")
		s.groups = slices.DeleteFunc(s.groups, func(row map[string]any) bool { return row["name"] == name })
		respond(w, 200, 0, "ok", map[string]any{})
	default:
		return false
	}
	return true
}
func (s *server) nativeBlacklist(w http.ResponseWriter, r *http.Request) {
	rows := []map[string]any{}
	if strings.Contains(r.URL.Path, "/batch/") {
		if !decode(w, r, &rows) {
			respond(w, 400, 22, "invalid batch", "")
			return
		}
	} else {
		var row map[string]any
		if !decode(w, r, &row) {
			respond(w, 400, 22, "invalid entry", "")
			return
		}
		rows = append(rows, row)
	}
	for _, row := range rows {
		if target, ok := row["url"].(string); !ok || target == "" {
			respond(w, 400, 22, "missing target", "")
			return
		}
	}
	if r.URL.Query().Get("_method") == "delete" {
		s.nativeBatchDelete(rows)
		respond(w, 200, 0, "ok", rows)
		return
	}
	for _, row := range rows {
		if slices.ContainsFunc(s.entries, func(old map[string]any) bool { return old["url"] == row["url"] && old["type"] == row["type"] }) {
			respond(w, 200, 17, "already present", "")
			return
		}
		if row["domain"] == nil {
			row["domain"] = 0
		}
		if row["isDefault"] == nil {
			row["isDefault"] = false
		}
		if row["createTime"] == nil {
			row["createTime"] = "2026-10-07 00:00:00"
		}
		s.entries = append(s.entries, row)
	}
	if strings.Contains(r.URL.Path, "/batch/") {
		respond(w, 200, 0, "ok", rows)
		return
	}
	respond(w, 200, 0, "ok", rows[0])
}
func (s *server) nativeBatchDelete(rows []map[string]any) {
	for _, row := range rows {
		s.entries = slices.DeleteFunc(s.entries, func(old map[string]any) bool {
			return old["url"] == row["url"] && (row["type"] == nil || old["type"] == row["type"])
		})
	}
}
func (s *server) nativeEntry(w http.ResponseWriter, r *http.Request, target string) {
	kind := r.URL.Query().Get("type")
	index := slices.IndexFunc(s.entries, func(row map[string]any) bool { return row["url"] == target && (kind == "" || row["type"] == kind) })
	if index < 0 {
		respond(w, 200, 1004, "missing entry", "")
		return
	}
	row := s.entries[index]
	if r.Method == "DELETE" {
		s.entries = slices.Delete(s.entries, index, index+1)
	} else if r.Method != "GET" {
		respond(w, 405, 22, "method not allowed", "")
		return
	}
	respond(w, 200, 0, "ok", row)
}
func (s *server) nativeBlocks(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		s.list(w, r, s.blocked)
		return
	}
	if r.Method != "POST" {
		respond(w, 405, 22, "method not allowed", "")
		return
	}
	if r.URL.Query().Get("_method") == "delete" {
		s.nativeBlockDelete(w, r)
		return
	}
	var row map[string]any
	if !decode(w, r, &row) {
		respond(w, 400, 22, "invalid block", "")
		return
	}
	s.blocked = append(s.blocked, row)
	respond(w, 200, 0, "ok", row)
}
func (s *server) nativeBlockDelete(w http.ResponseWriter, r *http.Request) {
	var rows []map[string]any
	if !decode(w, r, &rows) {
		respond(w, 400, 22, "invalid block deletion", "")
		return
	}
	for _, row := range rows {
		s.blocked = slices.DeleteFunc(s.blocked, func(old map[string]any) bool { return sameBlockedTarget(old, row) })
	}
	respond(w, 200, 0, "ok", rows)
}
func sameBlockedTarget(old, row map[string]any) bool {
	for _, key := range []string{"srcIP", "dstIP", "dns", "url"} {
		list, ok := old[key].([]any)
		if ok && len(list) == 1 && list[0] == row[key] {
			return old["scope"] == row["scope"] || (old["scope"] == nil && row["scope"] == "GLOBAL")
		}
	}
	return false
}
func (s *server) nativeTime(w http.ResponseWriter, r *http.Request) {
	if r.Method == "PATCH" {
		var body struct{ BlockTime string }
		if !decode(w, r, &body) || body.BlockTime == "" {
			respond(w, 400, 22, "missing duration", "")
			return
		}
		s.blockTime = body.BlockTime
	} else if r.Method != "GET" {
		respond(w, 405, 22, "method not allowed", "")
		return
	}
	respond(w, 200, 0, "ok", map[string]any{"blockTime": s.blockTime})
}
func (s *server) nativeGroupCreate(w http.ResponseWriter, r *http.Request) {
	var row map[string]any
	if !decode(w, r, &row) || row["name"] == nil {
		respond(w, 400, 22, "missing group", "")
		return
	}
	if slices.ContainsFunc(s.groups, func(old map[string]any) bool { return old["name"] == row["name"] }) {
		respond(w, 200, 17, "already present", "")
		return
	}
	s.groups = append(s.groups, row)
	respond(w, 200, 0, "ok", row)
}

// nativeRoute prevents one firmware mock from proving another firmware's API.
func (s *server) nativeRoute(r *http.Request, route string) bool {
	batch := strings.Contains(r.URL.Path, "/batch/")
	if route == "login" {
		return !batch && r.Method == http.MethodPost
	}
	switch s.version {
	case "45":
		return r.Method == http.MethodPost && ((batch && route == "whiteblacklist") || (!batch && route == "logout"))
	case "35r1":
		return !batch && ((route == "whiteblacklist" && (r.Method == "GET" || r.Method == "POST")) || (strings.HasPrefix(route, "whiteblacklist/") && (r.Method == "GET" || r.Method == "DELETE")))
	case "95":
		if batch {
			return r.Method == "POST" && (route == "whiteblacklist" || route == "blockip")
		}
		return native95Route(r.Method, route)
	default:
		return false
	}
}
func native95Route(method, route string) bool {
	if method == "GET" {
		return slices.Contains([]string{"keepalive", "whiteblacklist", "blockip", "blockiptime", "ipgroups", "securitys"}, route) || strings.HasPrefix(route, "ipgroups/") || strings.HasPrefix(route, "securitys/")
	}
	if method == "POST" {
		return slices.Contains([]string{"logout", "ipgroups", "sessions"}, route)
	}
	if method == "PATCH" {
		return route == "blockiptime" || route == "sessions/status"
	}
	return method == "DELETE" && strings.HasPrefix(route, "ipgroups/")
}
