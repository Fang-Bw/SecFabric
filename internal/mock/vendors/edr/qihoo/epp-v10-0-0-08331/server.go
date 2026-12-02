package mockvendor

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Cookie") != credential {
			w.WriteHeader(401)
			return
		}
		if r.Method != "GET" || r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
			w.WriteHeader(400)
			return
		}
		host := map[string]any{"id": "fixture-host-81", "hostname": "fixture-endpoint", "ip": "192.0.2.81", "status": "online"}
		var data any
		switch r.URL.Path {
		case "/api/v2/terminal/list", "/alarmcenter/getloglist":
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			size, _ := strconv.Atoi(r.URL.Query().Get("rows"))
			if page < 1 || size < 1 {
				w.WriteHeader(400)
				return
			}
			rows := []any{}
			if page == 1 && r.URL.Path == "/api/v2/terminal/list" {
				rows = append(rows, host)
			}
			if page == 1 && r.URL.Path == "/alarmcenter/getloglist" {
				rows = append(rows, map[string]any{"id": "fixture-alarm-81", "title": "Synthetic detection", "terminal_ip": "192.0.2.81", "created_time": "2026-10-07 10:00:00", "status": "new"})
			}
			data = map[string]any{"total": 1, "list": rows}
		case "/api/v2/terminal/detail":
			if r.URL.Query().Get("id") != "fixture-host-81" {
				w.WriteHeader(404)
				return
			}
			data = host
		case "/api/v2/terminal/hardware":
			if r.URL.Query().Get("id") != "fixture-host-81" {
				w.WriteHeader(404)
				return
			}
			data = map[string]any{"cpu_model": "fixture-cpu"}
		case "/daping/general/info", "/daping/Virus/info", "/daping/Leakfix/info":
			data = map[string]any{}
		default:
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"errno": 0, "data": data})
	})
}
