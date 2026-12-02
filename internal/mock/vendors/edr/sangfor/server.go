// Package sangfor provides independent EDR web API fixtures, never browser automation.
package sangfor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// New requires the same opaque credential in the cookie and token query.
func New(seed int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "session="+credential || r.URL.Query().Get("s") != credential {
			http.Error(w, "authentication failed", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		var body map[string]any
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
			http.Error(w, "invalid JSON", 400)
			return
		}
		data, ok := response(r, body, seed, credential)
		if !ok {
			http.Error(w, "invalid request", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": data})
	})
}

func response(r *http.Request, body map[string]any, seed int64, credential string) (any, bool) {
	switch r.URL.Path {
	case "/api/edrgoweb/v1/asset/inventory/classify":
		return []any{map[string]any{"assetGroupName": "SystemInfo", "groups": []any{map[string]any{"assetName": "Os", "count": 51}}}}, body["sceneType"] == "server_and_pc"
	case "/api/edrgoweb/v1/advthreats/querywarninglogs", "/api/edrgoweb/v1/advthreats/queryincidentinfo":
		req, ok := body["req"].(map[string]any)
		if !ok || req["token"] != credential || r.URL.Query().Get("_method") != "get" {
			return nil, false
		}
		return advanced(r.URL.Path, body, seed)
	case "/launch.php":
		return map[string]any{"list": []any{}, "total_items": 0}, r.URL.Query().Get("opr") == body["opr"]
	case "/api/edrgoweb/v1/vulner/list/homepageVulner":
		return map[string]any{}, body["token"] == credential
	}
	return nil, false
}

func advanced(path string, body map[string]any, seed int64) (any, bool) {
	page, pok := body["pageNo"].(float64)
	limit, lok := body["pageLimit"].(float64)
	if !pok || !lok || page < 1 || limit < 1 || limit > 500 {
		return nil, false
	}
	key := "warningLogDatas"
	total := 51
	incident := strings.HasSuffix(path, "queryincidentinfo")
	if incident {
		key = "incidentList"
		total = 1
	}
	rows := []any{}
	for i := int((page - 1) * limit); i < total && i < int(page*limit); i++ {
		rows = append(rows, record(i, seed, incident))
	}
	return map[string]any{key: rows, "totalNum": total}, true
}

func record(i int, seed int64, incident bool) map[string]any {
	host := map[string]any{"agentName": "fixture-host", "agentIp": fmt.Sprintf("192.0.2.%d", 1+uint64(seed)%200)}
	if incident {
		return map[string]any{"agentInfo": host, "incidentInfo": map[string]any{"incidentId": "incident-1", "incidentName": "Fixture incident", "incidentDesc": "Correlated fixture threat", "foundTime": time.Now().Add(-time.Minute).UnixMilli(), "threatLevel": 3}}
	}
	fields := map[string]any{"warningId": fmt.Sprintf("warning-%d", i), "warningName": "Fixture warning", "warningDesc": "Fixture advanced threat", "foundTime": time.Now().Add(-time.Minute).UnixMilli(), "threatLevel": 4}
	if i%2 == 0 {
		host["warningLogs"] = fields
		return host
	}
	for k, v := range fields {
		host[k] = v
	}
	return host
}
