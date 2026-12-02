// Package ralph implements the documented Ralph NG read protocol with original synthetic data.
package ralph

import (
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

//go:embed fixtures.json
var fixtureJSON []byte

type simulator struct {
	credential string
	rows       map[string][]map[string]any
}

var resources = map[string]string{
	"/api/data-center-assets/": "dc", "/api/virtual-servers/": "vm", "/api/cloud-hosts/": "cloud",
	"/api/ipaddresses/": "ips", "/api/services/": "services", "/api/services-environments/": "environments",
}

func New(_ int64, credential string) http.Handler {
	s := &simulator{credential: credential}
	if err := json.Unmarshal(fixtureJSON, &s.rows); err != nil {
		panic("invalid Ralph synthetic fixture")
	}
	return s
}

func (s *simulator) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.credential == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Token "+s.credential)) != 1 {
		reply(w, 401, map[string]any{"detail": "Authentication credentials were not provided or are invalid"})
		return
	}
	resource, ok := resources[r.URL.Path]
	if !ok {
		reply(w, 404, map[string]any{"detail": "Not found"})
		return
	}
	if r.Method != http.MethodGet {
		reply(w, 405, map[string]any{"detail": "Method not allowed"})
		return
	}
	offset, limit, ok := page(r.URL.Query(), resource)
	if !ok || r.Header.Get("Accept") != "application/json; version=v1" {
		reply(w, 400, map[string]any{"detail": "Invalid query or API version"})
		return
	}
	rows := filterRows(s.rows[resource], r.URL.Query())
	total := len(rows)
	start := min(offset, total)
	end := min(start+limit, total)
	var next any
	if end < total {
		next = r.URL.Path + "?limit=" + strconv.Itoa(limit) + "&offset=" + strconv.Itoa(end) + "&ordering=id"
	}
	reply(w, 200, map[string]any{"count": total, "next": next, "previous": nil, "results": rows[start:end]})
}

func page(q url.Values, resource string) (int, int, bool) {
	for key, values := range q {
		allowed := key == "limit" || key == "offset" || key == "ordering" || (key == "address" && resource == "ips") || (key == "hostname" && (resource == "dc" || resource == "vm" || resource == "cloud"))
		if !allowed || len(values) != 1 {
			return 0, 0, false
		}
	}
	offset, err := strconv.Atoi(q.Get("offset"))
	if err != nil || offset < 0 {
		return 0, 0, false
	}
	limit, err := strconv.Atoi(q.Get("limit"))
	if err != nil || limit < 1 || limit > 1000 {
		return 0, 0, false
	}
	return offset, limit, q.Get("ordering") == "id"
}

func filterRows(rows []map[string]any, q url.Values) []map[string]any {
	result := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if q.Get("hostname") != "" && row["hostname"] != q.Get("hostname") {
			continue
		}
		if q.Get("address") != "" && row["address"] != q.Get("address") {
			continue
		}
		result = append(result, row)
	}
	return result
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
