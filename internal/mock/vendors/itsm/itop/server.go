// Package itop provides an independently authored iTop ITSM REST/JSON 1.3 simulator.
package itop

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

const outputFields = "ref,title,status,priority,impact,urgency,org_id,caller_id,team_id,agent_id,service_id,servicesubcategory_id,start_date,last_update,resolution_date,public_log,private_log"

var numericID = regexp.MustCompile(`^[1-9][0-9]*$`)
var singleOQL = regexp.MustCompile(`^SELECT (UserRequest|Incident) WHERE org_id = ([1-9][0-9]*) AND id = ([1-9][0-9]*)$`)
var listOQL = regexp.MustCompile(`^SELECT (UserRequest|Incident) WHERE org_id = ([1-9][0-9]*)$`)

type request struct {
	Operation string         `json:"operation"`
	Class     string         `json:"class"`
	Key       any            `json:"key"`
	Output    string         `json:"output_fields"`
	Fields    map[string]any `json:"fields"`
	Stimulus  string         `json:"stimulus"`
	Comment   string         `json:"comment"`
}
type server struct {
	mu         sync.Mutex
	credential string
	next       int
	tickets    map[string]map[string]any
}

// New returns fresh state, never a proxy to a running iTop installation.
func New(_ int64, credential string) http.Handler {
	s := &server{credential: credential, next: 3, tickets: map[string]map[string]any{}}
	for _, class := range []string{"UserRequest", "Incident"} {
		for i := 1; i <= 2; i++ {
			id := strconv.Itoa(i)
			r := ticket(class, id)
			s.tickets[class+"::"+id] = r
		}
	}
	return s
}
func ticket(class, id string) map[string]any {
	prefix := "R-"
	if class == "Incident" {
		prefix = "I-"
	}
	return map[string]any{"ref": fmt.Sprintf("%s%06s", prefix, id), "title": "Synthetic ticket " + id, "status": "assigned", "priority": "2", "impact": "2", "urgency": "2", "org_id": "1", "caller_id": "1", "team_id": "10", "agent_id": "20", "service_id": "1", "servicesubcategory_id": "0", "start_date": "2026-10-19 00:00:00", "last_update": "2026-10-19 01:00:00", "resolution_date": "", "public_log": map[string]any{"entries": []any{}}, "private_log": map[string]any{"entries": []any{}}}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method != http.MethodPost || r.URL.Path != "/webservices/rest.php" {
		http.NotFound(w, r)
		return
	}
	if len(r.URL.Query()) != 1 || r.URL.Query().Get("version") != "1.3" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") || r.ParseForm() != nil {
		bad(w, "invalid REST 1.3 form")
		return
	}
	if !s.authorized(r) {
		http.Error(w, "authentication required", 401)
		return
	}
	var q request
	decoder := json.NewDecoder(strings.NewReader(r.PostForm.Get("json_data")))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&q) != nil || decoder.Decode(new(any)) != io.EOF || (q.Class != "UserRequest" && q.Class != "Incident") || q.Output != outputFields {
		bad(w, "invalid request fields")
		return
	}
	if q.Operation == "core/get" {
		s.get(w, q)
		return
	}
	if q.Comment == "" || q.Fields == nil {
		bad(w, "mutation requires fields and comment")
		return
	}
	if q.Operation == "core/create" {
		s.create(w, q)
		return
	}
	id, ok := singleKey(q)
	if !ok {
		bad(w, "single numeric key required")
		return
	}
	row, ok := s.tickets[q.Class+"::"+id]
	if !ok || !organizationMatches(q, row) {
		reply(w, q.Class, "", nil)
		return
	}
	switch q.Operation {
	case "core/update":
		if !update(row, q.Fields) {
			bad(w, "unsupported fields or state")
			return
		}
	case "core/apply_stimulus":
		if !stimulate(row, q) {
			bad(w, "illegal stimulus or missing required fields")
			return
		}
	default:
		bad(w, "unsupported operation")
		return
	}
	row["last_update"] = "2026-10-19 02:00:00"
	reply(w, q.Class, id, row)
}
func (s *server) authorized(r *http.Request) bool {
	if token := r.Header.Get("Auth-Token"); token != "" {
		return token == s.credential && len(r.PostForm) == 1
	}
	return len(r.PostForm) == 3 && r.PostForm.Get("auth_user") == "demo" && r.PostForm.Get("auth_pwd") == s.credential
}
func (s *server) get(w http.ResponseWriter, q request) {
	if len(q.Fields) > 0 || q.Comment != "" || q.Stimulus != "" {
		bad(w, "read must not mutate")
		return
	}
	key, ok := q.Key.(string)
	if !ok {
		bad(w, "key required")
		return
	}
	if id, ok := singleKey(q); ok {
		row := s.tickets[q.Class+"::"+id]
		if row != nil && !organizationMatches(q, row) {
			row = nil
		}
		reply(w, q.Class, id, row)
		return
	}
	match := listOQL.FindStringSubmatch(key)
	if match == nil || match[1] != q.Class {
		bad(w, "organization-scoped OQL required")
		return
	}
	objects := map[string]any{}
	for k, row := range s.tickets {
		if strings.HasPrefix(k, q.Class+"::") && row["org_id"] == match[2] {
			id := strings.TrimPrefix(k, q.Class+"::")
			objects[k] = object(q.Class, id, row)
		}
	}
	write(w, map[string]any{"code": 0, "objects": objects})
}
func (s *server) create(w http.ResponseWriter, q request) {
	if q.Key != nil || q.Stimulus != "" || !only(q.Fields, "title", "description", "org_id", "caller_id", "service_id", "impact", "urgency") {
		bad(w, "invalid create fields")
		return
	}
	for _, key := range []string{"title", "description", "org_id", "caller_id", "service_id", "impact", "urgency"} {
		if text(q.Fields[key]) == "" {
			bad(w, "missing create field")
			return
		}
	}
	for _, key := range []string{"org_id", "caller_id", "service_id"} {
		if !numericID.MatchString(text(q.Fields[key])) {
			bad(w, "invalid foreign key")
			return
		}
	}
	if !validPriority(q.Fields) {
		bad(w, "invalid impact or urgency")
		return
	}
	id := strconv.Itoa(s.next)
	s.next++
	row := ticket(q.Class, id)
	for k, v := range q.Fields {
		row[k] = v
	}
	row["status"] = "new"
	row["team_id"] = "0"
	row["agent_id"] = "0"
	row["priority"] = computePriority(row)
	s.tickets[q.Class+"::"+id] = row
	reply(w, q.Class, id, row)
}
func update(row, fields map[string]any) bool {
	if len(fields) == 0 || !only(fields, "impact", "urgency", "team_id", "agent_id", "public_log", "private_log") {
		return false
	}
	for _, key := range []string{"public_log", "private_log"} {
		if v, ok := fields[key]; ok {
			return len(fields) == 1 && appendLog(row, key, v)
		}
	}
	if row["status"] != "new" && row["status"] != "assigned" {
		return false
	}
	prospective := map[string]any{}
	for k, v := range row {
		prospective[k] = v
	}
	for k, v := range fields {
		prospective[k] = v
	}
	if !validPriority(prospective) {
		return false
	}
	if row["status"] == "assigned" && (!numericID.MatchString(text(prospective["team_id"])) || !numericID.MatchString(text(prospective["agent_id"]))) {
		return false
	}
	if row["status"] == "new" && (text(prospective["team_id"]) != "0" || text(prospective["agent_id"]) != "0") {
		return false
	}
	for k, v := range fields {
		row[k] = v
	}
	row["priority"] = computePriority(row)
	return true
}
func appendLog(row map[string]any, key string, value any) bool {
	log, ok := value.(map[string]any)
	if !ok || len(log) != 1 {
		return false
	}
	item, ok := log["add_item"].(map[string]any)
	if !ok || len(item) != 2 || text(item["message"]) == "" || item["format"] != "text" {
		return false
	}
	before := row[key].(map[string]any)["entries"].([]any)
	entries := append(append([]any{}, before...), map[string]any{"message": item["message"], "format": "text", "user_login": "demo", "date": "2026-10-19 02:00:00"})
	row[key] = map[string]any{"entries": entries}
	return true
}
func stimulate(row map[string]any, q request) bool {
	switch q.Stimulus {
	case "ev_assign":
		if row["status"] != "new" || len(q.Fields) != 2 || !numericID.MatchString(text(q.Fields["team_id"])) || !numericID.MatchString(text(q.Fields["agent_id"])) {
			return false
		}
		row["team_id"] = q.Fields["team_id"]
		row["agent_id"] = q.Fields["agent_id"]
		row["status"] = "assigned"
	case "ev_resolve":
		if row["status"] != "assigned" || len(q.Fields) != 3 || text(q.Fields["solution"]) == "" || q.Fields["resolution_code"] != "assistance" || !numericID.MatchString(text(q.Fields["service_id"])) {
			return false
		}
		row["solution"] = q.Fields["solution"]
		row["resolution_code"] = q.Fields["resolution_code"]
		row["service_id"] = q.Fields["service_id"]
		row["status"] = "resolved"
		row["resolution_date"] = "2026-10-19 02:00:00"
	case "ev_close":
		if row["status"] != "resolved" || len(q.Fields) != 0 {
			return false
		}
		row["status"] = "closed"
	default:
		return false
	}
	return true
}
func validPriority(row map[string]any) bool {
	return strings.Contains("123", text(row["impact"])) && len(text(row["impact"])) == 1 && strings.Contains("1234", text(row["urgency"])) && len(text(row["urgency"])) == 1
}
func computePriority(row map[string]any) string {
	impact, _ := strconv.Atoi(text(row["impact"]))
	urgency, _ := strconv.Atoi(text(row["urgency"]))
	// Values reproduce the documented 4-by-3 matrix, expressed independently.
	if urgency == 4 {
		return "4"
	}
	value := impact + urgency - 2
	if value < 1 {
		value = 1
	}
	if value > 3 {
		value = 3
	}
	return strconv.Itoa(value)
}
func only(fields map[string]any, allowed ...string) bool {
	for k := range fields {
		if !contains(allowed, k) {
			return false
		}
	}
	return true
}
func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
func text(value any) string { v, _ := value.(string); return v }
func object(class, id string, row map[string]any) any {
	fields := map[string]any{}
	for _, k := range strings.Split(outputFields, ",") {
		fields[k] = row[k]
	}
	return map[string]any{"code": 0, "class": class, "key": id, "fields": fields}
}
func reply(w http.ResponseWriter, class, id string, row map[string]any) {
	objects := map[string]any{}
	if row != nil {
		objects[class+"::"+id] = object(class, id, row)
	}
	write(w, map[string]any{"code": 0, "objects": objects})
}
func write(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
func bad(w http.ResponseWriter, message string) { http.Error(w, message, http.StatusBadRequest) }

func singleKey(q request) (string, bool) {
	key, ok := q.Key.(string)
	if !ok {
		return "", false
	}
	if numericID.MatchString(key) {
		return key, true
	}
	match := singleOQL.FindStringSubmatch(key)
	if match == nil || match[1] != q.Class {
		return "", false
	}
	return match[3], true
}
func organizationMatches(q request, row map[string]any) bool {
	key, _ := q.Key.(string)
	match := singleOQL.FindStringSubmatch(key)
	return match == nil || row["org_id"] == match[2]
}
