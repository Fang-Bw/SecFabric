// Package servicenow implements an independently authored Table API simulator.
// It models documented base workflows, not an arbitrary customer's business rules.
package servicenow

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

type server struct {
	mu         sync.Mutex
	credential string
	next       int64
	records    map[string]map[string]map[string]string
	journals   []map[string]string
}

// New returns a deterministic, stateful handler; its host owns the listener.
func New(seed int64, credential string) http.Handler {
	s := &server{credential: credential, next: 100, records: map[string]map[string]map[string]string{}}
	for _, table := range []string{"incident", "change_request", "problem"} {
		s.seed(table, seed)
	}
	return s
}
func (s *server) seed(table string, seed int64) {
	s.records[table] = map[string]map[string]string{}
	states := map[string][]string{"incident": {"1", "2", "3"}, "change_request": {"0", "-5", "-1"}, "problem": {"106", "101", "103"}}[table]
	for i := 1; i <= 3; i++ {
		row := s.record(table, int64(i))
		row["short_description"] = fmt.Sprintf("Security investigation %d / scene %d", i, seed)
		row["state"] = states[i-1]
		row["sys_updated_on"] = fmt.Sprintf("2026-10-%02d 08:00:00", 15+i)
		row["assignment_group"] = "00000000000000000000000000000011"
		row["assigned_to"] = "00000000000000000000000000000012"
		s.records[table][row["sys_id"]] = row
	}
}
func (s *server) record(table string, n int64) map[string]string {
	prefix := map[string]string{"incident": "INC", "change_request": "CHG", "problem": "PRB"}[table]
	row := map[string]string{"sys_id": fmt.Sprintf("%032x", n), "number": fmt.Sprintf("%s%07d", prefix, n), "sys_class_name": table, "short_description": "", "description": "", "state": map[string]string{"incident": "1", "change_request": "-5", "problem": "101"}[table], "impact": "2", "urgency": "2", "priority": "3", "sys_created_on": "2026-10-15 08:00:00", "sys_updated_on": "2026-10-15 08:00:00", "sys_mod_count": "0"}
	for _, key := range []string{"assignment_group", "assigned_to", "caller_id", "requested_by", "opened_by", "category", "cmdb_ci", "correlation_id", "close_code", "close_notes", "resolution_code", "resolved_at", "comments", "work_notes"} {
		row[key] = ""
	}
	return row
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.servePage(w, r) {
		return
	}
	if !(protocol.Auth{Style: "basic", Credential: s.credential, Username: "demo"}).Authorized(r) {
		fail(w, 401, "Authentication required")
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/now/v1/table/"), "/")
	if !strings.HasPrefix(r.URL.Path, "/api/now/v1/table/") || len(parts) > 2 {
		fail(w, 404, "Unknown resource")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if parts[0] == "sys_journal_field" && len(parts) == 1 {
		s.journal(w, r)
		return
	}
	table := parts[0]
	if (table == "sys_user" || table == "sys_user_group") && len(parts) == 1 {
		s.references(w, r, table)
		return
	}
	if _, ok := s.records[table]; !ok {
		fail(w, 404, "Unknown table")
		return
	}
	if r.URL.Query().Get("sysparm_display_value") != "false" || r.URL.Query().Get("sysparm_exclude_reference_link") != "true" {
		fail(w, 400, "Raw reference values required")
		return
	}
	if len(parts) == 1 {
		s.collection(w, r, table)
		return
	}
	if !sysID.MatchString(parts[1]) {
		fail(w, 400, "Invalid sys_id")
		return
	}
	row, ok := s.records[table][parts[1]]
	if !ok {
		fail(w, 404, "Record not found")
		return
	}
	switch r.Method {
	case http.MethodGet:
		respond(w, 200, row)
	case http.MethodPatch:
		s.patch(w, r, table, row)
	default:
		fail(w, 405, "Method not allowed")
	}
}

var sysID = regexp.MustCompile(`^[0-9a-f]{32}$`)
var updateQuery = regexp.MustCompile(`^(?:sys_updated_on(>=|<=|>|<|=)(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})\^)?ORDERBYsys_updated_on\^ORDERBYsys_id$`)

func (s *server) collection(w http.ResponseWriter, r *http.Request, table string) {
	switch r.Method {
	case http.MethodGet:
		s.list(w, r, table)
	case http.MethodPost:
		s.create(w, r, table)
	default:
		fail(w, 405, "Method not allowed")
	}
}
func (s *server) list(w http.ResponseWriter, r *http.Request, table string) {
	m := updateQuery.FindStringSubmatch(r.URL.Query().Get("sysparm_query"))
	offset, err1 := strconv.Atoi(r.URL.Query().Get("sysparm_offset"))
	limit, err2 := strconv.Atoi(r.URL.Query().Get("sysparm_limit"))
	if m == nil || err1 != nil || err2 != nil || offset < 0 || limit < 1 || limit > 1000 {
		fail(w, 400, "Invalid query or pagination")
		return
	}
	rows := []map[string]string{}
	for _, row := range s.records[table] {
		if matchesTime(row["sys_updated_on"], m[1], m[2]) {
			rows = append(rows, row)
		}
	}
	slices.SortFunc(rows, func(a, b map[string]string) int {
		if c := strings.Compare(a["sys_updated_on"], b["sys_updated_on"]); c != 0 {
			return c
		}
		return strings.Compare(a["sys_id"], b["sys_id"])
	})
	start := min(offset, len(rows))
	end := min(start+limit, len(rows))
	respond(w, 200, rows[start:end])
}
func matchesTime(value, op, bound string) bool {
	switch op {
	case ">=":
		return value >= bound
	case ">":
		return value > bound
	case "<=":
		return value <= bound
	case "<":
		return value < bound
	case "=":
		return value == bound
	default:
		return true
	}
}
func readBody(w http.ResponseWriter, r *http.Request) (map[string]string, bool) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		fail(w, 400, "JSON required")
		return nil, false
	}
	body := map[string]string{}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	if d.Decode(&body) != nil || body == nil {
		fail(w, 400, "Invalid JSON object")
		return nil, false
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		fail(w, 400, "Trailing JSON")
		return nil, false
	}
	return body, true
}

var fields = map[string]bool{"short_description": true, "description": true, "impact": true, "urgency": true, "assignment_group": true, "assigned_to": true, "caller_id": true, "requested_by": true, "opened_by": true, "category": true, "cmdb_ci": true, "correlation_id": true, "work_notes": true, "comments": true, "state": true, "close_code": true, "close_notes": true, "resolution_code": true}

func validFields(body map[string]string) bool {
	for k, v := range body {
		if !fields[k] {
			return false
		}
		if slices.Contains([]string{"assignment_group", "assigned_to", "caller_id", "requested_by", "opened_by", "cmdb_ci"}, k) && v != "" && !sysID.MatchString(v) {
			return false
		}
		if (k == "impact" || k == "urgency") && !slices.Contains([]string{"1", "2", "3"}, v) {
			return false
		}
	}
	return true
}
func (s *server) create(w http.ResponseWriter, r *http.Request, table string) {
	body, ok := readBody(w, r)
	if !ok {
		return
	}
	if !inputReferences(r, body) || !validFields(body) || strings.TrimSpace(body["short_description"]) == "" || strings.TrimSpace(body["description"]) == "" || body["impact"] == "" || body["urgency"] == "" {
		fail(w, 400, "Required ticket fields are missing or invalid")
		return
	}
	if _, ok := body["state"]; ok {
		fail(w, 400, "New tickets use the initial workflow state")
		return
	}
	s.next++
	row := s.record(table, s.next)
	maps.Copy(row, body)
	s.update(row, body)
	s.records[table][row["sys_id"]] = row
	respond(w, 201, row)
}
func (s *server) patch(w http.ResponseWriter, r *http.Request, table string, row map[string]string) {
	body, ok := readBody(w, r)
	if !ok {
		return
	}
	if !inputReferences(r, body) || !validFields(body) || len(body) == 0 {
		fail(w, 400, "Invalid ticket fields")
		return
	}
	if r.URL.Query().Get("sysparm_input_display_value") == "true" {
		displayChoices(table, body)
	}
	candidate := maps.Clone(row)
	maps.Copy(candidate, body)
	if !validTransition(table, row, candidate) {
		fail(w, 409, "Workflow transition or required resolution fields rejected")
		return
	}
	maps.Copy(row, body)
	s.update(row, body)
	respond(w, 200, row)
}
func displayChoices(table string, body map[string]string) {
	if body["state"] == "Canceled" {
		body["state"] = map[string]string{"incident": "8", "change_request": "4"}[table]
	}
	if table == "problem" && body["state"] == "Closed" {
		body["state"] = "107"
	}
	if body["resolution_code"] == "Canceled" {
		body["resolution_code"] = "canceled"
	}
}
func validTransition(table string, before, after map[string]string) bool {
	if before["state"] == after["state"] {
		return true
	}
	switch table {
	case "incident":
		return incidentTransition(before, after)
	case "change_request":
		return changeTransition(before, after)
	case "problem":
		return problemTransition(before, after)
	}
	return false
}
func incidentTransition(before, after map[string]string) bool {
	if before["state"] == "7" || before["state"] == "8" {
		return false
	}
	switch after["state"] {
	case "6":
		return after["close_code"] != "" && strings.TrimSpace(after["close_notes"]) != ""
	case "7":
		return before["state"] == "6" && after["close_code"] != "" && after["close_notes"] != ""
	case "8":
		return after["work_notes"] != ""
	default:
		return false
	}
}
func changeTransition(before, after map[string]string) bool {
	if after["state"] == "4" {
		return slices.Contains([]string{"-5", "-4", "-3", "-2", "-1"}, before["state"]) && after["work_notes"] != ""
	}
	return before["state"] == "0" && after["state"] == "3" && after["close_code"] == "successful" && after["close_notes"] != ""
}
func problemTransition(before, after map[string]string) bool {
	if before["state"] == "101" && after["state"] == "102" {
		return after["assigned_to"] != ""
	}
	if after["state"] != "107" {
		return false
	}
	if after["resolution_code"] == "canceled" {
		return slices.Contains([]string{"102", "103"}, before["state"]) && after["work_notes"] != ""
	}
	return before["state"] == "106"
}
func (s *server) update(row, body map[string]string) {
	impact, _ := strconv.Atoi(row["impact"])
	urgency, _ := strconv.Atoi(row["urgency"])
	row["priority"] = strconv.Itoa(impact + urgency - 1)
	count, _ := strconv.Atoi(row["sys_mod_count"])
	row["sys_mod_count"] = strconv.Itoa(count + 1)
	row["sys_updated_on"] = time.Date(2026, 10, 19, 0, 0, count, 0, time.UTC).Format("2006-01-02 15:04:05")
	if row["sys_class_name"] == "incident" && row["state"] == "6" {
		row["resolved_at"] = row["sys_updated_on"]
	}
	for _, key := range []string{"comments", "work_notes"} {
		if body[key] != "" {
			s.appendJournal(row, key, body[key])
		}
	}
}
func (s *server) appendJournal(row map[string]string, key, value string) {
	s.next++
	s.journals = append(s.journals, map[string]string{"sys_id": fmt.Sprintf("%032x", s.next), "name": row["sys_class_name"], "element_id": row["sys_id"], "element": key, "value": value, "sys_created_on": row["sys_updated_on"]})
	row[key] = value
}

var journalQuery = regexp.MustCompile(`^element_id=([0-9a-f]{32})\^element=(comments|work_notes)\^ORDERBYDESCsys_created_on\^ORDERBYDESCsys_id$`)

func (s *server) journal(w http.ResponseWriter, r *http.Request) {
	m := journalQuery.FindStringSubmatch(r.URL.Query().Get("sysparm_query"))
	if r.Method != http.MethodGet {
		fail(w, 405, "Journal mutation not allowed")
		return
	}
	if m == nil || r.URL.Query().Get("sysparm_limit") != "1" {
		fail(w, 400, "Invalid journal query")
		return
	}
	rows := []map[string]string{}
	for i := len(s.journals) - 1; i >= 0; i-- {
		row := s.journals[i]
		if row["element_id"] == m[1] && row["element"] == m[2] {
			rows = append(rows, row)
			break
		}
	}
	respond(w, 200, rows)
}
func respond(w http.ResponseWriter, status int, result any) {
	writeJSON(w, status, map[string]any{"result": result})
}
func fail(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"message": message, "detail": ""}, "status": "failure"})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// Synthetic directory entries model exact, unique display-name resolution.
var referenceNames = map[string]map[string]string{
	"sys_user_group": {"Example Operations": "00000000000000000000000000000011", "Synthetic Operations": "00000000000000000000000000000014"},
	"sys_user":       {"Example Analyst": "00000000000000000000000000000012", "Synthetic Owner": "00000000000000000000000000000015"},
}

func (s *server) references(w http.ResponseWriter, r *http.Request, table string) {
	q := r.URL.Query()
	if r.Method != http.MethodGet || q.Get("name") == "" || q.Get("sysparm_limit") != "2" || q.Get("sysparm_fields") != "sys_id,name" || q.Get("sysparm_display_value") != "false" || q.Get("sysparm_exclude_reference_link") != "true" {
		fail(w, 400, "Exact reference lookup required")
		return
	}
	id, ok := referenceNames[table][q.Get("name")]
	if !ok {
		fail(w, 404, "Reference not found")
		return
	}
	respond(w, 200, []map[string]string{{"sys_id": id, "name": q.Get("name")}})
}

func inputReferences(r *http.Request, body map[string]string) bool {
	if r.URL.Query().Get("sysparm_input_display_value") != "true" {
		return true
	}
	for field, table := range map[string]string{"assignment_group": "sys_user_group", "assigned_to": "sys_user", "caller_id": "sys_user", "requested_by": "sys_user", "opened_by": "sys_user"} {
		name := body[field]
		if name == "" || sysID.MatchString(name) {
			continue
		}
		id, ok := referenceNames[table][name]
		if !ok {
			return false
		}
		body[field] = id
	}
	return true
}
