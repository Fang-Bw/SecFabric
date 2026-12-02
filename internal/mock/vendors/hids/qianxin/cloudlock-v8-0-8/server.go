package mockvendor

import (
	"encoding/json"
	"net/http"
)

func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("token") != credential {
			w.WriteHeader(401)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/api/assetSrv/machineController/searchMachineList" {
			http.NotFound(w, r)
			return
		}
		var q struct {
			CurrentPage, MaxResults int
			GroupUUID               string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&q) != nil || q.CurrentPage < 1 || q.MaxResults < 1 || r.Header.Get("menuCode") != "5101" {
			w.WriteHeader(400)
			return
		}
		rows := []any{}
		if q.CurrentPage == 1 {
			rows = append(rows, map[string]any{"id": 71, "machineName": "lab-node-71", "ipv4": "192.0.2.71", "operationSystem": "Linux fixture", "onlineStatus": 1})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "1", "msg": "ok", "data": map[string]any{"total": 1, "list": rows}})
	})
}
