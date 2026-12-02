package mockvendor

import (
	"encoding/json"
	"fmt"
	sangformock "github.com/JimWen/secfabric/internal/mock/vendors/ndr/sangfor"
	"net/http"
	"strconv"
	"strings"
)

// New serves independently authored, deterministic protocol data on the caller's listener.
func New(seed int64, credential string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /apps/asset/api/v2/asset/assets", respond("{\"items\":[{\"ip\":\"192.0.2.41\",\"name\":\"fixture-node\",\"os\":\"FixtureOS\"}],\"total\":1}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/assets/{assetId}", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("POST /apps/asset/api/v2/asset/assets/{assetId}", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/branch/get_branch", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/group/get_group", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/on_asset_statistics", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/get_asset_card", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/get_exposure", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/device/branch/dev", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/device/branch/devstats", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/get_open_service_count", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/get_os_total_by_group", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/get_inc_asset_count", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/get_active_asset", respond("{\"items\":[{\"ip\":\"192.0.2.41\",\"name\":\"fixture-node\",\"os\":\"FixtureOS\"}],\"total\":1}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/get_device_class_count", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/get_asset_attributes", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/assets", respond("{\"items\":[{\"ip\":\"192.0.2.41\",\"name\":\"fixture-node\",\"os\":\"FixtureOS\"}],\"total\":1}", seed))
	mux.HandleFunc("GET /apps/asset/api/assets/{aid}", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /apps/asset/api/v2/asset/get_adapter_by_ip", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v2/asset/assets", respond("{\"items\":[{\"ip\":\"192.0.2.41\",\"name\":\"fixture-node\",\"os\":\"FixtureOS\"}],\"total\":1}", seed))
	mux.HandleFunc("GET /api/xdr/v2/asset/assets/{assetId}", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incident/incidents", respond("{\"items\":[{\"name\":\"Fixture detection\",\"detectTime\":\"2026-10-07T00:00:00Z\",\"sourceIp\":\"192.0.2.41\",\"targetIp\":\"198.51.100.8\",\"description\":\"Fixture observation\"}],\"total\":1}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incident/alerts", respond("{\"items\":[{\"name\":\"Fixture detection\",\"detectTime\":\"2026-10-07T00:00:00Z\",\"sourceIp\":\"192.0.2.41\",\"targetIp\":\"198.51.100.8\",\"description\":\"Fixture observation\"}],\"total\":1}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incident/analysis/analysisField/{uuid}", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incident/analysis/analysisDetail", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incident/analysis/eSide/analysisDetail", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incident/analysis/getAnalysisListByAlertId", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incident/{uuid}/disposalStatistics", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incident/{uuid}/disposalTabs", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incident/{uuid}/disposalAdvices", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/report/incident/analysis", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("POST /api/xdr/v1/linkage/action/banip", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/linkage/action/isolatehost", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/linkage/action/disposefile", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/linkage/action/untrustfile", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/linkage/action/task", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("GET /api/xdr/v1/linkage/action/task/status", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/linkage/action/{taskId}", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/linkage/disposefile/status", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("POST /api/xdr/v1/linkage/action/unblockips", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/linkage/action/unisolatehost", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/linkage/action/unisolatefile", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/incidents/{uuid}/oneclickdispose/task", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incidents/{uuid}/oneclickdispose/entities", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incidents/{uuid}/incidentLinkageDevice", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("POST /api/xdr/v1/incidents/action/unblockEntity", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("GET /api/xdr/v1/incident/pollTask", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("POST /api/xdr/v1/wechat/event", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("GET /api/xdr/v1/asm/risk/detail/common", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/asm/risk/detail/base", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /order/v1/openapi/risk/list", respond("{\"items\":[{\"name\":\"Fixture vulnerability\",\"cveId\":\"CVE-2026-0001\",\"description\":\"Fixture finding\",\"status\":\"open\",\"detectTime\":\"2026-10-07T00:00:00Z\"}],\"total\":1}", seed))
	mux.HandleFunc("GET /order/v1/openapi/risk/detail/proof", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /order/v1/openapi/risk/detail/common", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /order/v1/openapi/risk/detail/base", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /order/v1/outer/risky_assets/aggregation", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /order/v1/outer/risky_assets", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /order/v1/outer/risky_assets/loopholes", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /order/v1/openapi/risk/risk_by_person", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /order/v1/outer/vul_manage/risk/overview", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /order/v1/outer/vul_manage/vul_asset_overview", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/vulnerability/asset/top5", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/customized/soar/dictionary", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/customized/soar/detail", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("POST /api/xdr/oauth2/token", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("GET /api/xdr/oauth2/profile", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("POST /api/xdr/v1/oauth2/client", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("GET /api/xdr/v1/oauth2/client/list", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/oauth2/client/{clientId}", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/oauth2/client", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("POST /api/xdr/v1/oauth2/client/{clientId}", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("DELETE /api/xdr/v1/oauth2/client/{clientId}", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/oauth2/client/secret/{clientId}", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("DELETE /api/xdr/v1/oauth2/client/secret/{clientId}", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/incident/xth", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/incident/xthreport", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("POST /api/xdr/v1/incident/xthconfirm", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	mux.HandleFunc("GET /api/xdr/v1/authsrv/orderinfos", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("GET /api/xdr/v1/productinfo", respond("{\"total\":0,\"items\":[]}", seed))
	mux.HandleFunc("POST /api/xdr/v1/incidents/{uuid}/oneclickdispose/iconChange", respond("{\"success\":true,\"taskId\":\"fixture-task\"}", seed))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := sangformock.VerifyXDR(r, credential, false); !ok {
			http.Error(w, "authentication failed", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func respond(fixture string, seed int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Fixture identities are seed-derived and do not reserve integration-story targets.
		payload := fixture
		ip := fmt.Sprintf("192.0.2.%d", 1+(uint64(seed)%200))
		for _, old := range []string{"192.0.2.41", "192.0.2.72", "198.51.100.8"} {
			payload = strings.ReplaceAll(payload, old, ip)
		}
		var body map[string]any
		if err := json.Unmarshal([]byte(payload), &body); err != nil {
			http.Error(w, "invalid fixture", 500)
			return
		}
		if page, _ := strconv.Atoi(r.URL.Query().Get("page")); page > 1 {
			if _, ok := body["items"]; ok {
				body["items"] = []any{}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}
}
