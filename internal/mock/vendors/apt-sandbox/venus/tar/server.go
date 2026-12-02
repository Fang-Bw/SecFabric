// Package mockvendor implements independent TAR fixtures from reviewed protocol facts.
package mockvendor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type server struct {
	mu         sync.Mutex
	seed       int64
	credential string
	token      string
	challenge  bool
}

func New(seed int64, credential string) http.Handler {
	return &server{seed: seed, credential: credential}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method == "GET" && r.URL.Path == "/tar/user/checkCode" {
		s.challenge = true
		send(w, 200, map[string]any{"codeKey": "fake-key", "codeValue": "ZmFrZS1jb2Rl"})
		return
	}
	var body map[string]any
	if r.Method != "GET" {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
			send(w, 400, map[string]any{"code": 400})
			return
		}
	}
	if r.Method == "POST" && r.URL.Path == "/tar/user/login" {
		s.login(w, body)
		return
	}
	if s.token == "" || r.Header.Get("Authorization") != "Bearer "+s.token || r.Header.Get("Cookie") != "satoken="+s.token {
		send(w, 401, map[string]any{"code": 401})
		return
	}
	if !routes[r.Method+" "+r.URL.Path] {
		send(w, 404, map[string]any{"code": 404})
		return
	}
	var value any = map[string]any{}
	switch r.URL.Path {
	case "/tar/user/logout":
		s.token = ""
		value = map[string]any{"ok": true}
	case "/tar/user/info":
		value = map[string]any{"userName": "demo", "role": "admin"}
	case "/tar/dashboard/overview":
		value = map[string]any{"posture": "stable"}
	case "/tar/dashboard/statistics/total":
		value = 7
	case "/tar/asset/page":
		value = map[string]any{"records": []any{map[string]any{"assetName": fmt.Sprintf("fixture-asset-%d", s.seed)}}, "total": 1}
	case "/tar/asset/getAssetById":
		value = map[string]any{"id": body["id"], "assetName": fmt.Sprintf("fixture-asset-%d", s.seed)}
	case "/tar/eventLog/detailPage":
		value = map[string]any{"records": []any{map[string]any{"eventName": "fixture-event", "pageNum": body["pageNum"]}}, "total": 1}
	case "/tar/pcap/detail":
		value = map[string]any{"pcapName": "fixture.pcap"}
	case "/tar/pcap/trackFlow":
		value = map[string]any{"stream": "fixture-flow"}
	case "/tar/echo":
		value = body
	}
	send(w, 200, value)
}
func (s *server) login(w http.ResponseWriter, body map[string]any) {
	if !s.challenge || body["logonName"] != "demo" || body["pwd"] != s.credential || body["checkCode"] != "fake-code" || body["codeKey"] != "fake-key" || body["formState"] != "1" {
		send(w, 401, map[string]any{"code": 401})
		return
	}
	s.challenge = false
	s.token = fmt.Sprintf("fake-tar-session-%d", s.seed)
	w.Header().Set("Set-Cookie", "satoken="+s.token+"; Path=/")
	send(w, 200, map[string]any{"tokenValue": s.token})
}
func send(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
