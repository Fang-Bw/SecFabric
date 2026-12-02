package mock

import "github.com/JimWen/secfabric/internal/mock/vendors/itsm/blueking"

func init() {
	Register(Definition{ID: "itsm/blueking-itsm", Demo: vendorDemo(map[string]any{"bk_app_code": "fake-blueking-app", "bk_username": "demo", "service_id": 7, "description_key": "description", "priority_key": "priority", "assets_key": "assets"}, "bk_app_secret"), Auth: []string{"X-Bkapi-Authorization"}, Pagination: []string{"page/page_size"}, Capabilities: []string{"ticket.create", "ticket.read"}, Datasets: []string{"incident-tickets"}}, vendor(blueking.New))
}
