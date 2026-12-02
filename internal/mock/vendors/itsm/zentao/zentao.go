// Package zentao provides an independently authored ZenTao RESTful v1 simulator.
package zentao

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type server struct {
	mu               sync.Mutex
	credential       string
	token            string
	next             int
	ticketsAvailable bool
	rows             map[string]map[int]map[string]any
}

// New returns a deterministic handler with the native ticket module enabled.
func New(seed int64, credential string) http.Handler {
	return NewWithTickets(seed, credential, true)
}

// NewWithTickets permits testing the documented Bug fallback when tickets are absent.
func NewWithTickets(seed int64, credential string, available bool) http.Handler {
	s := &server{credential: credential, token: fmt.Sprintf("fake-zentao-session-%d", seed), next: 100, ticketsAvailable: available, rows: map[string]map[int]map[string]any{"tickets": {}, "bugs": {}}}
	for _, resource := range []string{"tickets", "bugs"} {
		for id := 1; id <= 3; id++ {
			s.rows[resource][id] = newRow(resource, id, 1)
			s.rows[resource][id]["title"] = fmt.Sprintf("Security investigation %d / scene %d", id, seed)
		}
	}
	return s
}

func newRow(resource string, id, product int) map[string]any {
	row := map[string]any{"id": id, "product": product, "module": 0, "title": "", "type": "security", "pri": 2, "assignedTo": nil, "openedBy": map[string]any{"account": "demo"}, "openedDate": "2026-10-15 08:00:00", "resolvedDate": nil, "deleted": false}
	if resource == "bugs" {
		row["steps"] = ""
		row["severity"] = 3
		row["status"] = "active"
		row["lastEditedDate"] = nil
		row["editedDate"] = nil
		row["resolution"] = ""
		row["openedBuild"] = "trunk"
		return row
	}
	row["desc"] = ""
	row["status"] = "wait"
	row["editedDate"] = "2026-10-16 08:00:00"
	row["pri"] = 0
	return row
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/api.php/v1/") {
		fail(w, 404)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	path := strings.TrimPrefix(r.URL.Path, "/api.php/v1/")
	if path == "tokens" {
		s.login(w, r)
		return
	}
	if r.Header.Get("Token") != s.token {
		fail(w, 401)
		return
	}
	parts := strings.Split(path, "/")
	if len(parts) == 3 && parts[0] == "products" && parts[2] == "bugs" {
		product, err := strconv.Atoi(parts[1])
		if err != nil || product < 1 {
			fail(w, 400)
			return
		}
		s.collection(w, r, "bugs", product)
		return
	}
	resource := parts[0]
	if resource != "bugs" && resource != "tickets" {
		fail(w, 404)
		return
	}
	if resource == "tickets" && !s.ticketsAvailable {
		fail(w, 404)
		return
	}
	if len(parts) == 1 && resource == "tickets" {
		s.collection(w, r, resource, 0)
		return
	}
	if len(parts) < 2 || len(parts) > 3 {
		fail(w, 404)
		return
	}
	id, err := strconv.Atoi(parts[1])
	if err != nil || id < 1 {
		fail(w, 400)
		return
	}
	row, ok := s.rows[resource][id]
	if !ok {
		fail(w, 404)
		return
	}
	if len(parts) == 3 {
		if resource != "bugs" {
			fail(w, 404)
			return
		}
		s.transition(w, r, row, parts[2])
		return
	}
	switch r.Method {
	case http.MethodGet:
		respond(w, 200, row)
	case http.MethodPut:
		s.edit(w, r, resource, row)
	case http.MethodDelete:
		delete(s.rows[resource], id)
		respond(w, 200, map[string]any{"message": "success"})
	default:
		fail(w, 405)
	}
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	body, ok := decode(r)
	if r.Method != http.MethodPost || !ok || !keys(body, "account", "password") || body["account"] != "demo" || body["password"] != s.credential {
		fail(w, 401)
		return
	}
	respond(w, 201, map[string]any{"token": s.token})
}

func (s *server) collection(w http.ResponseWriter, r *http.Request, resource string, product int) {
	if r.Method == http.MethodPost {
		s.create(w, r, resource, product)
		return
	}
	if r.Method != http.MethodGet {
		fail(w, 405)
		return
	}
	page, limit := 1, 20
	var err error
	if v := r.URL.Query().Get("page"); v != "" {
		page, err = strconv.Atoi(v)
	}
	if err != nil || page < 1 {
		fail(w, 400)
		return
	}
	if v := r.URL.Query().Get("limit"); v != "" {
		limit, err = strconv.Atoi(v)
	}
	if err != nil || limit < 1 || limit > 1000 {
		fail(w, 400)
		return
	}
	for key := range r.URL.Query() {
		if !slices.Contains([]string{"page", "limit", "browseType", "param", "orderBy"}, key) {
			fail(w, 400)
			return
		}
	}
	ids := []int{}
	for id, row := range s.rows[resource] {
		if product == 0 || row["product"] == product {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	rows := []any{}
	start := min((page-1)*limit, len(ids))
	end := min(start+limit, len(ids))
	for _, id := range ids[start:end] {
		row := maps.Clone(s.rows[resource][id])
		if resource == "bugs" {
			status := row["status"].(string)
			row["status"] = map[string]any{"code": status, "name": map[string]string{"active": "Active", "resolved": "Resolved", "closed": "Closed"}[status]}
		}
		rows = append(rows, row)
	}
	respond(w, 200, map[string]any{"page": page, "limit": limit, "total": len(ids), resource: rows})
}

func (s *server) create(w http.ResponseWriter, r *http.Request, resource string, product int) {
	body, ok := decode(r)
	if !ok || !validFields(resource, body, true) {
		fail(w, 400)
		return
	}
	if resource == "tickets" {
		product = int(body["product"].(float64))
	}
	s.next++
	row := newRow(resource, s.next, product)
	for key, value := range body {
		row[key] = value
	}
	// Persist identity and numeric product uniformly, independently of JSON number decoding.
	row["product"] = product
	s.rows[resource][s.next] = row
	respond(w, 200, row)
}

func validFields(resource string, body map[string]any, create bool) bool {
	if resource == "tickets" {
		allowed := []string{"product", "module", "title", "type"}
		if !create {
			allowed = append(allowed, "desc")
		}
		if !keys(body, allowed...) {
			return false
		}
		if create && (!positive(body["product"]) || text(body["title"]) == "") {
			return false
		}
		if v, ok := body["type"]; ok && !slices.Contains([]string{"code", "data", "stuck", "security", "affair"}, text(v)) {
			return false
		}
		return true
	}
	if !keys(body, "branch", "module", "execution", "title", "keywords", "severity", "pri", "type", "os", "browser", "steps", "task", "story", "deadline", "openedBuild") {
		return false
	}
	if text(body["title"]) == "" || !range14(body["severity"]) || !range14(body["pri"]) {
		return false
	}
	return slices.Contains([]string{"codeerror", "config", "install", "security", "performance", "standard", "automation", "designdefect", "others"}, text(body["type"]))
}

func (s *server) edit(w http.ResponseWriter, r *http.Request, resource string, row map[string]any) {
	body, ok := decode(r)
	if !ok || !validFields(resource, body, false) {
		fail(w, 400)
		return
	}
	for key, value := range body {
		row[key] = value
	}
	if resource == "bugs" {
		row["lastEditedDate"] = "2026-10-19 08:00:00"
	} else {
		row["editedDate"] = "2026-10-19 08:00:00"
	}
	respond(w, 200, row)
}

func (s *server) transition(w http.ResponseWriter, r *http.Request, row map[string]any, action string) {
	body, ok := decode(r)
	if r.Method != http.MethodPost || !ok {
		fail(w, 400)
		return
	}
	switch action {
	case "resolve":
		if row["status"] != "active" || !keys(body, "resolution", "resolvedBuild", "resolvedDate", "assignedTo", "comment", "duplicateBug") || !slices.Contains([]string{"bydesign", "duplicate", "external", "fixed", "notrepro", "postponed", "willnotfix", "tostory"}, text(body["resolution"])) {
			fail(w, 400)
			return
		}
		if body["resolution"] == "duplicate" && !positive(body["duplicateBug"]) {
			fail(w, 400)
			return
		}
		row["status"] = "resolved"
		row["resolution"] = body["resolution"]
		row["resolvedDate"] = "2026-10-19 08:00:00"
	case "close":
		if row["status"] != "resolved" || !keys(body, "comment") {
			fail(w, 400)
			return
		}
		row["status"] = "closed"
	case "active":
		if !slices.Contains([]any{"resolved", "closed"}, row["status"]) || text(body["openedBuild"]) == "" || !keys(body, "assignedTo", "openedBuild", "comment") {
			fail(w, 400)
			return
		}
		row["status"] = "active"
		row["resolvedDate"] = nil
		row["resolution"] = ""
	default:
		fail(w, 404)
		return
	}
	row["lastEditedDate"] = "2026-10-19 08:00:00"
	respond(w, 200, row)
}

func decode(r *http.Request) (map[string]any, bool) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return nil, false
	}
	var body map[string]any
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if decoder.Decode(&body) != nil || body == nil {
		return nil, false
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return nil, false
	}
	return body, true
}
func keys(body map[string]any, allowed ...string) bool {
	for key := range body {
		if !slices.Contains(allowed, key) {
			return false
		}
	}
	return true
}
func text(v any) string   { s, _ := v.(string); return strings.TrimSpace(s) }
func positive(v any) bool { n, ok := v.(float64); return ok && n >= 1 && n == float64(int(n)) }
func range14(v any) bool  { n, ok := v.(float64); return ok && n >= 1 && n <= 4 && n == float64(int(n)) }
func fail(w http.ResponseWriter, status int) {
	respond(w, status, map[string]any{"error": http.StatusText(status)})
}
func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
