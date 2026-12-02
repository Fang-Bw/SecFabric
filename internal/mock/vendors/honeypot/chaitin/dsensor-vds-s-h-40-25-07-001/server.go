package mockvendor

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/intel/domesticmock"
	"net/http"
)

var routes = map[string]domesticmock.Route{
	"POST /api/agent/list":                {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{}, RequiredBody: []string{}},
	"POST /api/agent/detail":              {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"sn"}, RequiredBody: []string{"sn"}},
	"POST /api/agent/delete":              {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"sns"}, RequiredBody: []string{"sns"}},
	"POST /api/agent/version_update":      {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"sns"}, RequiredBody: []string{"sns"}},
	"POST /api/agent/change_type":         {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"sns", "mode", "business_group", "name", "ping", "arp"}, RequiredBody: []string{"sns"}},
	"POST /api/agent/clear_service":       {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"sns"}, RequiredBody: []string{"sns"}},
	"POST /api/agent/portmap/update":      {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"port_maps"}, RequiredBody: []string{}},
	"POST /api/agent/portmap/scan/update": {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"port_maps"}, RequiredBody: []string{}},
	"POST /api/event/list":                {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{}, RequiredBody: []string{}},
	"POST /api/event/detail":              {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"connection_id"}, RequiredBody: []string{"connection_id"}},
	"POST /api/event/scanner/list":        {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{}, RequiredBody: []string{}},
	"POST /api/event/scanner/detail":      {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"id", "enable_preview"}, RequiredBody: []string{}},
	"POST /api/event/v1/list_portrait":    {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{}, RequiredBody: []string{}},
	"POST /api/event/event_alarm/list":    {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"status", "id_order", "last_alarm_time_order", "risk_level_order", "status_order"}, RequiredBody: []string{}},
	"POST /api/audit/list/":               {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{}, RequiredBody: []string{}},
	"POST /api/meta/cpumem_stat":          {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{}, RequiredBody: []string{}},
	"POST /api/meta/disk_stat":            {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{}, RequiredBody: []string{}},
	"POST /api/account/manage/user/list":  {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{}, RequiredBody: []string{}},
	"GET /api/honey/net/list":             {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{}, RequiredBody: []string{}},
	"POST /api/honey/net/create":          {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"display_name", "name"}, RequiredBody: []string{}},
	"POST /api/honey/pot/list":            {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{}, RequiredBody: []string{}},
	"POST /api/honey/pot/create":          {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"nid", "display_name", "image", "image_id", "preset", "node"}, RequiredBody: []string{}},
	"DELETE /api/honey/pot/delete":        {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{"cid"}, RequiredQuery: []string{"cid"}, Body: []string{}, RequiredBody: []string{}},
	"POST /api/honey/pot/reset":           {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"cid", "preset"}, RequiredBody: []string{"cid"}},
	"POST /api/honey/pot/upgrade":         {Response: "{\"msg\":\"ok\",\"data\":{}}", Query: []string{}, RequiredQuery: []string{}, Body: []string{"cids"}, RequiredBody: []string{}},
}

// New exposes only independently verified native routes. No incident-story data are preloaded.
func New(seed int64, credential string) http.Handler {
	return domesticmock.New(routes, credential, "API-Token")
}
