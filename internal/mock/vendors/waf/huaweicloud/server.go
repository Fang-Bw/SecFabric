// Package huaweicloud simulates the five huawei__waf methods using independently
// authored data. Facts: octobus@fe5f59b:services/huawei__waf (D27).
package huaweicloud

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

type server struct {
	mu         sync.Mutex
	seed       int64
	credential string
	rules      []map[string]any
	next       int
}

func New(seed int64, credential string) http.Handler {
	s := &server{seed: seed, credential: credential, next: 1000}
	s.rules = s.seedRules()
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		fail(w, 400, "request too large")
		return
	}
	if !s.authorized(r, body) {
		fail(w, 401, "authentication failed")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prefix := "/v1/fake-project/waf"
	if !strings.HasPrefix(r.URL.Path, prefix+"/") {
		fail(w, 404, "unknown project or endpoint")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, prefix)
	switch path {
	case "/instance":
		s.list(w, r, s.sites())
	case "/policy":
		s.list(w, r, []map[string]any{{"id": "fake-policy", "name": "Shared story policy", "level": 2, "action": map[string]any{"category": "block"}, "timestamp": int64(1791331200000)}})
	case "/policy/fake-policy/whiteblackip":
		if r.Method == http.MethodPost {
			s.create(w, body)
			return
		}
		s.list(w, r, s.rules)
	default:
		if strings.HasPrefix(path, "/policy/fake-policy/whiteblackip/") {
			s.remove(w, r, strings.TrimPrefix(path, "/policy/fake-policy/whiteblackip/"))
			return
		}
		fail(w, 404, "unknown endpoint")
	}
}

func (s *server) list(w http.ResponseWriter, r *http.Request, rows []map[string]any) {
	if r.Method != http.MethodGet {
		fail(w, 405, "method not supported")
		return
	}
	page, ok := integer(r.URL.Query().Get("page"), 1)
	size, valid := integer(r.URL.Query().Get("pagesize"), 20)
	// These bounds keep the local simulator finite; they are not a vendor limit claim.
	if !ok || !valid || page < 1 || page > 10000 || size < 1 || size > 1000 {
		fail(w, 400, "invalid pagination")
		return
	}
	start := min((page-1)*size, len(rows))
	end := min(start+size, len(rows))
	send(w, 200, map[string]any{"total": len(rows), "items": rows[start:end]})
}
func (s *server) create(w http.ResponseWriter, body []byte) {
	var row map[string]any
	if json.Unmarshal(body, &row) != nil || len(row) != 4 {
		fail(w, 400, "invalid rule payload")
		return
	}
	ip, ok := row["addr"].(string)
	name, named := row["name"].(string)
	_, described := row["description"].(string)
	if !ok || ip == "" || !named || name == "" || !described || row["white"] != float64(0) {
		fail(w, 400, "invalid deny rule")
		return
	}
	s.next++
	row["id"] = fmt.Sprintf("fake-created-%d", s.next)
	row["timestamp"] = time.Now().UnixMilli()
	s.rules = append(s.rules, row)
	send(w, 200, map[string]any{"id": row["id"]})
}
func (s *server) remove(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodDelete {
		fail(w, 405, "method not supported")
		return
	}
	for i, row := range s.rules {
		if row["id"] == id {
			s.rules = append(s.rules[:i], s.rules[i+1:]...)
			send(w, 200, map[string]any{"id": id})
			return
		}
	}
	fail(w, 404, "unknown rule")
}

// SC-S19 signing applies to WAF through the same API gateway as CCM and DNS.
func (s *server) authorized(r *http.Request, body []byte) bool {
	date := r.Header.Get("X-Sdk-Date")
	at, err := time.Parse("20060102T150405Z", date)
	if err != nil || time.Since(at) > 15*time.Minute || time.Until(at) > 15*time.Minute {
		return false
	}
	contentType := "application/json"
	if len(body) > 0 {
		contentType += ";charset=utf-8"
	}
	if r.Header.Get("Content-Type") != contentType {
		return false
	}
	headers := "content-type:" + contentType + "\nhost:" + r.Host + "\nx-sdk-date:" + date + "\n"
	uri, query := protocol.HuaweiSigningParts(r.URL)
	canonical := strings.Join([]string{r.Method, uri, query, headers, "content-type;host;x-sdk-date", hash(body)}, "\n")
	mac := hmac.New(sha256.New, []byte(s.credential))
	_, _ = mac.Write([]byte("SDK-HMAC-SHA256\n" + date + "\n" + hash([]byte(canonical))))
	expected := "SDK-HMAC-SHA256 Access=fake-mock-ak, SignedHeaders=content-type;host;x-sdk-date, Signature=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(r.Header.Get("Authorization")))
}
func hash(b []byte) string { v := sha256.Sum256(b); return hex.EncodeToString(v[:]) }
func integer(raw string, fallback int) (int, bool) {
	if raw == "" {
		return fallback, true
	}
	v, err := strconv.Atoi(raw)
	return v, err == nil
}
func fail(w http.ResponseWriter, status int, message string) {
	send(w, status, map[string]any{"message": message})
}
func send(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
