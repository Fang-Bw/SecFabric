// Package veops simulates the documented CMDB v2.6.2 read API with original fixtures.
// Protocol facts: veops/cmdb v2.6.2 docs/cmdb_api.md and docs/cmdb.sql.
package veops

import (
	"crypto/sha1"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type handler struct {
	credential string
	rows       []map[string]any
}

func New(seed int64, credential string) http.Handler {
	return &handler{credential: credential, rows: []map[string]any{
		{"_id": 101, "_type": 4, "ci_type": "server", "server_name": "secfabric-lab-server", "private_ip": "192.0.2.10", "op_duty": []string{"secfabric-lab-host-owner"}, "rd_duty": []string{"secfabric-lab-developer"}, "env": "test", "os_version": "Synthetic Linux", "custom_note": fmt.Sprintf("synthetic-%d", seed)},
		{"_id": 102, "_type": 5, "ci_type": "vserver", "vserver_name": "secfabric-lab-vserver", "private_ip": "192.0.2.11", "op_duty": []string{"secfabric-lab-vm-owner"}},
		{"_id": 103, "_type": 4, "ci_type": "server", "server_name": "secfabric-lab-legacy", "private_ip": "192.0.2.12", "op_duty": "secfabric-lab-legacy-owner", "rd_duty": nil},
		{"_id": 104, "_type": 4, "ci_type": "server", "server_name": "secfabric-lab-unowned", "private_ip": "192.0.2.13", "op_duty": nil},
		{"_id": 201, "_type": 1, "ci_type": "bu", "bu_name": "secfabric-lab-bu", "bu_owner": "secfabric-lab-bu-owner"},
		{"_id": 202, "_type": 2, "ci_type": "product", "product_name": "secfabric-lab-product", "product_owner": "secfabric-lab-product-owner", "product_owner_email": "secfabric-lab-ops-group@example.invalid"},
		{"_id": 203, "_type": 3, "ci_type": "project", "project_name": "secfabric-lab-project", "op_duty": []string{"secfabric-lab-app-owner"}},
	}}
}
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if !slices.Contains([]string{"/api/v0.1/ci/s", "/api/v0.1/ci_types", "/api/v0.1/ci_relations/s"}, path) {
		reject(w, 404)
		return
	}
	if r.Method != http.MethodGet {
		reject(w, 405)
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || !h.authorized(path, q) {
		reject(w, 401)
		return
	}
	if path == "/api/v0.1/ci_types" {
		if !exactKeys(q, []string{"_key", "_secret"}) {
			reject(w, 400)
			return
		}
		respond(w, map[string]any{"ci_types": []map[string]any{{"id": 1, "name": "bu"}, {"id": 2, "name": "product"}, {"id": 3, "name": "project"}, {"id": 4, "name": "server"}, {"id": 5, "name": "vserver"}}, "numfound": 5})
		return
	}
	rows, ok := h.selectRows(path, q)
	if !ok {
		reject(w, 400)
		return
	}
	page, e1 := strconv.Atoi(q.Get("page"))
	count, e2 := strconv.Atoi(q.Get("count"))
	if e1 != nil || e2 != nil || page < 1 || page > 5000 || count < 1 || count > 100 || q.Get("sort") != "_id" {
		reject(w, 400)
		return
	}
	start := min((page-1)*count, len(rows))
	end := min(start+count, len(rows))
	respond(w, map[string]any{"result": rows[start:end], "numfound": len(rows), "total": end - start, "page": page, "counter": map[string]any{}, "facet": map[string]any{}})
}
func (h *handler) authorized(path string, q url.Values) bool {
	if q.Get("_key") != "fake-veops-key" {
		return false
	}
	keys := make([]string, 0, len(q))
	for key, values := range q {
		if len(values) != 1 {
			return false
		}
		if key != "_key" && key != "_secret" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	text := path + h.credential
	for _, key := range keys {
		text += q.Get(key)
	}
	digest := sha1.Sum([]byte(text))
	return subtle.ConstantTimeCompare([]byte(q.Get("_secret")), []byte(hex.EncodeToString(digest[:]))) == 1
}
func exactKeys(q url.Values, keys []string) bool {
	if len(q) != len(keys) {
		return false
	}
	for _, k := range keys {
		if len(q[k]) != 1 {
			return false
		}
	}
	return true
}
func (h *handler) selectRows(path string, q url.Values) ([]map[string]any, bool) {
	keys := []string{"_key", "_secret", "count", "page", "q", "sort"}
	rows := h.rows
	if path == "/api/v0.1/ci_relations/s" {
		keys = append(keys, "root_id", "reverse", "level")
		if q.Get("reverse") != "1" || q.Get("level") != "1,2,3" || q.Get("q") != "_type:(bu;product;project)" {
			return nil, false
		}
		id, err := strconv.Atoi(q.Get("root_id"))
		if err != nil || id < 1 {
			return nil, false
		}
		rows = []map[string]any{}
		if id == 101 || id == 102 {
			rows = h.rows[4:]
		}
	}
	if !exactKeys(q, keys) {
		return nil, false
	}
	terms := strings.Split(q.Get("q"), ",")
	if !slices.Contains([]string{"_type:server", "_type:vserver", "_type:(bu;product;project)"}, terms[0]) {
		return nil, false
	}
	filters := map[string]string{}
	for _, term := range terms[1:] {
		key, value, ok := strings.Cut(term, ":")
		if !ok || value == "" || !slices.Contains([]string{"_id", "private_ip", "server_name", "vserver_name"}, key) {
			return nil, false
		}
		if _, duplicate := filters[key]; duplicate {
			return nil, false
		}
		filters[key] = value
	}
	selected := []map[string]any{}
	for _, row := range rows {
		if matches(row, terms[0], filters) {
			selected = append(selected, row)
		}
	}
	return selected, true
}
func matches(row map[string]any, typ string, filters map[string]string) bool {
	if typ == "_type:(bu;product;project)" && !slices.Contains([]any{"bu", "product", "project"}, row["ci_type"]) {
		return false
	}
	if typ != "_type:(bu;product;project)" && typ != "_type:"+fmt.Sprint(row["ci_type"]) {
		return false
	}
	for k, v := range filters {
		if !like(fmt.Sprint(row[k]), v) {
			return false
		}
	}
	return true
}
func respond(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}
func reject(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "synthetic contract rejection"})
}

// The upstream DB backend treats underscores as SQL LIKE wildcards.
func like(value, pattern string) bool {
	pattern = strings.ReplaceAll(regexp.QuoteMeta(pattern), "_", ".")
	matched, err := regexp.MatchString("^"+pattern+"$", value)
	return err == nil && matched
}
