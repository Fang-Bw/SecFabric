// Package c1protocol serves the C1 raw-envelope simulators. Its opaque fixture
// payloads deliberately make no claim about undocumented vendor record fields.
package c1protocol

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

type Route struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	ID     string `json:"id"`
	NoAuth bool   `json:"noauth"`
}

// New accepts only the fixed routes embedded by each vendor mock. The host owns
// listeners and fault injection; no external connection or local file is opened.
func New(raw []byte, algorithm string, seed int64, credential string) http.Handler {
	var routes []Route
	if err := json.Unmarshal(raw, &routes); err != nil {
		panic("invalid embedded C1 route facts")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route, ok := find(routes, r)
		if !ok {
			protocol.Error(w, http.StatusNotFound, "unknown mock endpoint")
			return
		}
		if !route.NoAuth && !authorized(r, algorithm, credential) {
			protocol.Error(w, http.StatusUnauthorized, "mock authentication rejected")
			return
		}
		if r.Method == http.MethodPost && !validJSON(r) {
			protocol.Error(w, http.StatusBadRequest, "expected one bounded JSON body")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"response_code": 0, "data": map[string]any{"c1_fixture": route.ID, "seed": seed}})
	})
}

func find(routes []Route, r *http.Request) (Route, bool) {
	for _, route := range routes {
		path := strings.Split(route.Path, "${input.")[0]
		match := route.Path == r.URL.Path
		if path != route.Path {
			match = strings.HasPrefix(r.URL.Path, path) && len(r.URL.Path) > len(path) && !strings.Contains(strings.TrimPrefix(r.URL.Path, path), "/")
		}
		if route.Method == r.Method && match {
			return route, true
		}
	}
	return Route{}, false
}

func authorized(r *http.Request, algorithm, credential string) bool {
	q := r.URL.Query()
	if algorithm == "" {
		return len(q["apikey"]) == 1 && hmac.Equal([]byte(q.Get("apikey")), []byte(credential))
	}
	if !(protocol.Auth{Style: "apikey-query", Credential: credential}).Authorized(r) || len(q["api_key"]) != 1 || len(q["auth_timestamp"]) != 1 || len(q["sign"]) != 1 {
		return false
	}
	stamp := q.Get("auth_timestamp")
	if n, err := strconv.ParseInt(stamp, 10, 64); err != nil || n < 1 {
		return false
	}
	hash := sha256.New
	if algorithm == "sha1" {
		hash = sha1.New
	}
	mac := hmac.New(hash, []byte(credential))
	_, _ = mac.Write([]byte(credential + stamp))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(q.Get("sign")), []byte(signature))
}

func validJSON(r *http.Request) bool {
	defer r.Body.Close()
	data, err := io.ReadAll(io.LimitReader(r.Body, 64*1024+1))
	return err == nil && len(data) <= 64*1024 && json.Valid(data)
}
