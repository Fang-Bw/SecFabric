// Package mockvendor provides an independently authored loopback SIEM simulator.
package mockvendor

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type route struct {
	Method  string `json:"method"`
	Path    string `json:"path"`
	Body    any    `json:"body"`
	Summary bool   `json:"summary"`
	RPC     string `json:"rpc"`
}
type server struct {
	routes     []route
	credential string
}

// New returns a deterministic fixture server. The caller supplies its credential.
func New(seed int64, credential string) http.Handler {
	fixture := strings.ReplaceAll(routeData, "192.0.2.52", fmt.Sprintf("192.0.2.%d", 1+(seed%200+200)%200))
	var routes []route
	if err := json.Unmarshal([]byte(fixture), &routes); err != nil {
		panic("invalid built-in fixture")
	}
	return &server{routes: routes, credential: credential}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		send(w, http.StatusUnauthorized, map[string]any{"error": "authentication required"})
		return
	}
	var body map[string]any
	if r.Body != nil && r.ContentLength != 0 {
		data, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			send(w, 400, map[string]any{"error": "invalid body"})
			return
		}
		if len(data) > 0 && data[0] == '{' {
			if json.Unmarshal(data, &body) != nil {
				send(w, 400, map[string]any{"error": "invalid JSON"})
				return
			}
		}
	}
	for _, item := range s.routes {
		if item.Method != r.Method || item.Path != r.URL.Path || !matches(item, body) {
			continue
		}
		if exhausted(r, body) {
			send(w, 200, emptyPage(item.Body))
			return
		}
		send(w, 200, item.Body)
		return
	}
	send(w, http.StatusNotFound, map[string]any{"error": "unknown fixture route"})
}
func (s *server) authorized(r *http.Request) bool {
	user, password, ok := r.BasicAuth()
	return ok && user == "demo" && password == s.credential
}
func matches(item route, body map[string]any) bool {
	if item.RPC != "" {
		return body["method"] == item.RPC
	}
	if strings.HasPrefix(item.Path, "/wazuh-") {
		size, _ := body["size"].(float64)
		return item.Summary == (size == 0)
	}
	return true
}
func exhausted(r *http.Request, body map[string]any) bool {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	from, _ := body["from"].(float64)
	return page > 1 || offset > 0 || from > 0
}
func emptyPage(value any) any {
	switch body := value.(type) {
	case []any:
		return []any{}
	case map[string]any:
		out := map[string]any{}
		for key, value := range body {
			out[key] = value
		}
		for _, key := range []string{"saved_objects", "data"} {
			if _, ok := out[key].([]any); ok {
				out[key] = []any{}
			}
		}
		if hits, ok := out["hits"].(map[string]any); ok {
			out["hits"] = map[string]any{"hits": []any{}, "total": hits["total"]}
		}
		return out
	default:
		return value
	}
}
func send(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

const routeData = `[{"method":"GET","path":"/_cluster/health","body":{"cluster_name":"fixture-search","status":"green","number_of_nodes":1}},{"method":"GET","path":"/_cat/indices","body":[{"health":"green","status":"open","index":"fixture-events","uuid":"index-52","pri":"1","rep":"0","docs.count":"2","docs.deleted":"0","store.size":"1kb","pri.store.size":"1kb"}]},{"method":"GET","path":"/fixture-events","body":{"fixture-events":{"aliases":{},"mappings":{"properties":{}},"settings":{"index":{"number_of_shards":"1"}}}}},{"method":"POST","path":"/fixture-events/_search","body":{"took":2,"hits":{"total":{"value":1,"relation":"eq"},"hits":[{"_index":"fixture-events","_id":"doc-52","_source":{"message":"synthetic event"}}]}}},{"method":"GET","path":"/_cat/nodes","body":[{"ip":"192.0.2.52","name":"fixture-node","heap.percent":"17","ram.percent":"21","cpu":"9","node.role":"dim","master":"*"}]}]`
