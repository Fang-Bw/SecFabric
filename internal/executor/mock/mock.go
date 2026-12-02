// Package mock provides the strict, ordered offline SFP test server.
package mock

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type Request struct {
	Method, Path string
	Query        url.Values
	Headers      http.Header
	Cookies      map[string]string
	BodyJSON     any
	Matched      bool
}
type Server struct {
	*httptest.Server
	mu          sync.Mutex
	rules       []pkgspec.MockRule
	used        []int
	requests    []Request
	connections map[net.Conn]struct{}
}

func New(rules []pkgspec.MockRule) *Server {
	s := &Server{rules: rules, used: make([]int, len(rules)), connections: map[net.Conn]struct{}{}}
	s.Server = httptest.NewUnstartedServer(http.HandlerFunc(s.serve))
	s.Server.Config.ConnState = s.trackConnection
	s.Server.Start()
	return s
}
func (s *Server) trackConnection(connection net.Conn, state http.ConnState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch state {
	case http.StateNew:
		s.connections[connection] = struct{}{}
	case http.StateClosed, http.StateHijacked:
		delete(s.connections, connection)
	}
}

// Close releases only this fixture's sockets. Thousands of short offline cases
// otherwise exhaust local ephemeral ports while completed connections linger.
// Response handling stays unchanged; reset-on-close applies only at cleanup.
func (s *Server) Close() {
	s.mu.Lock()
	for connection := range s.connections {
		if tcp, ok := connection.(*net.TCPConn); ok {
			// A timed-out client may have closed the socket before its state callback.
			_ = tcp.SetLinger(0)
		}
	}
	s.mu.Unlock()
	s.Server.Close()
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	request := Request{Method: r.Method, Path: r.URL.EscapedPath(), Query: r.URL.Query(), Headers: r.Header.Clone(), Cookies: map[string]string{}}
	for _, c := range r.Cookies() {
		request.Cookies[c.Name] = c.Value
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, pkgspec.MaxFileBytes+1))
	if err == nil && len(b) > 0 {
		_ = json.Unmarshal(b, &request.BodyJSON)
	}
	response, found := s.match(request)
	if !found {
		http.Error(w, "unmatched mock request", http.StatusNotImplemented)
		return
	}
	if response.DelayMs > 0 {
		timer := time.NewTimer(time.Duration(response.DelayMs) * time.Millisecond)
		defer timer.Stop()
		select {
		case <-r.Context().Done():
			return
		case <-timer.C:
		}
	}
	for k, v := range response.Headers {
		w.Header().Set(k, v)
	}
	var data []byte
	if text, ok := response.Body.(string); ok {
		data = []byte(text)
	} else if response.Body != nil {
		data, err = expr.CompactJSON(response.Body)
		if err != nil {
			http.Error(w, "invalid mock body", 500)
			return
		}
		if w.Header().Get("Content-Type") == "" {
			w.Header().Set("Content-Type", "application/json")
		}
	}
	status := response.Status
	if status == 0 {
		status = 200
	}
	w.WriteHeader(status)
	_, _ = w.Write(data)
}
func (s *Server) match(r Request) (pkgspec.MockResponse, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, rule := range s.rules {
		limit := 1
		if rule.Times != nil {
			limit = *rule.Times
		}
		if limit > 0 && s.used[i] >= limit {
			continue
		}
		if !matches(rule.Match, r) {
			continue
		}
		s.used[i]++
		r.Matched = true
		s.requests = append(s.requests, r)
		return rule.Respond, true
	}
	s.requests = append(s.requests, r)
	return pkgspec.MockResponse{}, false
}
func matches(m pkgspec.MockMatch, r Request) bool {
	if m.Method != r.Method || m.Path != r.Path {
		return false
	}
	for k, v := range m.Query {
		if !matchValues(v, r.Query[k]) {
			return false
		}
	}
	for k, v := range m.Headers {
		if !matchValues(v, r.Headers.Values(k)) {
			return false
		}
	}
	for k, v := range m.Cookies {
		actual, ok := r.Cookies[k]
		if !ok || fmt.Sprint(v) != actual {
			return false
		}
	}
	return m.BodyJSON == nil || contains(m.BodyJSON, r.BodyJSON)
}
func matchValues(expected any, actual []string) bool {
	if matcher, ok := expected.(map[string]any); ok {
		return len(matcher) == 1 && matcher["exists"] == true && len(actual) > 0 && actual[0] != ""
	}
	list, ok := expected.([]any)
	if !ok {
		return len(actual) > 0 && fmt.Sprint(expected) == actual[0]
	}
	if len(list) > len(actual) {
		return false
	}
	for i, v := range list {
		if fmt.Sprint(v) != actual[i] {
			return false
		}
	}
	return true
}
func contains(expected, actual any) bool {
	switch value := expected.(type) {
	case map[string]any:
		return objectContains(value, actual)
	case []any:
		return listContains(value, actual)
	default:
		eb, _ := json.Marshal(expected)
		ab, _ := json.Marshal(actual)
		return reflect.DeepEqual(eb, ab)
	}
}
func objectContains(expected map[string]any, actual any) bool {
	values, ok := actual.(map[string]any)
	if !ok {
		return false
	}
	for key, v := range expected {
		value, ok := values[key]
		if !ok || !contains(v, value) {
			return false
		}
	}
	return true
}
func listContains(expected []any, actual any) bool {
	values, ok := actual.([]any)
	if !ok {
		return false
	}
	used := make([]bool, len(values))
	for _, v := range expected {
		index := matchingItem(v, values, used)
		if index < 0 {
			return false
		}
		used[index] = true
	}
	return true
}
func matchingItem(expected any, values []any, used []bool) int {
	for i, v := range values {
		if !used[i] && contains(expected, v) {
			return i
		}
	}
	return -1
}
func (s *Server) Verify() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	issues := []string{}
	for _, r := range s.requests {
		if !r.Matched {
			issues = append(issues, "unmatched "+r.Method+" "+r.Path)
		}
	}
	for i, r := range s.rules {
		limit := 1
		if r.Times != nil {
			limit = *r.Times
		}
		if limit > 0 && s.used[i] < limit {
			issues = append(issues, fmt.Sprintf("unused rule %d: %s %s (%d/%d)", i, r.Match.Method, r.Match.Path, s.used[i], limit))
		}
	}
	if len(issues) > 0 {
		return fmt.Errorf("%s", strings.Join(issues, "; "))
	}
	return nil
}
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.Marshal(s.requests)
	var copy []Request
	_ = json.Unmarshal(b, &copy)
	return copy
}
