package mockvendor

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/intel/domesticmock"
	"net/http"
)

var routes = map[string]domesticmock.Route{
	"GET /search/all":   {Response: "{\"error\":false,\"size\":1,\"page\":1,\"results\":[[\"https://evidence.example\",\"192.0.2.71\",\"443\",\"https\"]]}", Query: []string{"key", "email", "qbase64", "page", "size", "fields", "full"}, RequiredQuery: []string{"key", "email", "qbase64"}, Body: []string{}, RequiredBody: []string{}},
	"GET /info/my":      {Response: "{\"error\":false,\"username\":\"synthetic-user\"}", Query: []string{"key", "email"}, RequiredQuery: []string{"key", "email"}, Body: []string{}, RequiredBody: []string{}},
	"GET /search/stats": {Response: "{\"error\":false,\"distinct\":{\"port\":1}}", Query: []string{"key", "email", "qbase64", "fields"}, RequiredQuery: []string{"key", "email", "qbase64"}, Body: []string{}, RequiredBody: []string{}},
}

// New exposes only independently verified native routes. No incident-story data are preloaded.
func New(seed int64, credential string) http.Handler {
	return domesticmock.New(routes, credential, "fofa")
}
