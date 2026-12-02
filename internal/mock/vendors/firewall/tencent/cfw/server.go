// Package mockvendor models Tencent request signing and rule state independently.
package mockvendor

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

type server struct {
	mu                  sync.Mutex
	service, credential string
	rules               []map[string]any
	next                int
}

func New(_ int64, credential string) http.Handler { return Family("cfw", credential) }
func Family(service, credential string) http.Handler {
	return &server{service: service, credential: credential, rules: []map[string]any{}, next: 1}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "invalid body", 400)
		return
	}
	if !verify(r, b, s.credential, s.service) {
		http.Error(w, "invalid signature", 401)
		return
	}
	var input map[string]any
	if json.Unmarshal(b, &input) != nil {
		http.Error(w, "invalid JSON", 400)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	output := map[string]any{"RequestId": "fixture-request"}
	action := r.Header.Get("X-TC-Action")
	switch action {
	case "DescribeAcLists":
		output["Data"] = page(s.rules, input["Offset"], input["Limit"])
		output["Total"] = len(s.rules)
	case "DescribeFirewallRules":
		output["FirewallRuleSet"] = page(s.rules, input["Offset"], input["Limit"])
		output["TotalCount"] = len(s.rules)
	case "CreateAcRules":
		rows, ok := objects(input["Data"])
		if !ok {
			http.Error(w, "invalid rules", 400)
			return
		}
		for _, row := range rows {
			row["Id"] = "fixture-" + strconv.Itoa(s.next)
			s.next++
			s.rules = append(s.rules, row)
		}
	case "CreateFirewallRules":
		rows, ok := objects(input["FirewallRules"])
		if !ok {
			http.Error(w, "invalid rules", 400)
			return
		}
		s.rules = append(s.rules, rows...)
	case "DeleteAcRule":
		s.remove(func(row map[string]any) bool { return row["Id"] == input["Id"] })
	case "DeleteFirewallRules":
		rows, ok := objects(input["FirewallRules"])
		if !ok {
			http.Error(w, "invalid rules", 400)
			return
		}
		for _, row := range rows {
			s.remove(func(current map[string]any) bool { return reflect.DeepEqual(current, row) })
		}
	case "ModifyFirewallRules":
		rows, ok := objects(input["FirewallRules"])
		if !ok {
			http.Error(w, "invalid rules", 400)
			return
		}
		for _, pair := range rows {
			s.replace(pair)
		}
	case "ApplyFirewallTemplate":
		if input["TemplateId"] == nil || input["InstanceIds"] == nil {
			http.Error(w, "invalid template", 400)
			return
		}
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"Response": output}); err != nil {
		return
	}
}
func (s *server) replace(pair map[string]any) {
	for i, row := range s.rules {
		if reflect.DeepEqual(row, pair["FirewallRule"]) {
			if next, ok := pair["NewFirewallRule"].(map[string]any); ok {
				s.rules[i] = next
			}
		}
	}
}
func (s *server) remove(match func(map[string]any) bool) {
	out := []map[string]any{}
	for _, row := range s.rules {
		if !match(row) {
			out = append(out, row)
		}
	}
	s.rules = out
}
func objects(v any) ([]map[string]any, bool) {
	a, ok := v.([]any)
	if !ok || len(a) == 0 {
		return nil, false
	}
	out := []map[string]any{}
	for _, v := range a {
		row, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		out = append(out, row)
	}
	return out, true
}
func page(rows []map[string]any, offset, limit any) []map[string]any {
	start, _ := offset.(float64)
	size, ok := limit.(float64)
	if !ok || size < 1 {
		size = 100
	}
	if start < 0 || int(start) >= len(rows) {
		return []map[string]any{}
	}
	end := min(int(start+size), len(rows))
	return rows[int(start):end]
}
func verify(r *http.Request, body []byte, key, service string) bool {
	ts := r.Header.Get("X-TC-Timestamp")
	n, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return false
	}
	date := time.Unix(n, 0).UTC().Format("2006-01-02")
	scope := date + "/" + service + "/tc3_request"
	signed := "content-type;host"
	headers := "content-type:application/json; charset=utf-8\nhost:" + r.Host + "\n"
	if service == "lighthouse" {
		signed += ";x-tc-action"
		headers += "x-tc-action:" + strings.ToLower(r.Header.Get("X-TC-Action")) + "\n"
	}
	if r.Header.Get("Content-Type") != "application/json; charset=utf-8" {
		return false
	}
	canonical := strings.Join([]string{"POST", r.URL.EscapedPath(), "", headers, signed, hash(body)}, "\n")
	derived := mac([]byte("TC3"+key), date)
	derived = mac(derived, service)
	derived = mac(derived, "tc3_request")
	sig := hex.EncodeToString(mac(derived, strings.Join([]string{"TC3-HMAC-SHA256", ts, scope, hash([]byte(canonical))}, "\n")))
	auth := r.Header.Get("Authorization")
	prefix := "TC3-HMAC-SHA256 Credential="
	if !strings.HasPrefix(auth, prefix) {
		return false
	}
	id, _, ok := strings.Cut(strings.TrimPrefix(auth, prefix), "/")
	if !ok || id == "" {
		return false
	}
	expected := prefix + id + "/" + scope + ", SignedHeaders=" + signed + ", Signature=" + sig
	return hmac.Equal([]byte(auth), []byte(expected))
}
func hash(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func mac(key []byte, s string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(s))
	return h.Sum(nil)
}
