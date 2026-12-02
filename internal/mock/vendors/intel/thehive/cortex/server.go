package mockvendor

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

type server struct {
	mu         sync.Mutex
	credential string
	next       int64
	jobs       []map[string]any
}

// New has one synthetic analyzer and two completed inventory jobs.
func New(seed int64, credential string) http.Handler {
	return &server{credential: credential, next: 100 + (seed%1000+1000)%1000, jobs: []map[string]any{
		{"id": "inventory-1", "status": "Success", "data": "inventory-one.example", "dataType": "domain", "analyzerId": "synthetic-analyzer", "createdAt": int64(1791331200000)},
		{"id": "inventory-2", "status": "Success", "data": "inventory-two.example", "dataType": "domain", "analyzerId": "synthetic-analyzer", "createdAt": int64(1791331200000)},
	}}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+s.credential {
		protocol.Error(w, 401, "invalid bearer token")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	body, status := s.route(w, r)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
func (s *server) route(w http.ResponseWriter, r *http.Request) (any, int) {
	if r.Method == http.MethodGet && r.URL.Path == "/api/analyzer" {
		return analyzers(""), 200
	}
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/analyzer/type/") {
		return analyzers(strings.TrimPrefix(r.URL.Path, "/api/analyzer/type/")), 200
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/job" {
		return s.list(r)
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if r.Method == http.MethodPost && len(parts) == 4 && parts[0] == "api" && parts[1] == "analyzer" && parts[3] == "run" {
		return s.analyze(w, r, parts[2])
	}
	if r.Method != http.MethodGet || len(parts) < 3 || parts[0] != "api" || parts[1] != "job" {
		return failure("unknown route"), 404
	}
	if len(parts) == 3 {
		return s.find(parts[2], false)
	}
	if len(parts) == 4 && parts[3] == "report" {
		return s.find(parts[2], true)
	}
	return failure("unknown route"), 404
}
func failure(message string) map[string]any { return map[string]any{"message": message} }
func (s *server) analyze(w http.ResponseWriter, r *http.Request, id string) (any, int) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	var input map[string]any
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || stringValue(input["data"]) == "" || stringValue(input["dataType"]) == "" {
		return failure("invalid observable"), 400
	}
	if id != "synthetic-analyzer" {
		return failure("analyzer not found"), 404
	}
	switch input["dataType"] {
	case "domain", "ip", "url", "hash":
	default:
		return failure("unsupported observable type"), 400
	}
	s.next++
	job := map[string]any{"id": "synthetic-job-" + strconv.FormatInt(s.next, 10), "status": "Success", "data": input["data"], "dataType": input["dataType"], "analyzerId": id, "createdAt": int64(1791331200000)}
	s.jobs = append(s.jobs, job)
	return job, 200
}
func stringValue(value any) string { text, _ := value.(string); return text }
func (s *server) find(id string, report bool) (any, int) {
	for _, job := range s.jobs {
		if job["id"] == id {
			return jobOutput(job, report), 200
		}
	}
	return failure("job not found"), 404
}
func jobOutput(job map[string]any, report bool) map[string]any {
	output := map[string]any{}
	for key, value := range job {
		output[key] = value
	}
	if report {
		output["report"] = map[string]any{"success": true, "summary": map[string]any{}, "full": map[string]any{}, "artifacts": []any{}}
	}
	return output
}
func (s *server) list(r *http.Request) (any, int) {
	out := []any{}
	query := r.URL.Query()
	for _, job := range s.jobs {
		if matches(job, query.Get("dataFilter"), query.Get("dataTypeFilter"), query.Get("analyzerFilter")) {
			out = append(out, job)
		}
	}
	start, end, err := bounds(query.Get("range"), len(out))
	if err != nil {
		return failure("invalid range"), 400
	}
	return out[start:end], 200
}
func matches(job map[string]any, data, kind, analyzer string) bool {
	return (data == "" || job["data"] == data) && (kind == "" || job["dataType"] == kind) && (analyzer == "" || job["analyzerId"] == analyzer)
}
func bounds(value string, total int) (int, int, error) {
	if value == "" || value == "all" {
		return 0, total, nil
	}
	parts := strings.Split(value, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("range")
	}
	start, e1 := strconv.Atoi(parts[0])
	end, e2 := strconv.Atoi(parts[1])
	if e1 != nil || e2 != nil || start < 0 || end < start || end > 1000000 {
		return 0, 0, fmt.Errorf("range")
	}
	return min(start, total), min(end+1, total), nil
}

func analyzers(kind string) []any {
	switch kind {
	case "", "domain", "ip", "url", "hash":
	default:
		return []any{}
	}
	return []any{map[string]any{"id": "synthetic-analyzer", "name": "Synthetic analyzer", "dataTypeList": []string{"domain", "ip", "url", "hash"}}}
}
