package mockvendor

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/intel/domesticmock"
	"net/http"
)

var routes = map[string]domesticmock.Route{
	"POST /api/v3/ti": {Response: "{\"return_code\":0,\"return_msg\":\"ok\",\"result\":\"black\"}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"c_version", "c_action", "c_appkey", "key", "type", "option", "c_lang"}, RequiredBody: []string{"key", "c_version", "c_action", "c_appkey"}},
}

// New exposes only independently verified native routes. No incident-story data are preloaded.
func New(seed int64, credential string) http.Handler {
	return domesticmock.New(routes, credential, "tencent")
}
