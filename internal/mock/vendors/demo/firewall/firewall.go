// Package firewall is an embeddable, stateful demonstration firewall. It never
// opens a listener itself; the host controls its lifetime and network binding.
package firewall

import (
	"crypto/subtle"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Faults struct {
	HideWrites   bool
	FailRollback bool
	Delay        time.Duration
	FailureRate  float64
	Down         bool
}
type Options struct {
	Username, Password string
	SessionTTL         time.Duration
	Seed               int64
	Faults             Faults
	Now                func() time.Time
	Random             func() float64
}
type Entry struct {
	IP       string `json:"ip"`
	ExpireAt string `json:"expireAt"`
	Comment  string `json:"comment"`
}
type Firewall struct {
	mu       sync.Mutex
	options  Options
	faults   Faults
	sessions map[string]time.Time
	entries  map[string]Entry
}

func New(o Options) *Firewall {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Random == nil {
		o.Random = rand.Float64
	}
	if o.SessionTTL == 0 {
		o.SessionTTL = 20 * time.Minute
	}
	return &Firewall{options: o, faults: o.Faults, sessions: map[string]time.Time{}, entries: map[string]Entry{}}
}
func (f *Firewall) SetFaults(v Faults) { f.mu.Lock(); defer f.mu.Unlock(); f.faults = v }
func (f *Firewall) ExpireSessions() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessions = map[string]time.Time{}
}
func (f *Firewall) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	faults := f.faults
	failed := faults.FailureRate > 0 && f.options.Random() < faults.FailureRate
	f.mu.Unlock()
	if faults.Delay > 0 {
		timer := time.NewTimer(faults.Delay)
		defer timer.Stop()
		select {
		case <-r.Context().Done():
			return
		case <-timer.C:
		}
	}
	// A powered-off device cannot return an authentication response. Abort the
	// transport for every endpoint, including login and health probes.
	if faults.Down {
		panic(http.ErrAbortHandler)
	}
	if failed || (faults.FailRollback && r.Method == "DELETE") {
		reply(w, 503, 503, "device unavailable", nil)
		return
	}
	if r.Method == "POST" && r.URL.Path == "/api/v1/login" {
		f.login(w, r)
		return
	}
	if !f.authenticated(r) {
		reply(w, 200, 401, "session expired", nil)
		return
	}
	switch {
	case r.Method == "GET" && r.URL.Path == "/api/v1/system/info":
		reply(w, 200, 0, "", map[string]any{"version": "1.0.0-demo", "hostname": "demo-firewall"})
	case r.Method == "GET" && f.readonly(w, r):
		return
	case r.Method == "GET" && r.URL.Path == "/api/v1/blacklist":
		f.list(w, r)
	case r.Method == "POST" && r.URL.Path == "/api/v1/blacklist":
		f.add(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/v1/blacklist/"):
		f.entry(w, r)
	default:
		reply(w, 404, 404, "endpoint not found", nil)
	}
}
func (f *Firewall) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&input) != nil {
		reply(w, 400, 400, "invalid login body", nil)
		return
	}
	if f.options.Password == "" || input.Username != f.options.Username || subtle.ConstantTimeCompare([]byte(input.Password), []byte(f.options.Password)) != 1 {
		reply(w, 200, 401, "invalid credentials", nil)
		return
	}
	token := uuid.NewString()
	f.mu.Lock()
	f.sessions[token] = f.options.Now().Add(f.options.SessionTTL)
	f.mu.Unlock()
	reply(w, 200, 0, "", map[string]any{"token": token})
}
func (f *Firewall) authenticated(r *http.Request) bool {
	cookie, err := r.Cookie("SESSIONID")
	if err != nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	until, ok := f.sessions[cookie.Value]
	return ok && f.options.Now().Before(until)
}
func (f *Firewall) list(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if offset < 0 {
		offset = 0
	}
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	f.mu.Lock()
	items := []Entry{}
	for _, e := range f.entries {
		items = append(items, e)
	}
	f.mu.Unlock()
	sort.Slice(items, func(i, j int) bool { return items[i].IP < items[j].IP })
	total := len(items)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	reply(w, 200, 0, "", map[string]any{"items": items[offset:end], "total": total})
}
func validIP(s string) bool {
	if _, err := netip.ParseAddr(s); err == nil {
		return true
	}
	_, err := netip.ParsePrefix(s)
	return err == nil
}
func (f *Firewall) add(w http.ResponseWriter, r *http.Request) {
	var entry Entry
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&entry) != nil || !validIP(entry.IP) {
		reply(w, 400, 400, "invalid blacklist entry", nil)
		return
	}
	f.mu.Lock()
	f.entries[entry.IP] = entry
	f.mu.Unlock()
	reply(w, 200, 0, "", map[string]any{"applied": true})
}
func (f *Firewall) entry(w http.ResponseWriter, r *http.Request) {
	ip := strings.TrimPrefix(r.URL.Path, "/api/v1/blacklist/")
	if !validIP(ip) {
		reply(w, 400, 400, "invalid IP", nil)
		return
	}
	f.mu.Lock()
	entry, exists := f.entries[ip]
	if f.faults.HideWrites && r.Method == "GET" {
		exists = false
	}
	if r.Method == "DELETE" {
		delete(f.entries, ip)
	}
	f.mu.Unlock()
	switch r.Method {
	case "GET":
		reply(w, 200, 0, "", map[string]any{"exists": exists, "ip": ip, "expireAt": entry.ExpireAt, "comment": entry.Comment})
	case "DELETE":
		reply(w, 200, 0, "", map[string]any{"applied": exists})
	default:
		reply(w, 405, 405, "method not allowed", nil)
	}
}
func reply(w http.ResponseWriter, status, code int, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "message": message, "data": data})
}
