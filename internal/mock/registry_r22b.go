package mock

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/glpi"
	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/itop"
	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/zentao"
)

func init() {
	Register(Definition{ID: "itsm/zentao-v1", Demo: vendorDemo(map[string]any{"account": "demo", "product_id": 1, "resource": "bugs", "issue_type": "security", "module_id": 0, "severity": 3, "resolved_build": "trunk"}, "password"), Auth: []string{"Token session"}, Pagination: []string{"page/limit"}, Capabilities: []string{"ticket.create", "ticket.update", "ticket.close", "ticket.read"}, Datasets: []string{"incident-tickets"}}, vendor(zentao.New))
	Register(Definition{ID: "itsm/glpi-v11", Demo: vendorDemo(map[string]any{"client_id": "fake-glpi-client", "entity": "0", "profile": "4"}, "password", "client_secret"), Auth: []string{"OAuth 2.0 password grant"}, Pagination: []string{"start/limit"}, Capabilities: []string{"ticket.create", "ticket.comment", "ticket.update", "ticket.close", "ticket.read"}, Datasets: []string{"incident-tickets"}}, vendor(glpi.New))
	Register(Definition{ID: "itsm/itop-itsm-v3", Demo: vendorDemo(map[string]any{"auth_mode": "password", "ticket_class": "UserRequest", "organization_id": "1", "caller_id": "1", "service_id": "1"}, "password"), Auth: []string{"form auth_user/auth_pwd", "Auth-Token"}, Pagination: []string{"REST 1.3 bounded full response"}, Capabilities: []string{"ticket.create", "ticket.comment", "ticket.update", "ticket.close", "ticket.read"}, Datasets: []string{"incident-tickets"}}, vendor(itop.New))
}
