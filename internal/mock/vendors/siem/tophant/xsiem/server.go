package mockvendor

import (
	"encoding/json"
	"net/http"
)

func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var body map[string]any
		if r.Method == "POST" || r.Method == "PUT" {
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
				w.WriteHeader(400)
				return
			}
		}
		if r.URL.Path == "/api/platform/mmlogin" && r.Method == "POST" {
			if body["mmToken"] != credential {
				w.WriteHeader(401)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"mmToken": "fake-b3-jwt"}})
			return
		}
		if r.Header.Get("Authorization") != "Bearer fake-b3-jwt" {
			w.WriteHeader(401)
			return
		}
		var data any
		switch r.Method + " " + r.URL.Path {
		case "POST /api/xsiem/connector2/page", "POST /api/xsiem/transform/page":
			page, pok := body["page"].(float64)
			size, sok := body["size"].(float64)
			if !pok || !sok || page < 1 || size < 1 {
				w.WriteHeader(400)
				return
			}
			rows := []any{}
			if page == 1 {
				rows = append(rows, map[string]any{"id": "fixture-connector-1", "name": "fixture-source", "sourceName": "syslog", "flowStatus": "ok", "port": 1514, "updatedTime": "2025-02-01 00:00:00"})
			}
			data = map[string]any{"total": 1, "items": rows}
		case "POST /api/xsiem/alert/query":
			data = []any{}
		case "POST /api/xsiem/alert/aggCount":
			data = map[string]any{"count": 2}
		case "POST /api/xsiem/alert/aggDetail":
			data = map[string]any{"alarmCount": 2}
		case "PUT /api/xsiem/alarm/batchStatus":
			if body["ids"] == nil || body["status"] == nil {
				w.WriteHeader(400)
				return
			}
			data = map[string]any{}
		default:
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": data})
	})
}
