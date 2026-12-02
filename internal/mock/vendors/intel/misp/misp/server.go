package mockvendor

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

type server struct {
	mu         sync.Mutex
	credential string
	next       int64
	events     []map[string]any
}

// New includes a synthetic parent event; request-created attributes remain isolated.
func New(seed int64, credential string) http.Handler {
	return &server{credential: credential, next: 100 + (seed%1000+1000)%1000, events: []map[string]any{{
		"id": "7", "info": "Synthetic inventory", "date": "2026-10-07", "published": false,
		"Attribute": []map[string]any{
			{"id": "inventory-1", "uuid": "synthetic-inventory-1", "event_id": "7", "type": "domain", "value": "inventory-one.example", "comment": "Synthetic inventory"},
			{"id": "inventory-2", "uuid": "synthetic-inventory-2", "event_id": "7", "type": "domain", "value": "inventory-two.example", "comment": "Synthetic inventory"},
		},
	}}}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != s.credential {
		protocol.Error(w, 401, "invalid API key")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	body, status := s.route(w, r)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
func (s *server) route(w http.ResponseWriter, r *http.Request) (any, int) {
	path := r.URL.Path
	if r.Method == http.MethodGet && strings.HasPrefix(path, "/events/") {
		return s.event(strings.TrimPrefix(path, "/events/"))
	}
	if r.Method == http.MethodGet && strings.HasPrefix(path, "/tags/search/") {
		return s.tags(strings.TrimPrefix(path, "/tags/search/")), 200
	}
	if r.Method != http.MethodPost {
		return failure("unknown route"), 404
	}
	if path != "/events/add" && path != "/events/restSearch" && path != "/attributes/restSearch" && !strings.HasPrefix(path, "/attributes/add/") {
		return failure("unknown route"), 404
	}
	body, err := decode(w, r)
	if err != nil {
		return failure("invalid JSON object"), 400
	}
	switch path {
	case "/events/add":
		return s.create(body)
	case "/events/restSearch":
		return s.search(body, true)
	case "/attributes/restSearch":
		return s.search(body, false)
	default:
		return s.add(strings.TrimPrefix(path, "/attributes/add/"), body)
	}
}
func decode(w http.ResponseWriter, r *http.Request) (map[string]any, error) {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	var value map[string]any
	if err := d.Decode(&value); err != nil {
		return nil, err
	}
	if value == nil {
		return nil, fmt.Errorf("object required")
	}
	if d.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("extra JSON")
	}
	return value, nil
}
func failure(s string) map[string]any { return map[string]any{"errors": []string{s}} }
func (s *server) id() string          { s.next++; return strconv.FormatInt(s.next, 10) }
func (s *server) create(body map[string]any) (any, int) {
	event, ok := body["Event"].(map[string]any)
	if !ok || stringValue(event["info"]) == "" {
		return failure("event info required"), 400
	}
	inline, err := inlineAttributes(event["Attribute"])
	if err != nil {
		return failure("invalid inline attributes"), 400
	}
	event["id"] = s.id()
	if _, ok := event["date"]; !ok {
		event["date"] = "2026-10-07"
	}
	if _, ok := event["published"]; !ok {
		event["published"] = false
	}
	for _, attr := range inline {
		s.assignAttribute(attr, stringValue(event["id"]))
	}
	event["Attribute"] = inline
	s.events = append(s.events, event)
	return map[string]any{"Event": event}, 200
}
func (s *server) find(id string) map[string]any {
	for _, event := range s.events {
		if event["id"] == id {
			return event
		}
	}
	return nil
}
func (s *server) event(id string) (any, int) {
	event := s.find(id)
	if event == nil {
		return failure("event not found"), 404
	}
	return map[string]any{"Event": event}, 200
}
func (s *server) add(id string, body map[string]any) (any, int) {
	attr, ok := body["Attribute"].(map[string]any)
	if !ok || stringValue(attr["type"]) == "" || stringValue(attr["value"]) == "" {
		return failure("attribute type and value required"), 400
	}
	event := s.find(id)
	if event == nil {
		return failure("event not found"), 404
	}
	s.assignAttribute(attr, id)
	event["Attribute"] = append(event["Attribute"].([]map[string]any), attr)
	return map[string]any{"Attribute": attr}, 200
}
func stringValue(value any) string { valueString, _ := value.(string); return valueString }
func matchAttribute(attr, filters map[string]any) bool {
	for _, field := range []string{"value", "type", "event_id"} {
		if filter := stringValue(filters[field]); filter != "" && attr[field] != filter {
			return false
		}
	}
	return true
}
func (s *server) search(filters map[string]any, events bool) (any, int) {
	rows := []any{}
	for _, event := range s.events {
		attrs := matching(event, filters)
		if !events {
			rows = appendAttributes(rows, attrs)
			continue
		}
		if stringValue(filters["value"]) != "" && len(attrs) == 0 {
			continue
		}
		if id := stringValue(filters["eventid"]); id != "" && event["id"] != id {
			continue
		}
		rows = append(rows, map[string]any{"Event": event})
	}
	page, err := positive(filters["page"], 1)
	if err != nil {
		return failure("invalid page"), 400
	}
	limit, err := positive(filters["limit"], len(rows)+1)
	if err != nil {
		return failure("invalid limit"), 400
	}
	start64 := int64(page-1) * int64(limit)
	start := len(rows)
	if start64 < int64(start) {
		start = int(start64)
	}
	end := min(start+limit, len(rows))
	return map[string]any{"response": rows[start:end]}, 200
}
func matching(event, filters map[string]any) []map[string]any {
	out := []map[string]any{}
	for _, attr := range event["Attribute"].([]map[string]any) {
		if matchAttribute(attr, filters) {
			out = append(out, attr)
		}
	}
	return out
}
func positive(value any, fallback int) (int, error) {
	if value == nil {
		return fallback, nil
	}
	number, err := strconv.Atoi(fmt.Sprint(value))
	if err != nil || number < 1 || number > 1000000 {
		return 0, fmt.Errorf("invalid integer")
	}
	return number, nil
}
func (s *server) tags(name string) []any {
	out := []any{}
	seen := map[string]bool{}
	for _, event := range s.events {
		for _, attr := range event["Attribute"].([]map[string]any) {
			out = appendTags(out, seen, attr["Tag"], name)
		}
	}
	return out
}
func appendTags(out []any, seen map[string]bool, value any, needle string) []any {
	tags, _ := value.([]any)
	for _, value := range tags {
		tag, ok := value.(map[string]any)
		if !ok {
			continue
		}
		name := stringValue(tag["name"])
		if !seen[name] && strings.Contains(name, needle) {
			out = append(out, tag)
			seen[name] = true
		}
	}
	return out
}

func inlineAttributes(value any) ([]map[string]any, error) {
	out := []map[string]any{}
	if value == nil {
		return out, nil
	}
	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("attributes array")
	}
	for _, item := range items {
		attr, ok := item.(map[string]any)
		if !ok || stringValue(attr["type"]) == "" || stringValue(attr["value"]) == "" {
			return nil, fmt.Errorf("attribute")
		}
		out = append(out, attr)
	}
	return out, nil
}
func (s *server) assignAttribute(attr map[string]any, id string) {
	attr["id"] = s.id()
	attr["event_id"] = id
	attr["uuid"] = "synthetic-attribute-" + stringValue(attr["id"])
}

func appendAttributes(rows []any, attributes []map[string]any) []any {
	for _, attribute := range attributes {
		rows = append(rows, attribute)
	}
	return rows
}
