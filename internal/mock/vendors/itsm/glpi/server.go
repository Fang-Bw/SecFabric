// Package glpi is an independently authored GLPI 11 high-level API fixture.
// It stores synthetic tickets in memory and never contacts a GLPI instance.
package glpi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type server struct {
	mu           sync.Mutex
	credential   string
	tokenIssued  bool
	tickets      map[string]map[string]any
	followups    map[string]map[string]map[string]any
	next         int
	nextTimeline int
}

// New creates a synthetic tenant. Its OAuth client is fake-glpi-client and its
// username is demo; both the password and client secret equal credential.
func New(_ int64, credential string) http.Handler {
	s := &server{credential: credential, tickets: map[string]map[string]any{}, followups: map[string]map[string]map[string]any{}, next: 4, nextTimeline: 1}
	for i := 1; i <= 3; i++ {
		id := strconv.Itoa(i)
		s.tickets[id] = ticket(i, fmt.Sprintf("Synthetic ticket %d", i), "Synthetic evidence", 3, fmt.Sprintf("2026-10-%02dT00:00:00Z", i))
		s.followups[id] = map[string]map[string]any{}
	}
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.servePage(w, r) {
		return
	}
	if r.URL.Path == "/api.php/token" {
		s.login(w, r)
		return
	}
	if !s.tokenIssued || r.Header.Get("Authorization") != "Bearer fake-glpi-access" {
		fail(w, 401, "Authentication required")
		return
	}
	if !scopeAllowed(r) {
		fail(w, 403, "Entity or profile not authorized")
		return
	}
	const base = "/api.php/v2/Assistance/Ticket"
	if r.URL.Path == base {
		s.collection(w, r)
		return
	}
	rest, ok := strings.CutPrefix(r.URL.Path, base+"/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	parts := strings.Split(rest, "/")
	item, ok := s.tickets[parts[0]]
	if !ok {
		fail(w, 404, "Ticket not found")
		return
	}
	if len(parts) > 1 {
		s.timeline(w, r, parts, item)
		return
	}
	switch r.Method {
	case http.MethodGet:
		write(w, 200, item)
	case http.MethodPatch:
		s.update(w, r, item)
	case http.MethodDelete:
		item["is_deleted"] = true
		w.WriteHeader(204)
	default:
		fail(w, 405, "Unsupported method")
	}
}

func scopeAllowed(r *http.Request) bool {
	entity, profile := r.Header.Get("GLPI-Entity"), r.Header.Get("GLPI-Profile")
	return (entity == "" || entity == "0") && (profile == "" || profile == "4")
}
func (s *server) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") || r.ParseForm() != nil || len(r.PostForm) != 6 {
		fail(w, 400, "Invalid OAuth password request")
		return
	}
	if r.PostForm.Get("grant_type") != "password" || r.PostForm.Get("scope") != "api" {
		fail(w, 400, "OAuth grant or scope not supported")
		return
	}
	if r.PostForm.Get("client_id") != "fake-glpi-client" || r.PostForm.Get("client_secret") != s.credential || r.PostForm.Get("username") != "demo" || r.PostForm.Get("password") != s.credential {
		fail(w, 401, "OAuth credentials rejected")
		return
	}
	s.tokenIssued = true
	write(w, 200, map[string]any{"token_type": "Bearer", "access_token": "fake-glpi-access", "expires_in": 3600})
}
func (s *server) collection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.list(w, r)
	case http.MethodPost:
		s.create(w, r)
	default:
		fail(w, 405, "Unsupported collection method")
	}
}
func ticket(id int, name, content string, priority int, at string) map[string]any {
	return map[string]any{"id": id, "name": name, "content": content, "type": 1, "status": map[string]any{"id": 1, "name": "New"}, "urgency": priority, "impact": priority, "priority": priority, "category": map[string]any{"id": 0, "name": ""}, "external_id": "", "date_creation": at, "date_mod": at, "date_solve": nil, "is_deleted": false}
}
func (s *server) create(w http.ResponseWriter, r *http.Request) {
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if !validFields(body) || text(body, "name") == "" || text(body, "content") == "" || (number(body["type"]) != 1 && number(body["type"]) != 2) || number(body["urgency"]) == 0 || number(body["impact"]) == 0 || number(body["priority"]) == 0 {
		fail(w, 400, "Required ticket fields are invalid")
		return
	}
	id := s.next
	s.next++
	item := ticket(id, text(body, "name"), text(body, "content"), number(body["priority"]), now())
	for k, v := range body {
		item[k] = v
	}
	key := strconv.Itoa(id)
	s.tickets[key] = item
	s.followups[key] = map[string]map[string]any{}
	link(w, id, "/api.php/v2/Assistance/Ticket/"+key)
}
func validFields(body map[string]any) bool {
	for k, v := range body {
		if !validField(k, v) {
			return false
		}
	}
	return true
}
func validField(key string, value any) bool {
	switch key {
	case "name", "content", "external_id":
		_, ok := value.(string)
		return ok
	case "type":
		return number(value) == 1 || number(value) == 2
	case "urgency", "impact", "priority":
		return number(value) >= 1 && number(value) <= 5
	case "category":
		m, ok := value.(map[string]any)
		return ok && len(m) == 1 && number(m["id"]) >= 0 && m["id"] != nil
	case "status":
		m, ok := value.(map[string]any)
		return ok && len(m) == 1 && number(m["id"]) >= 1 && number(m["id"]) <= 6
	default:
		return false
	}
}
func (s *server) update(w http.ResponseWriter, r *http.Request, item map[string]any) {
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if len(body) == 0 || !validFields(body) || item["is_deleted"] == true {
		fail(w, 400, "Invalid ticket update")
		return
	}
	if status, ok := body["status"].(map[string]any); ok && !transitionAllowed(item, number(status["id"])) {
		fail(w, 400, "Invalid status transition")
		return
	}
	for k, v := range body {
		item[k] = v
	}
	item["date_mod"] = now()
	write(w, 200, item)
}
func transitionAllowed(item map[string]any, next int) bool {
	current := number(item["status"].(map[string]any)["id"])
	if next == current {
		return true
	}
	if next == 6 {
		return current == 5
	}
	return current < 5 && next >= 1 && next <= 4
}
func (s *server) timeline(w http.ResponseWriter, r *http.Request, parts []string, item map[string]any) {
	if len(parts) < 3 || parts[1] != "Timeline" {
		fail(w, 404, "Unknown timeline resource")
		return
	}
	if parts[2] == "Followup" {
		s.followup(w, r, parts, item)
		return
	}
	if parts[2] != "Solution" || len(parts) != 3 || r.Method != "POST" {
		fail(w, 405, "Unsupported timeline method")
		return
	}
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if len(body) != 1 || text(body, "content") == "" || number(item["status"].(map[string]any)["id"]) == 6 || item["is_deleted"] == true {
		fail(w, 400, "Invalid solution or state")
		return
	}
	id := s.nextTimeline
	s.nextTimeline++
	item["status"] = map[string]any{"id": 5, "name": "Solved"}
	item["date_solve"] = now()
	item["date_mod"] = now()
	link(w, id, "/api.php/v2/Assistance/Ticket/"+parts[0]+"/Timeline/Solution/"+strconv.Itoa(id))
}
func (s *server) followup(w http.ResponseWriter, r *http.Request, parts []string, item map[string]any) {
	entries := s.followups[parts[0]]
	if r.Method == "GET" && len(parts) == 3 {
		keys := make([]string, 0, len(entries))
		for key := range entries {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		rows := []any{}
		for _, key := range keys {
			rows = append(rows, map[string]any{"type": "ITILFollowup", "item": entries[key]})
		}
		write(w, 200, rows)
		return
	}
	if r.Method == "GET" && len(parts) == 4 {
		v, ok := entries[parts[3]]
		if !ok {
			fail(w, 404, "Followup not found")
			return
		}
		write(w, 200, v)
		return
	}
	if r.Method != "POST" || len(parts) != 3 {
		fail(w, 405, "Unsupported followup method")
		return
	}
	body, ok := decode(w, r)
	if !ok {
		return
	}
	_, privateOK := body["is_private"].(bool)
	if len(body) != 2 || text(body, "content") == "" || !privateOK || item["is_deleted"] == true {
		fail(w, 400, "Followup content and privacy are required")
		return
	}
	id := s.nextTimeline
	s.nextTimeline++
	entries[strconv.Itoa(id)] = map[string]any{"id": id, "content": body["content"], "is_private": body["is_private"], "date_creation": now()}
	item["date_mod"] = now()
	link(w, id, "/api.php/v2/Assistance/Ticket/"+parts[0]+"/Timeline/Followup/"+strconv.Itoa(id))
}

var timeClause = regexp.MustCompile(`^date_mod=(ge|le)="([0-9T:.Z-]+)"$`)

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	for k := range q {
		if k != "start" && k != "limit" && k != "sort" && k != "filter" {
			fail(w, 400, "Unsupported query parameter")
			return
		}
	}
	start, limit := 0, 100
	var err error
	if q.Has("start") {
		start, err = strconv.Atoi(q.Get("start"))
		if err != nil || start < 0 {
			fail(w, 400, "Invalid start")
			return
		}
	}
	if q.Has("limit") {
		limit, err = strconv.Atoi(q.Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			fail(w, 400, "Invalid limit")
			return
		}
	}
	if q.Get("sort") != "date_mod,id" {
		fail(w, 400, "Stable sort required")
		return
	}
	bounds, ok := parseFilter(q.Get("filter"))
	if !ok {
		fail(w, 400, "Unsupported RSQL filter")
		return
	}
	rows := []map[string]any{}
	for _, item := range s.tickets {
		if selected(item, bounds) {
			rows = append(rows, item)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := text(rows[i], "date_mod"), text(rows[j], "date_mod")
		if a == b {
			return number(rows[i]["id"]) < number(rows[j]["id"])
		}
		return a < b
	})
	total := len(rows)
	if start > total {
		start = total
	}
	end := min(start+limit, total)
	w.Header().Set("Content-Range", fmt.Sprintf("%d-%d/%d", start, max(start, end-1), total))
	status := 200
	if end < total {
		status = 206
	}
	write(w, status, rows[start:end])
}
func parseFilter(filter string) (map[string]time.Time, bool) {
	clauses := strings.Split(filter, ";")
	if clauses[0] != "is_deleted==false" {
		return nil, false
	}
	bounds := map[string]time.Time{}
	for _, clause := range clauses[1:] {
		m := timeClause.FindStringSubmatch(clause)
		if m == nil {
			return nil, false
		}
		at, err := time.Parse(time.RFC3339Nano, m[2])
		if err != nil {
			return nil, false
		}
		bounds[m[1]] = at
	}
	return bounds, true
}
func selected(item map[string]any, bounds map[string]time.Time) bool {
	if item["is_deleted"] == true {
		return false
	}
	at, _ := time.Parse(time.RFC3339Nano, text(item, "date_mod"))
	if from, ok := bounds["ge"]; ok && at.Before(from) {
		return false
	}
	if to, ok := bounds["le"]; ok && at.After(to) {
		return false
	}
	return true
}
func decode(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		fail(w, 400, "JSON required")
		return nil, false
	}
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	d.UseNumber()
	var body map[string]any
	if d.Decode(&body) != nil || body == nil || d.Decode(new(any)) != io.EOF {
		fail(w, 400, "Invalid JSON object")
		return nil, false
	}
	return body, true
}
func number(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case json.Number:
		i, err := n.Int64()
		if err == nil {
			return int(i)
		}
	}
	return -1
}
func text(v map[string]any, k string) string { s, _ := v[k].(string); return s }
func now() string                            { return time.Now().UTC().Format(time.RFC3339) }
func link(w http.ResponseWriter, id int, path string) {
	w.Header().Set("Location", path)
	write(w, 201, map[string]any{"id": id, "href": path})
}
func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
func fail(w http.ResponseWriter, status int, message string) {
	write(w, status, map[string]any{"status": "ERROR_GENERIC", "title": message, "detail": nil})
}
