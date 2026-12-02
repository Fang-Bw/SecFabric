package mockvendor

import (
	"encoding/base64"
	"io"
	"net/http"
	"slices"
	"strconv"

	"github.com/JimWen/secfabric/internal/mock/vendors/intel/domesticmock"
)

var routes = map[string]domesticmock.Route{
	"GET /userInfo": {Response: "{\"code\":200,\"message\":\"ok\",\"data\":{\"username\":\"synthetic-user\",\"rest_quota\":\"20\"}}", Query: []string{"api-key"}, RequiredQuery: []string{"api-key"}, Body: []string{}, RequiredBody: []string{}},
	"GET /search":   {Response: "{\"code\":200,\"message\":\"ok\",\"data\":{\"arr\":[{\"ip\":\"192.0.2.71\",\"domain\":\"evidence.example\",\"port\":443,\"web_title\":\"Fixture service\"}],\"total\":1}}", Query: []string{"api-key", "search", "page", "page_size", "is_web", "start_time", "end_time", "status_code", "fields"}, RequiredQuery: []string{"api-key", "search"}, Body: []string{}, RequiredBody: []string{}},
}

// New exposes only independently verified native routes. No incident-story data are preloaded.
func New(seed int64, credential string) http.Handler {
	reads := domesticmock.New(routes, credential, "hunter")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && r.URL.Path == "/search/batch" {
			batchSearch(w, r, credential)
			return
		}
		reads.ServeHTTP(w, r)
	})
}

// batchSearch accepts only the form branch; file uploads are deliberately absent.
func batchSearch(w http.ResponseWriter, r *http.Request, credential string) {
	if credential == "" || r.URL.Query().Get("api-key") != credential {
		http.Error(w, "invalid credential", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" || r.ParseForm() != nil || !validBatchForm(r) {
		http.Error(w, "invalid form contract", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, `{"code":200,"message":"ok","data":{"task_id":17}}`)
}

func validBatchForm(r *http.Request) bool {
	if len(r.URL.Query()) != 1 {
		return false
	}
	for key, values := range r.PostForm {
		if len(values) != 1 || !slices.Contains([]string{"search", "end_time", "is_web", "status_code", "fields", "search_type", "assets_limit"}, key) {
			return false
		}
	}
	query, err := base64.RawURLEncoding.DecodeString(r.PostForm.Get("search"))
	if err != nil || len(query) == 0 {
		return false
	}
	if limit := r.PostForm.Get("assets_limit"); limit != "" {
		n, err := strconv.Atoi(limit)
		if err != nil || n < 1 {
			return false
		}
	}
	return true
}
