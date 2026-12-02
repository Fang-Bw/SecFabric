package mock

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/cmdb/blueking"
	"net/http"
)

func init() {
	Register(Definition{
		ID: "cmdb/blueking-cmdb-v3", Auth: []string{"X-Bkapi-Authorization"}, Pagination: []string{"body page.start/page.limit (hosts <= 500, business <= 200)"},
		Capabilities: []string{"asset.lookup", "device.health"}, Datasets: []string{"hosts", "businesses"},
		Demo: vendorDemo(map[string]any{"bk_app_code": "fake-blueking-app", "bk_username": "demo-reader", "bk_biz_id": 2, "bk_supplier_account": "0"}, "bk_app_secret"),
	}, func(o Options) http.Handler { return blueking.New(o.Seed, o.Credential) })
}
