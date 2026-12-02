package qingteng

import (
	_ "embed"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// These synthetic records were authored for secfabric from field/type facts.
// They contain no vendor example records or device data.
//
//go:embed fixtures/v34.json
var wanxiangFixtures []byte

func serveV34(w http.ResponseWriter, r *http.Request, body record, isolated map[string]record) {
	if r.Method == http.MethodGet && serveWanxiangRead(w, r, isolated) {
		return
	}
	create := r.Method == http.MethodPost && r.URL.Path == "/external/api/ms-srv/api/segmentation/create"
	remove := r.Method == http.MethodDelete && r.URL.Path == "/external/api/ms-srv/api/segmentation/realDel"
	if !create && !remove {
		send(w, 404, record{"success": false})
		return
	}
	ids, ok := body["agentIds"].([]any)
	if !ok || len(ids) != 1 || ids[0] != "agent-neutral-01" {
		send(w, 400, record{"success": false})
		return
	}
	if create {
		if !strings.Contains("|in|out|all|", "|"+scalar(body["direction"])+"|") {
			send(w, 400, record{"success": false})
			return
		}
		isolated["agent-neutral-01"] = record{"id": "isolation-neutral-01", "agentId": "agent-neutral-01", "displayIp": "192.0.2.41", "hostname": "lab-node-01", "direction": body["direction"], "ipList": body["ipList"], "portList": body["portList"], "remark": body["remark"], "status": 2, "updatedTime": time.Now().Unix(), "operation": "micro_segmentation_add"}
	} else {
		delete(isolated, "agent-neutral-01")
	}
	send(w, 200, record{"success": true, "errorCode": 0, "errorDesc": nil})
}
func serveWanxiangRead(w http.ResponseWriter, r *http.Request, isolated map[string]record) bool {
	rows := []any{}
	if r.URL.Path == "/external/api/ms-srv/api/segmentation/list" {
		for _, key := range slices.Sorted(maps.Keys(isolated)) {
			row := isolated[key]
			if wanxiangMatches(row, r) {
				rows = append(rows, row)
			}
		}
		sendWanxiangPage(w, r, rows)
		return true
	}
	var fixtures map[string]record
	if json.Unmarshal(wanxiangFixtures, &fixtures) != nil {
		send(w, 500, record{"success": false})
		return true
	}
	row, ok := fixtures[r.URL.Path]
	if !ok {
		return false
	}
	if strings.Contains(r.URL.Path, "/checkResult/") && r.URL.Query().Get("jobId") != "job-neutral-01" {
		sendWanxiangPage(w, r, rows)
		return true
	}
	for _, key := range []string{"loginTime", "modifyTime", "createTime", "time", "updatedTime", "logTime"} {
		if _, ok := row[key]; ok {
			row[key] = time.Now().UnixMilli()
		}
	}
	if wanxiangMatches(row, r) {
		rows = append(rows, row)
	}
	sendWanxiangPage(w, r, rows)
	return true
}
func wanxiangMatches(row record, r *http.Request) bool {
	for key, field := range map[string]string{"ip": "displayIp", "hostname": "hostname", "agentId": "agentId"} {
		want := r.URL.Query().Get(key)
		if want != "" && !strings.Contains(scalar(row[field]), want) {
			return false
		}
	}
	return true
}
func sendWanxiangPage(w http.ResponseWriter, r *http.Request, rows []any) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size == 0 {
		size = 50
	}
	if page < 0 || size < 1 || size > 500 {
		send(w, 400, record{"success": false})
		return
	}
	total := len(rows)
	start := page * size
	if start >= total {
		rows = []any{}
	} else {
		end := start + size
		if end > total {
			end = total
		}
		rows = rows[start:end]
	}
	send(w, 200, record{"rows": rows, "total": total})
}
