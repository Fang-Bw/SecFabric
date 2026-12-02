// Package blueking provides an original, read-only CMDB APIGW contract simulator.
// Request facts: TencentBlueKing/bk-cmdb docs/apidoc/apigw/open/en and resource YAML.
// All records and credentials are synthetic; no upstream implementation is used.
package blueking

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
)

type handler struct {
	credential string
	hosts      []map[string]any
}
type page struct {
	Start int    `json:"start"`
	Limit int    `json:"limit"`
	Sort  string `json:"sort"`
}
type rule struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}
type filter struct {
	Condition string `json:"condition"`
	Rules     []rule `json:"rules"`
}
type request struct {
	Business       int      `json:"bk_biz_id"`
	Fields         []string `json:"fields"`
	Page           page     `json:"page"`
	HostFilter     *filter  `json:"host_property_filter"`
	BusinessFilter *filter  `json:"biz_property_filter"`
}

func New(_ int64, credential string) http.Handler {
	hosts := make([]map[string]any, 503)
	for i := range hosts {
		hosts[i] = map[string]any{"bk_host_id": float64(101 + i), "bk_host_name": fmt.Sprintf("inventory-%03d", i), "bk_host_innerip": fmt.Sprintf("198.51.100.%d", i%200+1), "bk_host_outerip": "", "bk_cloud_id": float64(0), "bk_os_name": "Linux", "bk_os_type": "1", "operator": "inventory-owner", "bk_bak_operator": "backup-owner"}
	}
	hosts[0]["bk_host_name"] = "commerce-01"
	hosts[0]["bk_host_innerip"] = "192.0.2.10"
	hosts[0]["operator"] = "host-owner"
	hosts[1]["bk_host_name"] = "commerce-isolated"
	hosts[1]["bk_host_innerip"] = "192.0.2.10"
	hosts[1]["bk_cloud_id"] = float64(1)
	hosts[1]["operator"] = "isolated-owner"
	return &handler{credential: credential, hosts: hosts}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !h.authorized(r) {
		reject(w, 401, "Authentication failed")
		return
	}
	if r.Method != http.MethodPost {
		reject(w, 405, "POST required")
		return
	}
	maxPage, sortField := route(r.URL.Path)
	if maxPage == 0 {
		reject(w, 404, "Unknown CMDB resource")
		return
	}
	if r.URL.RawQuery != "" {
		reject(w, 400, "Pagination belongs in the JSON body")
		return
	}
	var in request
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&in) != nil || decoder.Decode(&struct{}{}) != io.EOF {
		reject(w, 400, "Invalid request body")
		return
	}
	if in.Page.Start < 0 || in.Page.Limit < 1 || in.Page.Limit > maxPage || in.Page.Sort != sortField {
		reject(w, 400, "Invalid pagination")
		return
	}
	rows, err := h.rows(r.URL.Path, in)
	if err != nil {
		reject(w, 400, "Invalid CMDB query")
		return
	}
	total := len(rows)
	start := min(in.Page.Start, total)
	end := min(start+in.Page.Limit, total)
	field := "info"
	if r.URL.Path == "/api/v3/host/topo/relation/read" {
		field = "data"
	}
	respond(w, 200, map[string]any{"result": true, "bk_error_code": 0, "bk_error_msg": "success", "permission": nil, "data": map[string]any{"count": total, field: rows[start:end]}})
}

func route(path string) (int, string) {
	switch path {
	case "/api/v3/hosts/app/2/list_hosts":
		return 500, "bk_host_id"
	case "/api/v3/biz/search/0":
		return 200, "bk_biz_id"
	case "/api/v3/host/topo/relation/read":
		return 200, ""
	default:
		return 0, ""
	}
}

func (h *handler) authorized(r *http.Request) bool {
	var auth map[string]string
	if json.Unmarshal([]byte(r.Header.Get("X-Bkapi-Authorization")), &auth) != nil {
		return false
	}
	return len(auth) == 3 && auth["bk_app_code"] == "fake-blueking-app" && auth["bk_username"] == "demo-reader" && auth["bk_app_secret"] == h.credential
}

func (h *handler) rows(path string, in request) ([]map[string]any, error) {
	switch path {
	case "/api/v3/hosts/app/2/list_hosts":
		return h.hostRows(in)
	case "/api/v3/biz/search/0":
		return businessRows(in)
	default:
		return h.topologyRows(in)
	}
}

func (h *handler) hostRows(in request) ([]map[string]any, error) {
	allowed := []string{"bk_host_id", "bk_host_name", "bk_host_innerip", "bk_host_outerip", "bk_cloud_id", "bk_os_name", "bk_os_type", "operator", "bk_bak_operator"}
	if in.Business != 2 || in.BusinessFilter != nil || !validFields(in.Fields, allowed) || !validFilter(in.HostFilter, []string{"bk_host_innerip", "bk_host_name", "bk_host_id", "bk_cloud_id"}) {
		return nil, fmt.Errorf("host query")
	}
	return selectRows(h.hosts, in.HostFilter, in.Fields), nil
}

func businessRows(in request) ([]map[string]any, error) {
	allowed := []string{"bk_biz_id", "bk_biz_name", "bk_biz_maintainer", "bk_biz_developer", "bk_biz_productor", "bk_biz_tester"}
	if in.Business != 0 || in.HostFilter != nil || !validFields(in.Fields, allowed) || !validFilter(in.BusinessFilter, []string{"bk_biz_id"}) {
		return nil, fmt.Errorf("business query")
	}
	row := map[string]any{"bk_biz_id": float64(2), "bk_biz_name": "Commerce", "bk_biz_maintainer": "biz-maintainer", "bk_biz_developer": "biz-developer", "bk_biz_productor": "biz-product", "bk_biz_tester": "biz-tester"}
	return selectRows([]map[string]any{row}, in.BusinessFilter, in.Fields), nil
}

func (h *handler) topologyRows(in request) ([]map[string]any, error) {
	if in.Business != 2 || len(in.Fields) != 0 || in.HostFilter != nil || in.BusinessFilter != nil {
		return nil, fmt.Errorf("topology query")
	}
	rows := make([]map[string]any, len(h.hosts))
	for i, host := range h.hosts {
		rows[i] = map[string]any{"bk_biz_id": float64(2), "bk_host_id": host["bk_host_id"], "bk_set_id": float64(21), "bk_module_id": float64(31 + i%2), "bk_supplier_account": "0"}
	}
	return rows, nil
}

func validFields(fields, allowed []string) bool {
	if len(fields) == 0 {
		return false
	}
	for _, f := range fields {
		if !slices.Contains(allowed, f) {
			return false
		}
	}
	return true
}

func validFilter(f *filter, allowed []string) bool {
	if f == nil {
		return true
	}
	if f.Condition != "AND" || len(f.Rules) == 0 || len(f.Rules) > 4 {
		return false
	}
	for _, r := range f.Rules {
		if r.Operator != "equal" || !slices.Contains(allowed, r.Field) || !validValue(r) {
			return false
		}
	}
	return true
}

func validValue(r rule) bool {
	if r.Field == "bk_host_innerip" || r.Field == "bk_host_name" {
		v, ok := r.Value.(string)
		return ok && v != ""
	}
	v, ok := r.Value.(float64)
	return ok && v >= 0 && v == float64(int64(v))
}

func selectRows(rows []map[string]any, f *filter, fields []string) []map[string]any {
	result := []map[string]any{}
	for _, row := range rows {
		if !matches(row, f) {
			continue
		}
		selected := map[string]any{}
		for _, key := range fields {
			selected[key] = row[key]
		}
		result = append(result, selected)
	}
	return result
}

func matches(row map[string]any, f *filter) bool {
	if f == nil {
		return true
	}
	for _, r := range f.Rules {
		if !matchRule(row, r) {
			return false
		}
	}
	return true
}

func matchRule(row map[string]any, r rule) bool {
	if r.Field == "bk_host_innerip" {
		return slices.Contains(strings.Split(row[r.Field].(string), ","), r.Value.(string))
	}
	return reflect.DeepEqual(row[r.Field], r.Value)
}

func reject(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]any{"result": false, "bk_error_code": status, "bk_error_msg": message, "data": nil})
}
func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
