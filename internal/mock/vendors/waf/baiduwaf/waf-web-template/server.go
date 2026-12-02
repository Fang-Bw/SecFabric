// Package mockvendor independently checks BCE signature fields and template state.
package mockvendor

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

type server struct {
	mu        sync.Mutex
	key       string
	next      int
	templates map[string]map[string]any
	inventory map[string][]map[string]any
}

// New contains two synthetic rows per family, unrelated to response-story targets.
func New(_ int64, credential string) http.Handler {
	s := &server{key: credential, templates: map[string]map[string]any{}, inventory: map[string][]map[string]any{}}
	for _, family := range []string{"webTemplate", "whiteRules", "regionRules"} {
		for i := 1; i <= 2; i++ {
			key := fmt.Sprintf("inventory-%s-%d", family, i)
			row := map[string]any{"ruleID": key, "ruleName": key, "switch": 1}
			if family == "webTemplate" {
				row["templateKey"], row["name"] = key, key
				s.templates[key] = row
				continue
			}
			s.inventory[family] = append(s.inventory[family], row)
		}
	}
	return s
}
func mac(key []byte, value string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(value))
	return h.Sum(nil)
}
func (s *server) authorized(r *http.Request) bool {
	a := strings.Split(r.Header.Get("Authorization"), "/")
	if len(a) != 6 || a[0] != "bce-auth-v1" || a[1] == "" || a[3] != "1800" || a[4] != "content-type;host;x-bce-date" {
		return false
	}
	date := r.Header.Get("x-bce-date")
	if a[2] != date {
		return false
	}
	if _, err := time.Parse("2006-01-02T15:04:05Z", date); err != nil {
		return false
	}
	esc := func(v string) string { return strings.ReplaceAll(url.QueryEscape(v), "+", "%20") }
	c := r.Method + "\n" + r.URL.EscapedPath() + "\n" + strings.ReplaceAll(r.URL.Query().Encode(), "+", "%20") + "\ncontent-type:" + esc(r.Header.Get("Content-Type")) + "\nhost:" + esc(r.Host) + "\nx-bce-date:" + esc(date)
	signature := hex.EncodeToString(mac([]byte(hex.EncodeToString(mac([]byte(s.key), strings.Join(a[:4], "/")))), c))
	return hmac.Equal([]byte(signature), []byte(a[5]))
}
func emit(w http.ResponseWriter, status int, result any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"success": status == 200, "status": status, "result": result})
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.authorized(r) {
		emit(w, 401, nil)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "v1" || parts[1] != "waf" {
		http.NotFound(w, r)
		return
	}
	family, action := parts[2], parts[3]
	if family != "webTemplate" && family != "whiteRules" && family != "regionRules" {
		http.NotFound(w, r)
		return
	}
	var body map[string]any
	if r.Method == "POST" {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
			emit(w, 400, nil)
			return
		}
	}
	if action == "list" && r.Method == "POST" {
		s.list(w, family, body)
		return
	}
	if family != "webTemplate" {
		emit(w, 404, nil)
		return
	}
	s.template(w, r, action, body)
}

func (s *server) list(w http.ResponseWriter, family string, body map[string]any) {
	page, ok := pageNumber(body["pageNo"], 1)
	size, valid := pageNumber(body["pageSize"], 20)
	if !ok || !valid || size > 100 {
		emit(w, 400, nil)
		return
	}
	rows := append([]map[string]any{}, s.inventory[family]...)
	if family == "webTemplate" {
		for _, row := range s.templates {
			rows = append(rows, row)
		}
	}
	filtered := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if inventoryMatches(row, body) {
			filtered = append(filtered, row)
		}
	}
	rows = filtered
	sort.Slice(rows, func(i, j int) bool {
		left, right := fmt.Sprint(rows[i]["ruleName"]), fmt.Sprint(rows[j]["ruleName"])
		if left != right {
			return left < right
		}
		return fmt.Sprint(rows[i]["templateKey"]) < fmt.Sprint(rows[j]["templateKey"])
	})
	start := min((page-1)*size, len(rows))
	end := min(start+size, len(rows))
	emit(w, 200, map[string]any{"result": rows[start:end], "totalCount": len(rows)})
}

func inventoryMatches(row, filter map[string]any) bool {
	if value, ok := filter["switch"]; ok && fmt.Sprint(row["switch"]) != fmt.Sprint(value) {
		return false
	}
	for _, key := range []string{"ruleName", "templateName"} {
		name, _ := filter[key].(string)
		if name != "" && !strings.Contains(fmt.Sprint(row["ruleName"]), name) {
			return false
		}
	}
	return true
}

func pageNumber(value any, fallback int) (int, bool) {
	if value == nil {
		return fallback, true
	}
	n, ok := value.(float64)
	if !ok || n < 1 || n > 1000000 || n != float64(int(n)) {
		return 0, false
	}
	return int(n), true
}
func (s *server) template(w http.ResponseWriter, r *http.Request, action string, body map[string]any) {
	key := r.URL.Query().Get("templateKey")
	if r.Method == "POST" {
		key, _ = body["templateKey"].(string)
	}
	if action == "save" && r.Method == "POST" {
		if body["name"] == nil {
			emit(w, 400, nil)
			return
		}
		if key == "" {
			s.next++
			key = fmt.Sprintf("mock-template-%d", s.next)
		}
		body["templateKey"] = key
		body["ruleName"] = body["name"]
		s.templates[key] = body
		emit(w, 200, map[string]string{"templateKey": key})
		return
	}
	item, ok := s.templates[key]
	if !ok {
		emit(w, 404, nil)
		return
	}
	switch {
	case action == "detail" && r.Method == "GET":
		emit(w, 200, item)
	case action == "delete" && r.Method == "DELETE":
		delete(s.templates, key)
		emit(w, 200, map[string]any{})
	case action == "switch" && r.Method == "POST":
		item["switch"] = body["switch"]
		emit(w, 200, map[string]any{})
	default:
		emit(w, 405, nil)
	}
}
