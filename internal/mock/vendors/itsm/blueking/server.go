// Package blueking simulates the documented classic ITSM gateway protocol.
// Records and business rules are original synthetic fixtures, never live data.
package blueking

import (
	"encoding/json"
	"fmt"
	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/ticketpage"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type handler struct {
	mu         sync.Mutex
	credential string
	tickets    map[string]map[string]any
	logs       map[string][]ticketpage.Entry
	next       int
}
type field struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type request struct {
	ServiceID int     `json:"service_id"`
	Creator   string  `json:"creator"`
	Fields    []field `json:"fields"`
	SN        string  `json:"sn"`
	Operator  string  `json:"operator"`
	Action    string  `json:"action_type"`
	Message   string  `json:"action_message"`
	Page      int     `json:"page"`
	Size      int     `json:"page_size"`
}

func New(_ int64, credential string) http.Handler {
	h := &handler{credential: credential, tickets: map[string]map[string]any{}, logs: map[string][]ticketpage.Entry{}, next: 204}
	for i := range 203 {
		status := "RUNNING"
		if i == 1 {
			status = "FINISHED"
		}
		sn := fmt.Sprintf("SF-%d", i+1)
		h.tickets[sn] = record(i+1, sn, "Synthetic investigation", status, "demo", []field{{"title", "Synthetic investigation"}, {"description", "Synthetic evidence"}, {"priority", "3"}})
	}
	return h
}
func record(id int, sn, title, status, creator string, fields []field) map[string]any {
	return map[string]any{"id": id, "sn": sn, "title": title, "service_id": 7, "catalog_id": 2, "service_type": "request", "current_status": status, "creator": creator, "create_at": "2026-10-08 10:00:00", "update_at": "2026-10-08 10:01:00", "end_at": nil, "ticket_url": "/ticket/detail?id=" + fmt.Sprint(id), "fields": fields}
}
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.servePage(w, r) {
		return
	}
	if !h.authorized(r) {
		reject(w, 401, "Authentication required")
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/c/compapi/v2/itsm/") {
		reject(w, 404, "Unknown resource")
		return
	}
	route := strings.TrimPrefix(r.URL.Path, "/api/c/compapi/v2/itsm/")
	h.mu.Lock()
	defer h.mu.Unlock()
	if route == "get_ticket_info/" || route == "get_service_detail/" {
		h.read(w, r, route)
		return
	}
	if r.Method != http.MethodPost {
		reject(w, 405, "POST required")
		return
	}
	if r.URL.RawQuery != "" {
		reject(w, 400, "JSON body required")
		return
	}
	var in request
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&in) != nil || decoder.Decode(&struct{}{}) != io.EOF {
		reject(w, 400, "Invalid body")
		return
	}
	switch route {
	case "get_tickets/":
		h.list(w, r, in)
	case "create_ticket/":
		h.create(w, r, in)
	case "operate_ticket/":
		h.operate(w, in)
	default:
		reject(w, 404, "Unknown resource")
	}
}
func (h *handler) authorized(r *http.Request) bool {
	var auth map[string]string
	if json.Unmarshal([]byte(r.Header.Get("X-Bkapi-Authorization")), &auth) != nil {
		return false
	}
	return len(auth) == 3 && auth["bk_app_code"] == "fake-blueking-app" && auth["bk_username"] == "demo" && auth["bk_app_secret"] == h.credential
}
func (h *handler) read(w http.ResponseWriter, r *http.Request, route string) {
	if r.Method != http.MethodGet {
		reject(w, 405, "GET required")
		return
	}
	if route == "get_service_detail/" {
		if r.URL.Query().Get("service_id") != "7" || len(r.URL.Query()) != 1 {
			reject(w, 400, "Unknown service")
			return
		}
		fields := []map[string]any{}
		for _, key := range []string{"title", "description", "priority", "assets"} {
			validation := "REQUIRE"
			if key == "assets" {
				validation = "OPTION"
			}
			fields = append(fields, map[string]any{"key": key, "type": "STRING", "validate_type": validation})
		}
		respond(w, map[string]any{"service_id": 7, "service_type": "request", "name": "Synthetic request service", "fields": fields})
		return
	}
	if len(r.URL.Query()) != 1 || r.URL.Query().Get("sn") == "" {
		reject(w, 400, "sn required")
		return
	}
	ticket, ok := h.tickets[r.URL.Query().Get("sn")]
	if !ok {
		reject(w, 404, "Ticket not found")
		return
	}
	respond(w, ticketResponse(r, ticket))
}
func (h *handler) list(w http.ResponseWriter, r *http.Request, in request) {
	if in.Page < 1 || in.Size < 1 || in.Size > 10000 {
		reject(w, 400, "Invalid pagination")
		return
	}
	keys := make([]string, 0, len(h.tickets))
	for key := range h.tickets {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	start := min((in.Page-1)*in.Size, len(keys))
	end := min(start+in.Size, len(keys))
	rows := make([]map[string]any, 0, end-start)
	for _, key := range keys[start:end] {
		row := map[string]any{}
		for k, v := range h.tickets[key] {
			if k != "fields" {
				row[k] = v
			}
		}
		rows = append(rows, ticketResponse(r, row))
	}
	respond(w, map[string]any{"items": rows, "count": len(keys), "page": in.Page, "total_page": (len(keys) + in.Size - 1) / in.Size})
}
func (h *handler) create(w http.ResponseWriter, r *http.Request, in request) {
	if in.ServiceID != 7 || in.Creator == "" {
		reject(w, 400, "service_id and creator required")
		return
	}
	values := map[string]string{}
	for _, f := range in.Fields {
		if _, exists := values[f.Key]; exists {
			reject(w, 400, "Duplicate field")
			return
		}
		if f.Key != "title" && f.Key != "description" && f.Key != "priority" && f.Key != "assets" {
			reject(w, 400, "Unknown field")
			return
		}
		values[f.Key] = f.Value
	}
	if values["title"] == "" || values["description"] == "" || !strings.Contains("|1|2|3|4|", "|"+values["priority"]+"|") {
		reject(w, 400, "Required form fields invalid")
		return
	}
	if assets, ok := values["assets"]; ok {
		var ids []string
		if json.Unmarshal([]byte(assets), &ids) != nil {
			reject(w, 400, "Asset field requires JSON text")
			return
		}
	}
	id := h.next
	h.next++
	sn := fmt.Sprintf("SF-%d", id)
	h.tickets[sn] = record(id, sn, values["title"], "RUNNING", in.Creator, in.Fields)
	h.tickets[sn]["create_at"] = time.Now().UTC().Format("2006-01-02 15:04:05")
	h.tickets[sn]["update_at"] = h.tickets[sn]["create_at"]
	respond(w, ticketResponse(r, map[string]any{"id": id, "sn": sn}))
}
func (h *handler) operate(w http.ResponseWriter, in request) {
	ticket, ok := h.tickets[in.SN]
	if !ok {
		reject(w, 404, "Ticket not found")
		return
	}
	if in.Operator == "" || in.Operator != ticket["creator"] {
		reject(w, 403, "Operator is outside the processing scope")
		return
	}
	if (in.Action == "SUSPEND" || in.Action == "TERMINATE") && in.Message == "" {
		reject(w, 400, "Action message required")
		return
	}
	status := ticket["current_status"]
	next := ""
	switch in.Action {
	case "WITHDRAW", "TERMINATE":
		if status == "RUNNING" || status == "SUSPENDED" {
			next = "TERMINATED"
			if in.Action == "WITHDRAW" {
				next = "REVOKED"
			}
		}
	case "SUSPEND":
		if status == "RUNNING" {
			next = "SUSPENDED"
		}
	case "UNSUSPEND":
		if status == "SUSPENDED" {
			next = "RUNNING"
		}
	default:
		reject(w, 400, "Unknown action")
		return
	}
	if next == "" {
		reject(w, 409, "Invalid state transition")
		return
	}
	ticket["current_status"] = next
	at := time.Now().UTC().Format("2006-01-02 15:04:05")
	ticket["update_at"] = at
	h.logs[in.SN] = append(h.logs[in.SN], ticketpage.Entry{At: at, Kind: in.Action, Author: in.Operator, Body: in.Message, Sequence: len(h.logs[in.SN])})
	respond(w, []any{})
}
func respond(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"result": true, "code": 0, "message": "success", "data": data})
}
func reject(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"result": false, "code": status, "message": message, "data": nil})
}
