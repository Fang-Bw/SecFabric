package mockvendor

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"sort"
	"sync"
)

type umcServer struct {
	mu              sync.Mutex
	password, token string
	entries         map[string]map[string]any
}

// New supplies neutral policies on a caller-owned listener; story targets stay absent.
func New(seed int64, credential string) http.Handler {
	s := &umcServer{password: credential, token: fmt.Sprintf("fixture-umc-token-%d", seed), entries: map[string]map[string]any{}}
	for i, ip := range []string{"198.51.100.241", "198.51.100.242"} {
		name := fmt.Sprintf("synthetic-neutral-%d", i+1)
		s.entries[name] = map[string]any{"strategyName": name, "ipSegments": []any{ip}, "strategyScope": 2, "cleaningDeviceScope": 1, "survivalTime": "永久", "action": 2, "isExpired": 0, "protectionName": "IPv4-All users"}
	}
	return s
}

func (s *umcServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost && r.URL.Path == "/UMC/restful/token/getRestfulInterfaceToken" {
		s.login(w, r)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("token")), []byte(s.token)) != 1 {
		http.Error(w, "authentication required", 401)
		return
	}
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch r.URL.Path {
	case "/UMC/restful/api/getBlackAndWhiteListStrategy":
		s.list(w, r)
	case "/UMC/restful/api/blackAndWhiteListStrategyConfig":
		s.change(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *umcServer) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"userName"`
		Key      string `json:"secretKey"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&body) != nil {
		http.Error(w, "invalid login", 400)
		return
	}
	if body.Username == "" || subtle.ConstantTimeCompare([]byte(body.Key), []byte(s.password)) != 1 {
		http.Error(w, "invalid credentials", 401)
		return
	}
	umcJSON(w, map[string]any{"code": 0, "token": s.token, "expireTime": "2099-01-01T00:00:00Z"})
}

func (s *umcServer) list(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Page int    `json:"page"`
		Size int    `json:"size"`
		Name string `json:"strategyName"`
		IP   string `json:"ip"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&body) != nil || body.Page < 1 || body.Size < 1 || body.Size > 500 {
		http.Error(w, "invalid page", 400)
		return
	}
	keys := make([]string, 0, len(s.entries))
	for name := range s.entries {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	rows := []any{}
	for _, name := range keys {
		row := s.entries[name]
		if matches(row, body.Name, body.IP) {
			rows = append(rows, row)
		}
	}
	if body.Page > (len(rows)+body.Size-1)/body.Size {
		rows = []any{}
	} else {
		start := (body.Page - 1) * body.Size
		rows = rows[start:min(start+body.Size, len(rows))]
	}
	umcJSON(w, map[string]any{"code": 0, "details": rows})
}

func matches(row map[string]any, name, ip string) bool {
	if name != "" && row["strategyName"] != name {
		return false
	}
	if ip == "" {
		return true
	}
	values, _ := row["ipSegments"].([]any)
	for _, v := range values {
		if v == ip {
			return true
		}
	}
	return false
}

func (s *umcServer) change(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Operation int              `json:"operationType"`
		Rows      []map[string]any `json:"configParam"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&body) != nil || len(body.Rows) == 0 || len(body.Rows) > 100 {
		http.Error(w, "invalid policy list", 400)
		return
	}
	if body.Operation != 1 && body.Operation != 3 {
		http.Error(w, "invalid operation", 400)
		return
	}
	for _, row := range body.Rows {
		if !validRow(row) {
			http.Error(w, "invalid policy", 400)
			return
		}
	}
	for _, row := range body.Rows {
		name := row["strategyName"].(string)
		if body.Operation == 1 {
			s.entries[name] = row
		} else {
			delete(s.entries, name)
		}
	}
	umcJSON(w, map[string]any{"code": 0})
}

func validRow(row map[string]any) bool {
	name, ok := row["strategyName"].(string)
	if !ok || name == "" {
		return false
	}
	ips, ok := row["ipSegments"].([]any)
	if !ok || len(ips) == 0 {
		return false
	}
	for _, value := range ips {
		ip, ok := value.(string)
		if !ok {
			return false
		}
		if _, err := netip.ParseAddr(ip); err != nil {
			return false
		}
	}
	return true
}

func umcJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
