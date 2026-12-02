// Package safeline simulates the documented reference wire facts independently.
// Legacy adapter-only routes are explicitly limited to offline compatibility.
package safeline

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
)

type group struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Comment  string   `json:"comment"`
	Original []string `json:"original"`
	CIDRs    []string `json:"cidrs"`
}
type server struct {
	mu         sync.Mutex
	credential string
	groups     []group
	hosts      []datasources.Host
	hour       time.Time
}

// New uses the same seed-based host world as the demo data sources. Timestamps
// represent the current UTC observation hour, and do not change across pages.
func New(seed int64, credential string) http.Handler {
	hosts := datasources.World(seed)
	s := &server{credential: credential, hosts: hosts, hour: time.Now().UTC().Truncate(time.Hour)}
	s.groups = append(s.groups, group{"17", "story-deny", "secfabric story", []string{}, []string{}})
	for i, h := range hosts {
		s.groups = append(s.groups, group{strconv.Itoa(100 + i), h.Name, "seeded host", []string{h.IP}, []string{h.IP + "/32"}})
	}
	return s
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.credential == "" || r.Header.Get("API-TOKEN") != s.credential {
		fail(w, 401, "unauthorized")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch r.URL.Path {
	case "/api/DetectLogAggregateView":
		s.aggregate(w, r)
	case "/api/EnableDisableDetectorAPI":
		if r.Method != "GET" {
			fail(w, 405, "method not allowed")
			return
		}
		reply(w, 200, envelope(map[string]any{"is_enabled": true}))
	case "/api/IPGroupAPI":
		s.ipgroups(w, r)
	case "/api/EditIPGroupItem":
		s.members(w, r)
	case "/api/ProfileAPI": // Synthetic legacy health fixture, not a vendor schema claim.
		if r.Method != "GET" {
			fail(w, 405, "method not allowed")
			return
		}
		reply(w, 200, envelope(map[string]any{"version": "mock-reference"}))
	case "/api/FilterV2API": // Existing raw-only capability has no reference RPC.
		if r.Method != "GET" {
			fail(w, 405, "method not allowed")
			return
		}
		reply(w, 200, envelope(map[string]any{"items": []any{}}))
	default:
		fail(w, 404, "unknown route")
	}
}
func (s *server) aggregate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		fail(w, 405, "method not allowed")
		return
	}
	count, err := number(r, "log_size", 1000, 1, 1000)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	if _, err = number(r, "time_interval", 86400, 1, 86400); err != nil {
		fail(w, 400, err.Error())
		return
	}
	condition := r.URL.Query().Get("condition")
	if condition != "" && condition != "src_ip_keyword" {
		fail(w, 400, "unsupported aggregate dimension")
		return
	}
	rows := make([]map[string]any, 0, min(count, len(s.hosts)))
	for i, h := range s.hosts[:min(count, len(s.hosts))] {
		src := fmt.Sprintf("198.51.100.%d", i+1)
		if i == 0 {
			src = "203.0.113.66"
		}
		rows = append(rows, map[string]any{"event_id": fmt.Sprintf("sf-story-%d", i), "timestamp": s.hour.Format(time.RFC3339), "src_ip": src, "dst_ip": h.IP, "dst_port": "443", "attack_type": "sqli", "reason": "Rejected suspicious query", "count": strconv.Itoa(12 + i), "action": "block", "website_name": h.Name})
	}
	reply(w, 200, map[string]any{"list": rows})
}
func (s *server) ipgroups(w http.ResponseWriter, r *http.Request) {
	if r.Method == "PUT" {
		s.updateGroup(w, r)
		return
	}
	if r.Method != "GET" {
		fail(w, 405, "method not allowed")
		return
	}
	if id := r.URL.Query().Get("id"); id != "" {
		g := s.find(id)
		if g == nil {
			fail(w, 404, "group not found")
			return
		}
		// ips belongs only to the pre-existing flocks adapter fixture.
		reply(w, 200, envelope(map[string]any{"id": g.ID, "name": g.Name, "ips": g.Original}))
		return
	}
	selected := make([]group, 0, len(s.groups))
	for _, g := range s.groups {
		if matches(r, g) {
			selected = append(selected, g)
		}
	}
	offset, err := number(r, "offset", 0, 0, int(^uint(0)>>1))
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	count, err := number(r, "count", 50, 1, 1000)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	start := min(offset, len(selected))
	end := start + min(count, len(selected)-start)
	reply(w, 200, envelope(map[string]any{"list": selected[start:end], "total": len(selected), "count": count, "offset": offset}))
}
func matches(r *http.Request, g group) bool {
	q := r.URL.Query()
	return (q.Get("name") == "" || slices.Contains(q["name"], g.Name)) && (q.Get("comment") == "" || slices.Contains(q["comment"], g.Comment)) && (q.Get("cidr") == "" || slices.Contains(g.CIDRs, q.Get("cidr")))
}
func (s *server) find(id string) *group {
	for i := range s.groups {
		if s.groups[i].ID == id {
			return &s.groups[i]
		}
	}
	return nil
}
func (s *server) members(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" && r.Method != "DELETE" {
		fail(w, 405, "method not allowed")
		return
	}
	var body struct {
		ID      int64    `json:"id"`
		Targets []string `json:"targets"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil || body.ID == 0 {
		fail(w, 400, "invalid member request")
		return
	}
	g := s.find(strconv.FormatInt(body.ID, 10))
	if g == nil {
		fail(w, 404, "group not found")
		return
	}
	for _, target := range body.Targets {
		if r.Method == "DELETE" {
			g.Original = slices.DeleteFunc(g.Original, func(v string) bool { return v == target })
			continue
		}
		if !slices.Contains(g.Original, target) {
			g.Original = append(g.Original, target)
		}
	}
	refreshCIDRs(g)
	if r.Method == "DELETE" {
		reply(w, 200, envelope(nil))
		return
	}
	reply(w, 200, envelope(g))
}
func refreshCIDRs(g *group) {
	g.CIDRs = make([]string, len(g.Original))
	for i, v := range g.Original {
		g.CIDRs[i] = v
		if !containsSlash(v) {
			g.CIDRs[i] += "/32"
		}
	}
}
func containsSlash(s string) bool {
	for _, r := range s {
		if r == '/' {
			return true
		}
	}
	return false
}
func (s *server) updateGroup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID       int64     `json:"id"`
		Name     *string   `json:"name"`
		Comment  *string   `json:"comment"`
		Original *[]string `json:"original"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
		fail(w, 400, "invalid group request")
		return
	}
	g := s.find(strconv.FormatInt(body.ID, 10))
	if g == nil {
		fail(w, 404, "group not found")
		return
	}
	if body.Name != nil {
		g.Name = *body.Name
	}
	if body.Comment != nil {
		g.Comment = *body.Comment
	}
	if body.Original != nil {
		g.Original = *body.Original
		refreshCIDRs(g)
	}
	reply(w, 200, g)
}
func number(r *http.Request, key string, fallback, low, high int) (int, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback, nil
	}
	n, e := strconv.Atoi(raw)
	if e != nil || n < low || n > high {
		return 0, fmt.Errorf("invalid %s", key)
	}
	return n, nil
}
func envelope(data any) map[string]any { return map[string]any{"err": nil, "msg": "ok", "data": data} }
func fail(w http.ResponseWriter, status int, message string) {
	reply(w, status, map[string]any{"err": map[string]any{"code": status}, "msg": message, "data": nil})
}
func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
