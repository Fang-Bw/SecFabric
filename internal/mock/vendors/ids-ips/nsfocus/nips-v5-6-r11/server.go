package mockvendor

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"sort"
	"strconv"
	"sync"
)

type nipsServer struct {
	mu                                     sync.Mutex
	password, apiKey, securityKey, session string
	next                                   int64
	entries                                map[int64]map[string]any
}

// New starts with no deny entries; the caller owns the HTTP listener.
func New(seed int64, credential string) http.Handler {
	return &nipsServer{password: credential, apiKey: fmt.Sprintf("fixture-api-%d", seed), securityKey: fmt.Sprintf("fixture-sign-%d", seed), session: fmt.Sprintf("fixture-session-%d", seed), next: 1, entries: map[int64]map[string]any{}}
}

func (s *nipsServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost && r.URL.Path == "/api/system/account/login/login" {
		s.login(w, r)
		return
	}
	if !s.authorized(r) {
		http.Error(w, "authentication required", 401)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case r.URL.Path == "/api/policy/globalList/black/manual" && r.Method == http.MethodGet:
		s.list(w, r)
	case r.URL.Path == "/api/policy/globalList/black/manual" && r.Method == http.MethodPost:
		s.change(w, r)
	case r.URL.Path == "/api/index/applyconfig" && r.Method == http.MethodPost:
		nipsJSON(w, map[string]any{"code": 2000})
	default:
		http.NotFound(w, r)
	}
}

func (s *nipsServer) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Lang     string `json:"lang"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&body) != nil {
		http.Error(w, "invalid login", 400)
		return
	}
	if body.Username == "" || body.Lang != "zh_CN" || subtle.ConstantTimeCompare([]byte(body.Password), []byte(s.password)) != 1 {
		http.Error(w, "invalid credentials", 401)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "sid", Value: s.session, Path: "/", HttpOnly: true})
	nipsJSON(w, map[string]any{"code": 2000, "data": map[string]any{"api_key": s.apiKey, "security_key": s.securityKey}})
}

func (s *nipsServer) authorized(r *http.Request) bool {
	cookie, err := r.Cookie("sid")
	if err != nil || cookie.Value != s.session {
		return false
	}
	q := r.URL.Query()
	if q.Get("apikey") != s.apiKey {
		return false
	}
	if _, err = strconv.ParseInt(q.Get("time"), 10, 64); err != nil {
		return false
	}
	payload := "security-key:" + s.securityKey + ";api-key:" + s.apiKey + ";time:" + q.Get("time") + ";rest-uri:" + r.URL.Path
	sum := sha256.Sum256([]byte(payload))
	return subtle.ConstantTimeCompare([]byte(hex.EncodeToString(sum[:])), []byte(q.Get("sign"))) == 1
}

func (s *nipsServer) list(w http.ResponseWriter, r *http.Request) {
	page, e1 := strconv.Atoi(r.URL.Query().Get("pageNo"))
	size, e2 := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if e1 != nil || e2 != nil || page < 1 || size < 1 || size > 6000 {
		http.Error(w, "invalid page", 400)
		return
	}
	keys := make([]int64, 0, len(s.entries))
	for id := range s.entries {
		keys = append(keys, id)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	rows := []any{}
	if page <= (len(keys)+size-1)/size {
		start := (page - 1) * size
		end := min(start+size, len(keys))
		for _, id := range keys[start:end] {
			rows = append(rows, s.entries[id])
		}
	}
	nipsJSON(w, map[string]any{"code": 2000, "data": map[string]any{"data": rows}})
}

func (s *nipsServer) change(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Action string          `json:"action"`
		Data   json.RawMessage `json:"data"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&body) != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	switch body.Action {
	case "insert":
		var row map[string]any
		if json.Unmarshal(body.Data, &row) != nil {
			http.Error(w, "invalid entry", 400)
			return
		}
		ip, _ := row["name"].(string)
		if _, err := netip.ParseAddr(ip); err != nil {
			http.Error(w, "invalid IP", 400)
			return
		}
		row["id"] = s.next
		row["enabled"] = "1"
		s.entries[s.next] = row
		s.next++
		nipsJSON(w, map[string]any{"code": 2000, "data": map[string]any{"id": row["id"]}})
	case "delete":
		var ids []int64
		if json.Unmarshal(body.Data, &ids) != nil || len(ids) == 0 || len(ids) > 100 {
			http.Error(w, "invalid ids", 400)
			return
		}
		for _, id := range ids {
			delete(s.entries, id)
		}
		nipsJSON(w, map[string]any{"code": 2000})
	default:
		http.Error(w, "invalid action", 400)
	}
}

func nipsJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
