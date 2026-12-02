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
	records    map[string][]map[string]any
}

// New exposes a small stateful GraphQL fixture with non-story inventory addresses.
func New(seed int64, credential string) http.Handler {
	return &server{credential: credential, next: 100 + (seed%1000+1000)%1000, records: map[string][]map[string]any{"indicators": {}, "stixCyberObservables": {
		{"id": "inventory-1", "standard_id": "inventory-1", "entity_type": "IPv4-Addr", "observable_value": "192.0.2.240"},
		{"id": "inventory-2", "standard_id": "inventory-2", "entity_type": "IPv4-Addr", "observable_value": "192.0.2.241"},
	}, "reports": {}}}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+s.credential {
		protocol.Error(w, 401, "invalid bearer token")
		return
	}
	if r.Method != http.MethodPost || r.URL.Path != "/graphql" {
		http.NotFound(w, r)
		return
	}
	query, err := readQuery(w, r)
	if err != nil {
		protocol.Error(w, 400, "invalid GraphQL request")
		return
	}
	call, err := parseCall(query)
	if err != nil {
		protocol.Error(w, 400, "invalid GraphQL call")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value, err := s.execute(call)
	if err != nil {
		protocol.Error(w, 400, "unsupported or invalid GraphQL call")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{call.field: value}})
}
func readQuery(w http.ResponseWriter, r *http.Request) (string, error) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	var body struct {
		Query     string         `json:"query"`
		Variables map[string]any `json:"variables"`
	}
	if err := decoder.Decode(&body); err != nil {
		return "", err
	}
	if decoder.Decode(new(any)) != io.EOF || body.Query == "" || len(body.Variables) > 0 {
		return "", fmt.Errorf("invalid query")
	}
	return body.Query, nil
}
func (s *server) execute(call graphCall) (any, error) {
	if !call.mutation {
		return s.search(call)
	}
	var collection string
	var record map[string]any
	switch call.field {
	case "indicatorAdd":
		collection = "indicators"
		record, _ = call.args["input"].(map[string]any)
		if !required(record, "name", "pattern_type", "pattern") || !nonemptyStrings(record["indicator_types"]) {
			return nil, fmt.Errorf("indicator fields")
		}
	case "reportAdd":
		collection = "reports"
		record, _ = call.args["input"].(map[string]any)
		if !required(record, "name", "published") {
			return nil, fmt.Errorf("report fields")
		}
	case "stixCyberObservableAdd":
		collection = "stixCyberObservables"
		var err error
		record, err = observable(call.args)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown mutation")
	}
	s.next++
	record["id"] = "synthetic-" + strconv.FormatInt(s.next, 10)
	record["standard_id"] = record["id"]
	s.records[collection] = append(s.records[collection], record)
	return record, nil
}
func required(record map[string]any, keys ...string) bool {
	for _, key := range keys {
		if stringValue(record[key]) == "" {
			return false
		}
	}
	return true
}
func stringValue(value any) string { text, _ := value.(string); return text }
func listValue(value any) []any    { items, _ := value.([]any); return items }
func observable(args map[string]any) (map[string]any, error) {
	kind := stringValue(args["type"])
	key := map[string]string{"IPv4-Addr": "IPv4Addr", "IPv6-Addr": "IPv6Addr", "Domain-Name": "DomainName", "Url": "Url", "Email-Addr": "EmailAddress", "File": "File"}[kind]
	if key == "" {
		return nil, fmt.Errorf("observable type")
	}
	fields, _ := args[key].(map[string]any)
	value := stringValue(fields["value"])
	if value == "" && kind == "File" {
		hashes, _ := fields["hashes"].(map[string]any)
		value = hashValue(hashes)
	}
	if value == "" {
		return nil, fmt.Errorf("observable value")
	}
	return map[string]any{"entity_type": kind, "observable_value": value}, nil
}
func (s *server) search(call graphCall) (any, error) {
	records, ok := s.records[call.field]
	if !ok {
		return nil, fmt.Errorf("unknown query")
	}
	count, ok := call.args["first"].(int)
	if !ok || count < 1 || count > 1000 {
		return nil, fmt.Errorf("page size")
	}
	start := 0
	if cursor := stringValue(call.args["after"]); cursor != "" {
		n, err := strconv.Atoi(cursor)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("cursor")
		}
		start = n
	}
	filtered := []map[string]any{}
	for _, record := range records {
		if matches(record, call.args) {
			filtered = append(filtered, record)
		}
	}
	start = min(start, len(filtered))
	end := min(start+count, len(filtered))
	edges := []any{}
	for _, record := range filtered[start:end] {
		edges = append(edges, map[string]any{"node": record})
	}
	return map[string]any{"edges": edges, "pageInfo": map[string]any{"globalCount": len(filtered), "hasNextPage": end < len(filtered)}}, nil
}
func matches(record, args map[string]any) bool {
	needle := strings.ToLower(stringValue(args["search"]))
	if needle != "" && !searchText(record, needle) {
		return false
	}
	for _, value := range listValue(args["filters"]) {
		filter, ok := value.(map[string]any)
		if !ok {
			return false
		}
		if !filterMatches(record, filter) {
			return false
		}
	}
	return true
}
func filterMatches(record, filter map[string]any) bool {
	field := stringValue(filter["key"])
	values := listValue(filter["values"])
	for _, expected := range values {
		if containsString(record[field], stringValue(expected)) {
			return true
		}
	}
	return len(values) == 0
}
func containsString(value any, expected string) bool {
	if expected == "" {
		return false
	}
	if stringValue(value) == expected {
		return true
	}
	for _, actual := range listValue(value) {
		if stringValue(actual) == expected {
			return true
		}
	}
	return false
}
func hashValue(hashes map[string]any) string {
	for _, algorithm := range []string{"MD5", "SHA1", "SHA256"} {
		if value := stringValue(hashes[algorithm]); value != "" {
			return value
		}
	}
	return ""
}

func nonemptyStrings(value any) bool {
	items := listValue(value)
	if len(items) == 0 {
		return false
	}
	for _, item := range items {
		if stringValue(item) == "" {
			return false
		}
	}
	return true
}
func searchText(record map[string]any, needle string) bool {
	for _, key := range []string{"name", "pattern", "description", "observable_value"} {
		if strings.Contains(strings.ToLower(stringValue(record[key])), needle) {
			return true
		}
	}
	return false
}
