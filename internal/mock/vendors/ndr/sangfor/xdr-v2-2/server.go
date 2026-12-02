// Package xdr22 checks the unsigned UTF-8 signing contract of the pinned 2.2 plugin.
package xdr22

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

func hash(v []byte) string {
	sum := sha256.Sum256(v)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}
func valid(r *http.Request, key string) bool {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return false
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	names := "content-type;sdk-content-type;sdk-host;sign-date"
	parts := strings.Split(r.Header.Get("Authorization"), ", ")
	if len(parts) != 4 || parts[0] != "algorithm=HMAC-SHA256" || !strings.HasPrefix(parts[1], "Access=") || parts[2] != "SignedHeaders="+names || r.Header.Get("sdk-host") != r.Host {
		return false
	}
	var payload []byte
	for _, v := range body {
		if v != ' ' {
			payload = append(payload, v)
		}
	}
	sort.Slice(payload, func(i, j int) bool { return payload[i] < payload[j] })
	path := r.URL.EscapedPath()
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	lines := []string{r.Method, path, r.URL.RawQuery}
	for _, name := range strings.Split(names, ";") {
		lines = append(lines, name+":"+r.Header.Get(name))
	}
	lines = append(lines, names, hash(payload))
	date := r.Header.Get("sign-date")
	if date == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write([]byte("HMAC-SHA256\n" + date + "\n" + hash([]byte(strings.Join(lines, "\n")))))
	return hmac.Equal([]byte(parts[3]), []byte("Signature="+strings.ToUpper(hex.EncodeToString(mac.Sum(nil)))))
}

// New authenticates the transmitted request bytes, including non-ASCII text.
func New(seed int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !valid(r, credential) {
			http.Error(w, "authentication failed", 401)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/xdr/v1/") {
			http.NotFound(w, r)
			return
		}
		data := any(map[string]any{"fixture": true})
		if r.URL.Path == "/api/xdr/v1/alerts/list" {
			var ok bool
			data, ok = alertPage(r, seed)
			if !ok {
				http.Error(w, "invalid alert request", http.StatusBadRequest)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "Success", "data": data})
	})
}

func alertPage(r *http.Request, seed int64) (any, bool) {
	var input struct {
		Start int64 `json:"startTimestamp"`
		End   int64 `json:"endTimestamp"`
		Page  int   `json:"pageNum"`
		Size  int   `json:"pageSize"`
	}
	if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&input) != nil {
		return nil, false
	}
	if input.Page < 1 || input.Page > 250 || input.Size < 1 || input.Size > 500 || input.End <= input.Start {
		return nil, false
	}
	rows := []any{}
	last := time.Now().UTC().Add(-time.Minute).Truncate(time.Second).Add(123 * time.Millisecond)
	if last.Unix() < input.Start || last.Unix() >= input.End {
		return map[string]any{"list": rows}, true
	}
	for i := (input.Page - 1) * input.Size; i < 21 && i < input.Page*input.Size; i++ {
		rows = append(rows, alertRecord(seed, i, last))
	}
	return map[string]any{"list": rows}, true
}

func alertRecord(seed int64, index int, last time.Time) map[string]any {
	firstValue, lastValue := last.Add(-time.Minute).Unix(), last.Unix()
	if index%2 == 1 {
		firstValue, lastValue = last.Add(-time.Minute).UnixMilli(), last.UnixMilli()
	}
	return map[string]any{
		"uuId": fmt.Sprintf("fake-alert-%d", index), "name": "Fixture XDR alert",
		"hostIp": fmt.Sprintf("192.0.2.%d", 1+uint64(seed)%200), "srcIp": "198.51.100.10",
		"riskLevel": 1, "severity": 87, "riskTag": []string{"fixture-threat"},
		"firstTimestamp": firstValue, "lastTimestamp": lastValue,
	}
}
