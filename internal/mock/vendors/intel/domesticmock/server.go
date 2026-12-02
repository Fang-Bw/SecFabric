// Package domesticmock supplies strict HTTP fixtures for the independently authored B1 adapters.
package domesticmock

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

// Route describes a native endpoint rather than a platform operation.
type Route struct {
	Response      string
	Query         []string
	RequiredQuery []string
	Body          []string
	RequiredBody  []string
}

// New validates native wire contracts before returning synthetic fixture records.
func New(routes map[string]Route, credential, auth string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route, ok := routes[r.Method+" "+r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		body, err := readBody(r)
		if err != nil {
			http.Error(w, "invalid JSON", 400)
			return
		}
		if !authorized(r, body, credential, auth) {
			http.Error(w, "invalid credential", 401)
			return
		}
		if !validQuery(r, route) || !validBody(body, route) || !validLookup(r, body) {
			http.Error(w, "invalid request contract", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, route.Response)
	})
}
func readBody(r *http.Request) (map[string]any, error) {
	if r.Body == nil || r.ContentLength == 0 {
		return map[string]any{}, nil
	}
	var b map[string]any
	err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&b)
	return b, err
}
func authorized(r *http.Request, b map[string]any, credential, auth string) bool {
	if credential == "" {
		return false
	}
	switch auth {
	case "tencent":
		return b["c_appkey"] == credential
	case "hunter":
		return r.URL.Query().Get("api-key") == credential
	case "fofa":
		return r.URL.Query().Get("key") == credential
	default:
		return r.Header.Get(auth) == credential
	}
}
func validQuery(r *http.Request, route Route) bool {
	q := r.URL.Query()
	for key := range q {
		if !slices.Contains(route.Query, key) {
			return false
		}
	}
	for _, key := range route.RequiredQuery {
		if q.Get(key) == "" {
			return false
		}
	}
	for _, key := range []string{"page", "page_size", "size"} {
		if q.Get(key) == "" {
			continue
		}
		n, err := strconv.Atoi(q.Get(key))
		if err != nil || n < 1 {
			return false
		}
	}
	return true
}
func validBody(b map[string]any, route Route) bool {
	for key := range b {
		if !slices.Contains(route.Body, key) {
			return false
		}
	}
	for _, key := range route.RequiredBody {
		if value, ok := b[key]; !ok || value == nil || value == "" {
			return false
		}
	}
	return true
}
func validLookup(r *http.Request, b map[string]any) bool {
	if strings.HasSuffix(r.URL.Path, "/api/v3/ti") {
		if b["c_version"] != "3.0" || b["key"] == "" {
			return false
		}
		action, _ := b["c_action"].(string)
		return slices.Contains([]string{"TiInfo", "FileInfo", "IpIngressInfo"}, action)
	}
	for _, key := range []string{"search", "qbase64"} {
		value := r.URL.Query().Get(key)
		if value == "" {
			continue
		}
		encoding := base64.StdEncoding
		if key == "search" {
			encoding = base64.RawURLEncoding
		}
		data, err := encoding.DecodeString(value)
		if err != nil || len(data) == 0 {
			return false
		}
	}
	return true
}
