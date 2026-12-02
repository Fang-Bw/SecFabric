// Package qingteng implements independently authored protocol mocks for two HIDS versions.
package qingteng

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type record = map[string]any

const assetPrefix = "/oapi/com-qt-app-asset/service-asset"
const agentPrefix = "/oapi/com-qt-os-agent/service-agent2"
const idsPrefix = "/oapi/com-qt-app-ids/service-ids"
const baselinePrefix = "/oapi/com-qt-app-baseline/service-baseline"

// NewV5 returns a token-authenticated mock with neutral, fixed identities.
// Filters select stored records and never create records from query inputs.
func NewV5(seed int64, credential string) http.Handler {
	rows := sampleRecords()
	_ = seed
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+credential {
			send(w, 401, record{"error": "unauthorized"})
			return
		}
		serveV5(w, r, rows)
	})
}
func sampleRecords() map[string]record {
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]record{
		"host":      sampleHost(now),
		"agent":     sampleAgent(now),
		"detection": sampleDetection(now),
		"response":  sampleResponse(now),
		"baseline":  sampleBaseline(now),
		"task":      sampleTask(now),
		"status":    sampleStatus(now),
		"result":    sampleResult(now),
	}
}
func sampleHost(now string) record {
	return record{"id": "host-neutral-01", "name": "lab-node-01", "main_ip": "192.0.2.41", "agent_id": "agent-neutral-01", "agent_status": "online", "os": record{"type": "linux", "arch": "x86_64", "dist": "Debian", "version": "12", "kernel_version": "6.1"}, "group": record{"id": "group-neutral", "name": "Lab"}, "internal_ips": []any{"192.0.2.41"}, "first_seen": now, "last_seen": now}
}
func sampleAgent(now string) record {
	return record{"agent_id": "agent-neutral-01", "state": "online", "hostname": "lab-node-01", "ip": "192.0.2.41", "version": "5.0", "os_type": "linux", "os_version": "12", "created_at": now}
}
func sampleDetection(now string) record {
	return record{"base_info": record{"detection_id": "detection-neutral-01", "detection_code": "N-001", "severity": "high", "status": "pending", "detection_type": "brute_force", "detection_title": "Repeated authentication failures", "detection_time": now, "last_detection_time": now, "host_ip": "192.0.2.41", "hostname": "lab-node-01", "agent_id": "agent-neutral-01"}, "detail_info": record{"handle_suggestion": "Review the authentication source", "action_desc": "Repeated failed logins"}}
}
func sampleResponse(now string) record {
	return record{"result_id": "response-neutral-01", "element_id": "element-neutral-01", "element_type": "Process", "agent_id": "agent-neutral-01", "host_id": "host-neutral-01", "host_ip": "192.0.2.41", "hostname": "lab-node-01", "operation_method": "KILL_PROCESS", "operation_type": "MANUAL", "operation_status": "success", "operator": "lab-operator", "create_time": now, "source": "manual"}
}
func sampleBaseline(now string) record {
	return record{"uuid": "baseline-neutral-01", "name": "Linux account review", "category_id": "category-neutral", "category": "Linux", "cpu_arch": "x86_64", "active": true, "created_at": now, "updated_at": now, "check_item_ids": []any{"check-neutral-01"}}
}
func sampleTask(now string) record {
	return record{"task_id": "task-neutral-01", "name": "Scheduled account review", "baseline_name": []any{"Linux account review"}, "passed": 0.5, "last_executed_at": now, "created_at": now, "is_executing": false, "editable": true}
}
func sampleStatus(now string) record {
	return record{"task_id": "task-neutral-01", "is_executing": false, "last_executed_at": now, "passed": 0.5, "task_status": "completed", "last_execute_record_id": "execution-neutral-01"}
}
func sampleResult(now string) record {
	return record{"uuid": "result-neutral-01", "task_id": "task-neutral-01", "baseline_id": "baseline-neutral-01", "execute_record_id": "execution-neutral-01", "agent_id": "agent-neutral-01", "check_id": "check-neutral-01", "code": 1, "flag": 0, "error": "", "data": "review required", "check_object_id": "object-neutral-01", "created_at": now}
}

func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func bodyObject(r *http.Request) (record, error) {
	v := record{}
	if r.Method == http.MethodGet {
		return v, nil
	}
	err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&v)
	return v, err
}
func object(v any) record {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return record{}
}
func scalar(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
func number(v any, fallback int) int {
	if n, ok := v.(float64); ok {
		return int(n)
	}
	return fallback
}
func listContains(v any, want string) bool {
	xs, ok := v.([]any)
	if !ok {
		return false
	}
	for _, x := range xs {
		if scalar(x) == want {
			return true
		}
	}
	return false
}
func accepted(row, query record) bool {
	for key, want := range query {
		if !matches(row, key, want) {
			return false
		}
	}
	return true
}
func matches(row record, key string, want any) bool {
	names := map[string]string{"ip_like": "main_ip", "name_like": "name", "host_name_like": "hostname", "agent_id_like": "agent_id", "ids": "id", "agent_ids": "agent_id", "detection_ids": "detection_id", "severities": "severity", "statuses": "status", "detection_types": "detection_type", "check_ids": "check_id", "operation_methods": "operation_method", "operation_types": "operation_type", "operation_statuses": "operation_status"}
	if key == "start_time" || key == "end_time" {
		return withinTime(row, key, want)
	}
	actual := key
	if mapped, ok := names[key]; ok {
		actual = mapped
	}
	value, ok := row[actual]
	if !ok {
		return false
	}
	if strings.HasSuffix(key, "_like") {
		return strings.Contains(scalar(value), scalar(want))
	}
	if _, ok := want.([]any); ok {
		return listContains(want, scalar(value))
	}
	return scalar(value) == scalar(want)
}
func withinTime(row record, key string, want any) bool {
	field := "detection_time"
	if _, ok := row[field]; !ok {
		field = "create_time"
	}
	at, err := time.Parse(time.RFC3339, scalar(row[field]))
	if err != nil {
		return false
	}
	boundary := int64(number(want, 0))
	if value, ok := want.(string); ok {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return false
		}
		boundary = parsed.Unix()
	}
	if key == "start_time" {
		return at.Unix() >= boundary
	}
	return at.Unix() <= boundary
}

type listRoute struct {
	key, envelope string
	count         bool
}

func serveV5(w http.ResponseWriter, r *http.Request, rows map[string]record) {
	if serveShenruiDocumented(w, r) {
		return
	}
	routes := map[string]listRoute{
		assetPrefix + "/v1/hosts/list": {"host", "data", false}, assetPrefix + "/v1/hosts/count": {"host", "", true},
		agentPrefix + "/v1/host-agent/agents/list": {"agent", "data", false}, agentPrefix + "/v1/host-agent/agents/count": {"agent", "", true},
		idsPrefix + "/v1/detections": {"detection", "detections", false}, idsPrefix + "/v1/elements/operation/results": {"response", "data", false}, idsPrefix + "/v1/elements/operation/history": {"response", "data", false}, idsPrefix + "/v1/elements/operation/element-infos": {"response", "data", false},
		baselinePrefix + "/v1/baselines/list": {"baseline", "data", false}, baselinePrefix + "/v1/tasks/list": {"task", "baseline_task", false}, baselinePrefix + "/v1/tasks/task-neutral-01/results/baseline-neutral-01/list": {"result", "results", false},
	}
	route, ok := routes[r.URL.Path]
	if !ok || r.Method != "POST" {
		serveV5Detail(w, r, rows)
		return
	}
	body, err := bodyObject(r)
	if err != nil {
		send(w, 400, record{"error": "invalid_json"})
		return
	}
	query := object(body["query"])
	if rejection := requiredResponseQuery(r.URL.Path, query); rejection != nil {
		send(w, 400, rejection)
		return
	}
	row := rows[route.key]
	if r.URL.Path == idsPrefix+"/v1/elements/operation/history" {
		// History is queried per element type; the synthetic row follows the request.
		row = cloneRecord(row)
		row["element_type"] = query["element_type"]
	}
	filterRow := row
	if route.key == "detection" {
		filterRow = object(row["base_info"])
	}
	selected := []any{}
	if accepted(filterRow, query) {
		selected = append(selected, row)
	}
	if route.count {
		send(w, 200, record{"total": len(selected)})
		return
	}
	total := len(selected)
	page, size := number(body["page"], 0), number(body["size"], 50)
	if page < 0 || size < 1 {
		send(w, 400, record{"error": "invalid_page"})
		return
	}
	start := page * size
	if start >= len(selected) {
		selected = []any{}
	} else {
		end := start + size
		if end > len(selected) {
			end = len(selected)
		}
		selected = selected[start:end]
	}
	payload := record{route.envelope: selected}
	if route.envelope != "baseline_task" && route.envelope != "results" && route.key != "host" && route.key != "agent" && route.key != "baseline" {
		payload["total"] = total
	}
	send(w, 200, payload)
}

// Shenrui 5.1.x rejects operation results without operation_methods and
// operation history without element_type (manual: both mandatory; observed on
// 5.1.6.22 and 5.1.9.0 as HTTP 400 with these codes).
func requiredResponseQuery(path string, query record) record {
	switch path {
	case idsPrefix + "/v1/elements/operation/results":
		if methods, ok := query["operation_methods"].([]any); !ok || len(methods) == 0 {
			return record{"code": "0x20310306", "message": "App.Ids.Element.OperationMethodIsEmpty"}
		}
	case idsPrefix + "/v1/elements/operation/history":
		if scalar(query["element_type"]) == "" {
			return record{"code": "0x20310305", "message": "App.Ids.Element.TypeIsEmpty"}
		}
	}
	return nil
}

func cloneRecord(in record) record {
	out := make(record, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func serveV5Detail(w http.ResponseWriter, r *http.Request, rows map[string]record) {
	routes := map[string]any{assetPrefix + "/v1/hosts/host-neutral-01": rows["host"], baselinePrefix + "/v1/baselines/baseline-neutral-01": rows["baseline"], baselinePrefix + "/v1/tasks/task-neutral-01/status": record{"task_status": []any{rows["status"]}}}
	if payload, ok := routes[r.URL.Path]; ok && r.Method == "GET" {
		send(w, 200, payload)
		return
	}
	send(w, 404, record{"error": "not_found"})
}

// NewV34 implements documented signed reads and an isolated in-memory write model.
func NewV34(seed int64, credential string) http.Handler {
	company := fmt.Sprintf("fake-company-%d", seed)
	jwt := fmt.Sprintf("fake-jwt-%d", seed)
	signKey := fmt.Sprintf("fake-sign-key-%d", seed)
	isolated := map[string]record{
		"agent-neutral-02": {"id": "isolation-neutral-02", "agentId": "agent-neutral-02", "displayIp": "192.0.2.42", "hostname": "lab-node-02", "status": 2, "direction": "all", "ipList": []any{}, "portList": []any{}, "remark": "synthetic inventory"},
		"agent-neutral-03": {"id": "isolation-neutral-03", "agentId": "agent-neutral-03", "displayIp": "192.0.2.43", "hostname": "lab-node-03", "status": 2, "direction": "all", "ipList": []any{}, "portList": []any{}, "remark": "synthetic inventory"},
	}
	var mu sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			send(w, 400, record{"message": "invalid_body"})
			return
		}
		body := record{}
		if len(raw) > 0 && json.Unmarshal(raw, &body) != nil {
			send(w, 400, record{"message": "invalid_json"})
			return
		}
		if r.Method == "POST" && r.URL.Path == "/v1/api/auth" {
			if scalar(body["username"]) != "demo" || scalar(body["password"]) != credential {
				send(w, 401, record{"message": "invalid_credentials"})
				return
			}
			send(w, 200, record{"success": true, "errorCode": nil, "errorDesc": nil, "data": record{"comId": company, "jwt": jwt, "signKey": signKey}})
			return
		}
		if !validV34Signature(r, raw, company, jwt, signKey) {
			send(w, 401, record{"message": "invalid_signature"})
			return
		}
		mu.Lock()
		defer mu.Unlock()
		serveV34(w, r, body, isolated)
	})
}
func validV34Signature(r *http.Request, body []byte, company, jwt, key string) bool {
	if r.Header.Get("Authorization") != "Bearer "+jwt || r.Header.Get("comId") != company {
		return false
	}
	ts := r.Header.Get("timestamp")
	if _, err := strconv.ParseInt(ts, 10, 64); err != nil {
		return false
	}
	payload := string(body)
	if r.Method == "GET" {
		keys := []string{}
		for key := range r.URL.Query() {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		payload = ""
		for _, key := range keys {
			payload += key + r.URL.Query().Get(key)
		}
	}
	hash := sha1.Sum([]byte(company + payload + ts + key))
	return r.Header.Get("sign") == hex.EncodeToString(hash[:])
}
