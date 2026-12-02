package mock

import "github.com/JimWen/secfabric/internal/mock/vendors/itsm/servicenow"

func init() {
	Register(Definition{ID: "itsm/servicenow-itsm", Demo: vendorDemo(map[string]any{"table": "incident"}, "password"), Auth: []string{"basic"}, Pagination: []string{"sysparm_offset/sysparm_limit with stable ordering"}, Capabilities: []string{"ticket.create", "ticket.comment", "ticket.update", "ticket.close", "ticket.read"}, Datasets: []string{"incident-tickets"}}, vendor(servicenow.New))
}
