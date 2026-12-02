// Package mockvendor provides an independently authored Tencent CSIP protocol fixture.
// Source facts: octobus@fe5f59b:services/tencent__csip. No vendor implementation is included.
package mockvendor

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
	"time"
)

type server struct {
	seed       int64
	credential string
}

// New returns a deterministic fixture handler. The caller owns its listener.
func New(seed int64, credential string) http.Handler {
	return &server{seed: seed, credential: credential}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/" || r.URL.RawQuery != "" {
		fail(w, 404, "InvalidAction")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		fail(w, 400, "InvalidParameter")
		return
	}
	if !s.authorized(r, body) {
		fail(w, 401, "AuthFailure")
		return
	}
	var payload map[string]any
	if json.Unmarshal(body, &payload) != nil || payload == nil {
		fail(w, 400, "InvalidParameter")
		return
	}
	action := r.Header.Get("X-TC-Action")
	if !actions[action] {
		fail(w, 400, "InvalidAction")
		return
	}
	result := map[string]any{"RequestId": fmt.Sprintf("fake-request-%d", s.seed)}
	switch action {
	case "DescribeCVMAssets":
		rows, total, ok := s.assets(payload)
		if !ok {
			fail(w, 400, "InvalidParameter")
			return
		}
		result["Data"], result["TotalCount"] = rows, total
	case "DescribeCSIPRiskStatistics":
		result["Data"] = statistics()
	}
	send(w, 200, result)
}

func (s *server) assets(payload map[string]any) ([]map[string]any, int, bool) {
	filter, ok := payload["Filter"].(map[string]any)
	if _, exists := payload["Filter"]; exists && !ok {
		return nil, 0, false
	}
	offset, validOffset := number(filter, "Offset", 0)
	limit, validLimit := number(filter, "Limit", 100)
	if !validOffset || !validLimit || offset < 0 || limit < 1 || limit > 1000 {
		return nil, 0, false
	}
	const total = 205
	end := min(offset+limit, total)
	rows := make([]map[string]any, 0, max(end-offset, 0))
	for index := offset; index < end; index++ {
		rows = append(rows, map[string]any{"AssetId": fmt.Sprintf("fake-instance-%d-%d", s.seed, index+1)})
	}
	return rows, total, true
}

func number(m map[string]any, key string, fallback int) (int, bool) {
	value, exists := m[key]
	if !exists {
		return fallback, true
	}
	n, ok := value.(float64)
	if !ok || n < 0 || n > 1000000 || n != float64(int(n)) {
		return 0, false
	}
	return int(n), true
}

func statistics() map[string]any {
	result := map[string]any{"LastScanTime": ""}
	for _, prefix := range []string{"CFG", "HostBaseLineRisk", "PodBaseLineRisk", "Port", "Server", "VUL", "WeakPassword", "Website"} {
		result[prefix+"Total"], result[prefix+"HighLevel"] = 0, 0
	}
	result["VULTotal"], result["VULHighLevel"] = 3, 1
	return result
}

func (s *server) authorized(r *http.Request, body []byte) bool {
	if r.Header.Get("Content-Type") != "application/json; charset=utf-8" || r.Header.Get("X-TC-Version") != "2022-11-21" {
		return false
	}
	seconds, err := strconv.ParseInt(r.Header.Get("X-TC-Timestamp"), 10, 64)
	if err != nil {
		return false
	}
	at := time.Unix(seconds, 0)
	if time.Since(at) > 15*time.Minute || time.Until(at) > 15*time.Minute {
		return false
	}
	date := at.UTC().Format("2006-01-02")
	scope := date + "/csip/tc3_request"
	canonical := strings.Join([]string{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, "content-type:" + r.Header.Get("Content-Type") + "\nhost:" + r.Host + "\n", "content-type;host", digest(body)}, "\n")
	message := strings.Join([]string{"TC3-HMAC-SHA256", strconv.FormatInt(seconds, 10), scope, digest([]byte(canonical))}, "\n")
	key := mac([]byte("TC3"+s.credential), date)
	key = mac(key, "csip")
	key = mac(key, "tc3_request")
	expected := "TC3-HMAC-SHA256 Credential=fake-mock-ak/" + scope + ", SignedHeaders=content-type;host, Signature=" + hex.EncodeToString(mac(key, message))
	return hmac.Equal([]byte(expected), []byte(r.Header.Get("Authorization")))
}
func mac(key []byte, text string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(text))
	return h.Sum(nil)
}
func digest(body []byte) string { v := sha256.Sum256(body); return hex.EncodeToString(v[:]) }
func fail(w http.ResponseWriter, status int, code string) {
	send(w, status, map[string]any{"Error": map[string]any{"Code": code, "Message": "CSIP fixture rejected request"}})
}
func send(w http.ResponseWriter, status int, response map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"Response": response})
}
