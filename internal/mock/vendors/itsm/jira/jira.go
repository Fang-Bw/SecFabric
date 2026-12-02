// Package jira implements independently authored Jira REST contract fixtures.
// It models core issues; Jira Service Management portal semantics are excluded.
package jira

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type server struct {
	mu             sync.Mutex
	cloud          bool
	credential     string
	issues         map[string]map[string]any
	comments       map[string]map[string]map[string]any
	next           int
	transitionBase int
}

func NewCloud(seed int64, credential string) http.Handler { return newServer(seed, credential, true) }
func NewDC(seed int64, credential string) http.Handler    { return newServer(seed, credential, false) }

func newServer(seed int64, credential string, cloud bool) *server {
	s := &server{cloud: cloud, credential: credential, issues: map[string]map[string]any{}, comments: map[string]map[string]map[string]any{}, next: 4, transitionBase: 100 + int(seed%100)*10}
	for i := 1; i <= 3; i++ {
		key := fmt.Sprintf("SF-%d", i)
		fields := map[string]any{"project": map[string]any{"key": "SF"}, "summary": fmt.Sprintf("Synthetic issue %d", i), "description": "Synthetic fixture", "issuetype": map[string]any{"name": "Task"}, "priority": map[string]any{"name": "Medium"}, "assignee": nil, "reporter": s.user("fake-requester"), "customfield_10001": "Blue team", "customfield_10002": "Security", "customfield_10003": "fake-alert"}
		if cloud {
			fields["description"] = document("Synthetic fixture")
		}
		s.issues[key] = s.issue(key, fields, fmt.Sprintf("2026-10-%02dT00:00:00.000+0000", i))
		s.comments[key] = map[string]map[string]any{}
	}
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.servePage(w, r) {
		return
	}
	if !s.authorized(r) {
		fail(w, 401, "Unauthorized")
		return
	}
	prefix := "/rest/api/2/"
	if s.cloud {
		prefix = "/rest/api/3/"
	}
	if !strings.HasPrefix(r.URL.Path, prefix) {
		fail(w, 404, "Unknown API version")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, prefix)
	if r.Method == http.MethodGet && path == "serverInfo" {
		write(w, 200, map[string]any{"version": "10.0.0", "deploymentType": map[bool]string{true: "Cloud", false: "Data Center"}[s.cloud]})
		return
	}
	if path == "search" || path == "search/jql" {
		s.search(w, r, path)
		return
	}
	if path == "issue" && r.Method == http.MethodPost {
		s.create(w, r)
		return
	}
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[0] != "issue" {
		fail(w, 404, "Unknown resource")
		return
	}
	issue, ok := s.issues[parts[1]]
	if !ok {
		fail(w, 404, "Issue not found")
		return
	}
	switch {
	case len(parts) == 2 && r.Method == http.MethodGet:
		write(w, 200, issue)
	case len(parts) == 2 && r.Method == http.MethodPut:
		s.update(w, r, issue)
	case len(parts) == 3 && parts[2] == "transitions":
		s.transition(w, r, issue)
	case len(parts) >= 3 && parts[2] == "comment":
		s.comment(w, r, parts)
	default:
		fail(w, 405, "Unsupported issue operation")
	}
}
func (s *server) authorized(r *http.Request) bool {
	if !s.cloud {
		return r.Header.Get("Authorization") == "Bearer "+s.credential
	}
	user, password, ok := r.BasicAuth()
	return ok && user == "fake-jira@example.invalid" && password == s.credential
}
func (s *server) user(id string) map[string]any {
	key := "name"
	if s.cloud {
		key = "accountId"
	}
	return map[string]any{key: id, "displayName": id}
}
func (s *server) issue(key string, fields map[string]any, at string) map[string]any {
	fields["created"] = at
	fields["updated"] = at
	fields["resolution"] = nil
	fields["resolutiondate"] = nil
	fields["status"] = status("Open")
	version := "2"
	if s.cloud {
		version = "3"
	}
	return map[string]any{"id": strings.TrimPrefix(key, "SF-"), "key": key, "self": "https://jira.example.invalid/rest/api/" + version + "/issue/" + strings.TrimPrefix(key, "SF-"), "fields": fields}
}
func status(name string) map[string]any {
	category := "new"
	if name == "Resolved" || name == "Closed" || name == "Canceled" {
		category = "done"
	}
	return map[string]any{"name": name, "statusCategory": map[string]any{"key": category}}
}
func (s *server) create(w http.ResponseWriter, r *http.Request) {
	body, ok := decode(w, r)
	if !ok {
		return
	}
	fields, ok := body["fields"].(map[string]any)
	if !ok || nested(fields, "project", "key") != "SF" || nested(fields, "issuetype", "name") == "" || text(fields, "summary") == "" || !s.validText(fields["description"]) || !s.validFields(fields) {
		fail(w, 400, "Required issue fields are invalid")
		return
	}
	key := fmt.Sprintf("SF-%d", s.next)
	s.next++
	if _, ok := fields["assignee"]; !ok {
		fields["assignee"] = nil
	}
	if _, ok := fields["reporter"]; !ok {
		fields["reporter"] = s.user("fake-requester")
	}
	s.issues[key] = s.issue(key, fields, time.Now().UTC().Format("2006-01-02T15:04:05.000-0700"))
	s.comments[key] = map[string]map[string]any{}
	write(w, 201, map[string]any{"id": strings.TrimPrefix(key, "SF-"), "key": key})
}
func (s *server) validFields(fields map[string]any) bool {
	for k, v := range fields {
		if !s.validField(k, v) {
			return false
		}
	}
	return true
}

func (s *server) validField(key string, value any) bool {
	object, _ := value.(map[string]any)
	switch key {
	case "project", "issuetype", "summary", "description":
		return true
	case "priority":
		name := text(object, "name")
		return name == "Highest" || name == "High" || name == "Medium" || name == "Low" || name == "Urgent" || name == "Normal"
	case "assignee", "reporter":
		uid := "name"
		if s.cloud {
			uid = "accountId"
		}
		return value == nil || text(object, uid) != ""
	case "customfield_10001", "customfield_10002", "customfield_10003":
		_, ok := value.(string)
		return value == nil || ok
	default:
		return false
	}
}
func (s *server) update(w http.ResponseWriter, r *http.Request, issue map[string]any) {
	body, ok := decode(w, r)
	if !ok {
		return
	}
	fields, ok := body["fields"].(map[string]any)
	if !ok || len(fields) == 0 || !s.validFields(fields) {
		fail(w, 400, "Invalid editable fields")
		return
	}
	current := issue["fields"].(map[string]any)
	for k, v := range fields {
		current[k] = v
	}
	touch(current)
	w.WriteHeader(204)
}

type transition struct{ id, name, target string }

func (s *server) transitions(issue map[string]any) []transition {
	current := nested(issue["fields"].(map[string]any), "status", "name")
	all := []transition{{strconv.Itoa(s.transitionBase + 1), "Resolve Issue", "Resolved"}, {strconv.Itoa(s.transitionBase + 2), "Close Issue", "Closed"}, {strconv.Itoa(s.transitionBase + 3), "Cancel Issue", "Canceled"}, {strconv.Itoa(s.transitionBase + 4), "Reopen Issue", "Open"}}
	switch current {
	case "Open":
		return []transition{all[0], all[2]}
	case "Resolved":
		return []transition{all[1], all[2], all[3]}
	case "Closed", "Canceled":
		return []transition{all[3]}
	}
	return nil
}
func (s *server) transition(w http.ResponseWriter, r *http.Request, issue map[string]any) {
	available := s.transitions(issue)
	if r.Method == http.MethodGet {
		rows := []any{}
		for _, t := range available {
			rows = append(rows, map[string]any{"id": t.id, "name": t.name, "to": status(t.target)})
		}
		write(w, 200, map[string]any{"transitions": rows})
		return
	}
	if r.Method != http.MethodPost {
		fail(w, 405, "Unsupported transition method")
		return
	}
	body, ok := decode(w, r)
	if !ok {
		return
	}
	id := nested(body, "transition", "id")
	for _, t := range available {
		if t.id == id {
			s.applyTransition(w, body, issue, t)
			return
		}
	}
	fail(w, 400, "Transition is unavailable in the current state")
}
func (s *server) applyTransition(w http.ResponseWriter, body, issue map[string]any, t transition) {
	fields := issue["fields"].(map[string]any)
	comment, hasComment := s.transitionComment(body)
	if t.target == "Resolved" {
		updates, _ := body["fields"].(map[string]any)
		if nested(updates, "resolution", "name") == "" {
			fail(w, 400, "Resolution is required")
			return
		}
		if !hasComment {
			fail(w, 400, "Resolution comment is required")
			return
		}
		fields["resolution"] = updates["resolution"]
		fields["resolutiondate"] = time.Now().UTC().Format("2006-01-02T15:04:05.000-0700")
	}
	if t.target == "Closed" && fields["resolution"] == nil {
		fail(w, 400, "Issue must be resolved before close")
		return
	}
	if t.target == "Open" {
		fields["resolution"] = nil
		fields["resolutiondate"] = nil
	}
	if hasComment {
		s.addComment(text(issue, "key"), comment)
	}
	fields["status"] = status(t.target)
	touch(fields)
	w.WriteHeader(204)
}
func (s *server) transitionComment(body map[string]any) (map[string]any, bool) {
	update, _ := body["update"].(map[string]any)
	comments, _ := update["comment"].([]any)
	if len(comments) != 1 {
		return nil, false
	}
	entry, _ := comments[0].(map[string]any)
	add, _ := entry["add"].(map[string]any)
	return add, s.validText(add["body"])
}
func (s *server) comment(w http.ResponseWriter, r *http.Request, parts []string) {
	comments := s.comments[parts[1]]
	if len(parts) == 4 && r.Method == http.MethodGet {
		row, ok := comments[parts[3]]
		if !ok {
			fail(w, 404, "Comment not found")
			return
		}
		write(w, 200, row)
		return
	}
	if len(parts) != 3 || r.Method != http.MethodPost {
		fail(w, 405, "Unsupported comment method")
		return
	}
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if !s.validText(body["body"]) {
		fail(w, 400, "Comment text format is invalid")
		return
	}
	if v, ok := body["visibility"]; ok {
		scope, ok := v.(map[string]any)
		if !ok || text(scope, "type") != "role" || text(scope, "value") != "Administrators" {
			fail(w, 400, "Invalid visibility role")
			return
		}
	}
	s.addComment(parts[1], body)
	write(w, 201, body)
}

func (s *server) addComment(key string, body map[string]any) {
	comments := s.comments[key]
	id := strconv.Itoa(len(comments) + 1)
	body["id"] = id
	body["created"] = time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
	touch(s.issues[key]["fields"].(map[string]any))
	comments[id] = body
}
func (s *server) validText(v any) bool {
	if !s.cloud {
		str, ok := v.(string)
		return ok && strings.TrimSpace(str) != ""
	}
	doc, ok := v.(map[string]any)
	if !ok || text(doc, "type") != "doc" || doc["version"] != float64(1) {
		return false
	}
	paragraphs, ok := doc["content"].([]any)
	if !ok || len(paragraphs) == 0 {
		return false
	}
	nonempty := false
	for _, p := range paragraphs {
		valid, hasText := validParagraph(p)
		if !valid {
			return false
		}
		nonempty = nonempty || hasText
	}
	return nonempty
}

func validParagraph(value any) (bool, bool) {
	paragraph, ok := value.(map[string]any)
	if !ok || text(paragraph, "type") != "paragraph" {
		return false, false
	}
	content, ok := paragraph["content"].([]any)
	if !ok {
		return false, false
	}
	for _, n := range content {
		node, ok := n.(map[string]any)
		if !ok || text(node, "type") != "text" || text(node, "text") == "" {
			return false, false
		}
	}
	return true, len(content) > 0
}
func document(text string) map[string]any {
	return map[string]any{"type": "doc", "version": 1, "content": []any{map[string]any{"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": text}}}}}
}

var queryPattern = regexp.MustCompile(`^project = SF(?: AND updated >= "([0-9-]+ [0-9:]+)")?(?: AND updated < "([0-9-]+ [0-9:]+)")? ORDER BY updated ASC, key ASC$`)

func (s *server) search(w http.ResponseWriter, r *http.Request, path string) {
	if r.Method != http.MethodGet || (s.cloud && path != "search/jql") || (!s.cloud && path != "search") {
		fail(w, 404, "Unsupported search API")
		return
	}
	q := r.URL.Query()
	matches := queryPattern.FindStringSubmatch(q.Get("jql"))
	if matches == nil {
		fail(w, 400, "A bounded nonempty project JQL is required")
		return
	}
	limit, err := strconv.Atoi(q.Get("maxResults"))
	if err != nil || limit < 1 || limit > 100 {
		fail(w, 400, "Invalid page size")
		return
	}
	start := 0
	if s.cloud && q.Get("nextPageToken") != "" {
		token := q.Get("nextPageToken")
		if !strings.HasPrefix(token, "page:") {
			fail(w, 400, "Invalid page token")
			return
		}
		start, err = strconv.Atoi(strings.TrimPrefix(token, "page:"))
	}
	if !s.cloud {
		start, err = strconv.Atoi(q.Get("startAt"))
	}
	if err != nil || start < 0 {
		fail(w, 400, "Invalid page offset")
		return
	}
	rows := s.filtered(matches[1], matches[2])
	if start > len(rows) {
		fail(w, 400, "Page out of range")
		return
	}
	end := min(start+limit, len(rows))
	result := map[string]any{"issues": rows[start:end]}
	if s.cloud {
		result["isLast"] = end == len(rows)
		if end < len(rows) {
			result["nextPageToken"] = fmt.Sprintf("page:%d", end)
		}
	} else {
		result["total"] = len(rows)
		result["startAt"] = start
		result["maxResults"] = limit
	}
	write(w, 200, result)
}
func (s *server) filtered(from, to string) []any {
	keys := []string{}
	for key, issue := range s.issues {
		at := text(issue["fields"].(map[string]any), "updated")
		minute := strings.Replace(at[:16], "T", " ", 1)
		if (from == "" || minute >= from) && (to == "" || minute < to) {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		a := text(s.issues[keys[i]]["fields"].(map[string]any), "updated")
		b := text(s.issues[keys[j]]["fields"].(map[string]any), "updated")
		if a == b {
			return keys[i] < keys[j]
		}
		return a < b
	})
	rows := []any{}
	for _, key := range keys {
		rows = append(rows, s.issues[key])
	}
	return rows
}
func touch(fields map[string]any) {
	fields["updated"] = time.Now().UTC().Format("2006-01-02T15:04:05.000-0700")
}
func text(m map[string]any, k string) string { v, _ := m[k].(string); return v }
func nested(m map[string]any, k, field string) string {
	v, _ := m[k].(map[string]any)
	return text(v, field)
}
func decode(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	var body map[string]any
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil || body == nil {
		fail(w, 400, "Invalid JSON body")
		return nil, false
	}
	return body, true
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, message string) {
	write(w, status, map[string]any{"errorMessages": []string{message}, "errors": map[string]string{}})
}
