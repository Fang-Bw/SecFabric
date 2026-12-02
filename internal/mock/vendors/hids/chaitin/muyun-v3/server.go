// Package mockvendor simulates the reviewed Muyun JSON-RPC request contract.
// Resource values are synthetic; they are not evidence for normalized datasets.
package mockvendor

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/JimWen/secfabric/internal/mock/protocol"
)

func New(seed int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("API-Token")
		if err != nil || credential == "" || cookie.Value != credential {
			protocol.Error(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/rpc" {
			protocol.Error(w, http.StatusNotFound, "unsupported mock route")
			return
		}
		var call struct {
			JSONRPC string         `json:"jsonrpc"`
			ID      any            `json:"id"`
			Method  string         `json:"method"`
			Params  map[string]any `json:"params"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&call) != nil || call.JSONRPC != "2.0" || call.ID == nil || call.Params == nil {
			protocol.Error(w, http.StatusBadRequest, "invalid JSON-RPC request")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		response := map[string]any{"jsonrpc": "2.0", "id": call.ID}
		switch call.Method {
		case "CloudwalkerSettingService.GetProductInfo":
			response["result"] = map[string]any{"product": "Muyun synthetic", "version": "mock-v3"}
		case "HostAssetService.GetHostAssetList":
			response["result"] = map[string]any{"list": []any{
				map[string]any{"id": fmt.Sprintf("synthetic-host-%d-1", seed), "name": "synthetic-host-one"},
				map[string]any{"id": fmt.Sprintf("synthetic-host-%d-2", seed), "name": "synthetic-host-two"},
			}, "total": 2}
		default:
			response["error"] = map[string]any{"code": -32601, "message": "unsupported mock method"}
		}
		_ = json.NewEncoder(w).Encode(response)
	})
}
