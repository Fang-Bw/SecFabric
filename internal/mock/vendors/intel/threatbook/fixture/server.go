// Package fixture implements the independently authored ThreatBook fixture protocols.
package fixture

import (
	"crypto/hmac"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

//go:embed contracts.json
var contracts []byte

type route struct {
	Operation string         `json:"operation"`
	Path      string         `json:"path"`
	Method    string         `json:"method"`
	Response  any            `json:"response"`
	Body      map[string]any `json:"body"`
}
type server struct {
	product, credential string
	seed                int64
	routes              []route
	mu                  sync.Mutex
	blocked             map[string]bool
}

// New returns an isolated handler with no preset domain-block state.
func New(product string, seed int64, credential string) http.Handler {
	var inventory map[string][]route
	if err := json.Unmarshal(contracts, &inventory); err != nil {
		panic("invalid embedded ThreatBook fixture contracts")
	}
	return &server{product: product, credential: credential, seed: seed, routes: inventory[product], blocked: map[string]bool{}}
}
func send(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !s.authenticated(r) {
		send(w, 401, map[string]any{"response_code": 1003})
		return
	}
	for _, rt := range s.routes {
		if rt.Path == r.URL.Path && rt.Method == r.Method {
			s.serveRoute(w, r, rt)
			return
		}
	}
	send(w, 404, map[string]any{"response_code": 404})
}
func (s *server) authenticated(r *http.Request) bool {
	key := r.URL.Query().Get("apikey")
	if s.product == "hfish" || s.product == "tdp" {
		key = r.URL.Query().Get("api_key")
	}
	if s.product == "tdp-host" {
		key = r.Header.Get("tdp-authentication")
	}
	if !hmac.Equal([]byte(key), []byte(s.credential)) || key == "" {
		return false
	}
	if s.product != "tdp" {
		return true
	}
	stamp := r.URL.Query().Get("auth_timestamp")
	if _, err := strconv.ParseInt(stamp, 10, 64); err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(s.credential))
	_, _ = mac.Write([]byte(key + stamp))
	return hmac.Equal([]byte(r.URL.Query().Get("sign")), []byte(base64.RawURLEncoding.EncodeToString(mac.Sum(nil))))
}
func (s *server) serveRoute(w http.ResponseWriter, r *http.Request, rt route) {
	if rt.Operation == "file.upload" {
		send(w, 415, map[string]any{"response_code": 415})
		return
	}
	var body map[string]any
	if r.Method == http.MethodPost {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			send(w, 415, map[string]any{"response_code": 415})
			return
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			send(w, 400, map[string]any{"response_code": 400})
			return
		}
	}
	if s.product == "tdp" {
		s.operate(w, body)
		return
	}
	ioc := r.URL.Query().Get("resource")
	if strings.Contains(rt.Path, "/tip_api/") && !strings.HasSuffix(rt.Path, "/vuln") || s.product == "cloudapi-v3" || s.product == "claudsandbox-v3" {
		if ioc == "" {
			send(w, 400, map[string]any{"response_code": 1200})
			return
		}
	}
	if s.product == "tdp-host" {
		cond, ok := body["condition"].(map[string]any)
		if !ok {
			send(w, 400, map[string]any{"response_code": 1200})
			return
		}
		if f, ok := cond["fuzzy"].(map[string]any); ok {
			ioc, _ = f["keyword"].(string)
		}
		if _, ok := body["page"].(map[string]any); !ok {
			send(w, 400, map[string]any{"response_code": 1200})
			return
		}
	}
	if s.product == "hfish" && rt.Operation != "system.info" {
		for _, k := range []string{"page", "limit"} {
			v, e := strconv.Atoi(r.URL.Query().Get(k))
			if e != nil || v < 1 {
				send(w, 400, map[string]any{"response_code": 1200})
				return
			}
		}
		if r.URL.Query().Get("ip") != "" {
			ioc = r.URL.Query().Get("ip")
		}
	}
	if ioc == "" {
		ioc = fmt.Sprintf("192.0.2.%d", 30+(s.seed%150+150)%150)
	}
	value := replaceIOC(rt.Response, ioc)
	if s.product == "cloudapi-v3" {
		value = cloudIOCResponse(rt.Response, ioc)
	}
	if s.product == "tdp-host" {
		value = hostPage(value, body)
	}
	if s.product == "hfish" && r.URL.Query().Get("page") != "" && r.URL.Query().Get("page") != "1" {
		value = emptyPage(rt.Operation, value)
	}
	send(w, 200, value)
}

// CloudAPI responses retain each requested IOC as a map key, including batches.
func cloudIOCResponse(response any, resource string) any {
	out := replaceIOC(response, "").(map[string]any)
	template := response.(map[string]any)["data"].(map[string]any)
	data := map[string]any{}
	for _, record := range template {
		for _, ioc := range strings.Split(resource, ",") {
			data[ioc] = record
		}
	}
	out["data"] = data
	return out
}

func hostPage(value any, body map[string]any) any {
	result := value.(map[string]any)
	data := result["data"].(map[string]any)
	requested := body["page"].(map[string]any)
	page := data["page"].(map[string]any)
	page["cur_page"] = requested["cur_page"]
	page["page_size"] = requested["page_size"]
	if index, ok := requested["cur_page"].(float64); ok && index > 1 {
		data["items"] = []any{}
		page["page_items_num"] = 0
	}
	return result
}
func replaceIOC(v any, ioc string) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			if k == "resource" || k == "ioc" || k == "sample_sha256" || k == "machine" || k == "ip" || k == "src_ip" {
				out[k] = ioc
			} else {
				out[k] = replaceIOC(val, ioc)
			}
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = replaceIOC(val, ioc)
		}
		return out
	default:
		return v
	}
}
func emptyPage(operation string, value any) any {
	out := value.(map[string]any)
	switch operation {
	case "attacks.ips":
		out["data"] = map[string]any{"attack_ip": []any{}}
	case "attacks.details":
		out["data"] = map[string]any{"detail_list": []any{}, "total_num": 1}
	case "attacks.accounts":
		out["data"] = []any{}
	}
	return out
}
func (s *server) operate(w http.ResponseWriter, body map[string]any) {
	list, ok := body["ioc_list"].([]any)
	if !ok || len(list) == 0 || body["block_direction"] != "out" {
		send(w, 400, map[string]any{"response_code": 1200})
		return
	}
	operation, _ := body["operate"].(string)
	if operation != "add" && operation != "delete" {
		send(w, 400, map[string]any{"response_code": 1200})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range list {
		domain, ok := item.(string)
		if !ok || domain == "" {
			send(w, 400, map[string]any{"response_code": 1200})
			return
		}
		if operation == "add" {
			s.blocked[domain] = true
		} else {
			delete(s.blocked, domain)
		}
	}
	send(w, 200, map[string]any{"response_code": 0, "data": map[string]any{"accepted": true}})
}
