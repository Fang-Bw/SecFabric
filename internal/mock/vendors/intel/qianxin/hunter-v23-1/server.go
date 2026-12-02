package mockvendor

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/intel/domesticmock"
	"net/http"
)

var routes = map[string]domesticmock.Route{
	"GET /openApi/search": {Response: "{\"code\":200,\"message\":\"ok\",\"data\":{\"arr\":[{\"ip\":\"192.0.2.71\",\"domain\":\"evidence.example\",\"port\":443,\"web_title\":\"Fixture service\"}],\"total\":1}}", Query: []string{"api-key", "search", "page", "page_size", "is_web", "start_time", "end_time", "status_code", "fields"}, RequiredQuery: []string{"api-key", "search"}, Body: []string{}, RequiredBody: []string{}},
}

// New exposes only independently verified native routes. No incident-story data are preloaded.
func New(seed int64, credential string) http.Handler {
	return domesticmock.New(routes, credential, "hunter")
}
