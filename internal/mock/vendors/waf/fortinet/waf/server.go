// Package mockvendor provides an independent FortiWeb HTTP fixture.
package mockvendor

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type member struct {
	ID       int    `json:"id"`
	Type     int    `json:"type"`
	IP       string `json:"iPv4IPv6"`
	Severity int    `json:"severity"`
	Trigger  string `json:"triggerPolicy"`
	Status   int    `json:"status"`
}

type server struct {
	mu         sync.Mutex
	credential string
	books      map[string][]member
	next       int
}

// New seeds neutral documentation addresses; scenario targets require requests.
func New(_ int64, credential string) http.Handler {
	return &server{credential: credential, books: map[string][]member{"secfabric-blocks": {
		{ID: 1, Type: 2, IP: "198.51.100.241", Severity: 2, Status: 1},
		{ID: 2, Type: 2, IP: "198.51.100.242", Severity: 2, Status: 1},
	}}, next: 3}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != base64.StdEncoding.EncodeToString([]byte("demo:"+s.credential)) {
		http.Error(w, "unauthorized", 401)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "GET" && r.URL.Path == "/api/v1.0/System/Status/Online" {
		respond(w, map[string]any{"status": 1, "msg": "ok", "version": "fixture"})
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if (len(parts) != 7 && len(parts) != 8) || strings.Join(parts[:5], "/") != "api/v1.0/WebProtection/Access/IPList" || parts[6] != "IPListCreateIPListPolicyMember" {
		http.NotFound(w, r)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	book := parts[5]
	switch r.Method {
	case "GET":
		if len(parts) != 7 {
			http.NotFound(w, r)
			return
		}
		rows := s.books[book]
		if rows == nil {
			rows = []member{}
		}
		respond(w, rows)
	case "POST":
		if len(parts) != 7 {
			http.NotFound(w, r)
			return
		}
		var m member
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&m) != nil || m.IP == "" || m.Type != 2 || m.Severity != 2 || m.Trigger != "" {
			http.Error(w, "invalid member", 400)
			return
		}
		m.ID = s.next
		s.next++
		m.Status = 1
		s.books[book] = append(s.books[book], m)
		respond(w, map[string]any{"status": 1, "affected": 1, "msg": "ok"})
	case "DELETE":
		if len(parts) != 8 {
			http.NotFound(w, r)
			return
		}
		id, err := strconv.Atoi(parts[7])
		if err != nil {
			http.Error(w, "invalid ID", 400)
			return
		}
		rows := s.books[book]
		n := 0
		kept := make([]member, 0, len(rows))
		for _, m := range rows {
			if m.ID == id {
				n++
			} else {
				kept = append(kept, m)
			}
		}
		s.books[book] = kept
		respond(w, map[string]any{"status": 1, "affected": n, "msg": "ok"})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
func respond(w http.ResponseWriter, v any) {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		return
	}
}
