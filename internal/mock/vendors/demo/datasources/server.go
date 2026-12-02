package datasources

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/mock/protocol"
)

type Server struct{ options Options }

func New(o Options) *Server { return &Server{options: o} }
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if s.options.Fault {
		protocol.Error(w, 503, "temporarily unavailable")
		return
	}
	if r.URL.Path == "/login" && s.options.Name == "edr" {
		s.login(w, r)
		return
	}
	if !s.authorized(r) {
		protocol.Error(w, 401, "unauthorized")
		return
	}
	if r.URL.Path == "/health" {
		_ = json.NewEncoder(w).Encode(map[string]any{"version": "1.0.0"})
		return
	}
	dataset := strings.TrimPrefix(r.URL.Path, "/records/")
	if dataset == r.URL.Path {
		http.NotFound(w, r)
		return
	}
	query := r.URL.Query()
	kind := strings.SplitN(dataset, "-", 2)[0]
	if query.Get("from") == "" && query.Get("to") == "" && (kind == "asset" || kind == "vulnerability" || kind == "risk" || kind == "baseline" || kind == "intel") {
		// Stable within an hour across pagination; state queries have no event window.
		to := time.Now().UTC().Truncate(time.Hour)
		rows := Generate(s.options, dataset, to.Add(-time.Hour), to)
		s.page(w, r, s.filtered(r, rows))
		return
	}
	from, err := time.Parse(time.RFC3339Nano, query.Get("from"))
	if err != nil {
		protocol.Error(w, 400, "invalid from")
		return
	}
	to, err := time.Parse(time.RFC3339Nano, r.URL.Query().Get("to"))
	if err != nil || !from.Before(to) || to.Sub(from) > 31*24*time.Hour {
		protocol.Error(w, 400, "invalid time range")
		return
	}
	rows := Generate(s.options, dataset, from, to)
	rows = s.filtered(r, rows)
	s.page(w, r, rows)
}

var authStyles = map[string]string{"hids": "apikey-header", "edr": "login-token", "scanner": "basic", "ndr": "hmac", "intel": "apikey-query"}
var pageStyles = map[string]string{"hids": "page/size", "edr": "cursor", "scanner": "offset/limit", "ndr": "search_after", "intel": "cursor"}

func (s *Server) auth() protocol.Auth {
	return protocol.Auth{Style: authStyles[s.options.Name], Credential: s.options.Credential, Username: "demo"}
}
func (s *Server) authorized(r *http.Request) bool { return s.auth().Authorized(r) }
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if !s.auth().Login(w, r) {
		protocol.Error(w, 401, "unauthorized")
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"token": protocol.Token(s.options.Credential)})
}
func (s *Server) filtered(r *http.Request, rows []map[string]any) []map[string]any {
	if s.options.Name == "edr" {
		return rows
	}
	q := r.URL.Query()
	out := []map[string]any{}
	for _, row := range rows {
		if q.Get("ip") != "" && !containsIP(q.Get("ip"), row["host_ip"]) {
			continue
		}
		if q.Get("process_name") != "" && row["pname"] != q.Get("process_name") {
			continue
		}
		if q.Get("ioc") != "" && row["ioc_value"] != q.Get("ioc") {
			continue
		}
		if q.Get("min_level") != "" {
			n, err := strconv.ParseFloat(q.Get("min_level"), 64)
			if err != nil || filter.Compare("NUMBER", row["severity"], n) < 0 {
				continue
			}
		}
		out = append(out, row)
	}
	return out
}

func containsIP(list string, value any) bool {
	for _, candidate := range strings.Split(list, ",") {
		if filter.Compare("IP", value, candidate) == 0 {
			return true
		}
	}
	return false
}
func (s *Server) page(w http.ResponseWriter, r *http.Request, rows []map[string]any) {
	page := protocol.Paginate(len(rows), r.URL.Query(), pageStyles[s.options.Name])
	items := []any{}
	for _, row := range rows[page.Start:page.End] {
		items = append(items, VendorRow(s.options.Name, row))
	}
	next := page.Next
	body := map[string]any{"items": items, "total": len(rows), "next": next}
	switch s.options.Name {
	case "hids":
		body = map[string]any{"data": body}
	case "edr":
		body = map[string]any{"records": items, "count": len(rows), "cursor": next}
	case "scanner":
		body = map[string]any{"results": items, "total": len(rows)}
	case "ndr":
		body = map[string]any{"hits": items, "total": len(rows), "search_after": next}
	}
	_ = json.NewEncoder(w).Encode(body)
}

// VendorRow intentionally uses distinct names, alert taxonomies and time formats.
func VendorRow(name string, row map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range row {
		key := k
		if name == "edr" {
			key = "endpoint_" + k
		}
		out[key] = v
	}
	at, _ := time.Parse(time.RFC3339Nano, row["event_time"].(string))
	switch name {
	case "hids":
		delete(out, "event_time")
		out["ts"] = at.UnixMilli()
	case "edr":
		out["endpoint_event_time"] = at.Format(time.RFC3339Nano)
		if row["kind"] == "alert" {
			out["endpoint_data_type"] = "EDR_" + strings.ToUpper(fmt.Sprint(row["data_type"]))
		}
	case "ndr":
		delete(out, "event_time")
		out["observed"] = at.In(time.FixedZone("demo", 8*3600)).Format("2006-01-02 15:04:05.999999999")
	}
	return out
}
