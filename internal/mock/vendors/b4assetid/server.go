// Package b4assetid contains the batch-local fixture engine. Its JSON fixtures
// are synthetic protocol examples, not exports from devices or reference code.
package b4assetid

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Fixture struct {
	ID     string  `json:"id"`
	Auth   string  `json:"auth"`
	Header string  `json:"header"`
	Prefix string  `json:"prefix"`
	Routes []Route `json:"routes"`
}
type Route struct {
	Method     string `json:"method"`
	Path       string `json:"path"`
	Action     string `json:"action"`
	FormAction string `json:"formAction"`
	RPC        string `json:"rpc"`
	Kind       any    `json:"kind"`
	Body       any    `json:"body"`
}

type server struct {
	fixture    Fixture
	credential string
	mu         sync.Mutex
	lists      map[string]map[string]string
}

// New serves deterministic fixture records. Seed is reserved for data expansion;
// mutable defense lists start empty and are implemented by their vendor handler.
func New(data []byte, credential string) http.Handler {
	var f Fixture
	if err := json.Unmarshal(data, &f); err != nil {
		panic("invalid B4 mock fixture")
	}
	return &server{fixture: f, credential: credential, lists: map[string]map[string]string{"100": {}, "200": {}}}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "invalid body", 400)
		return
	}
	body := map[string]any{}
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		r.PostForm, err = url.ParseQuery(string(raw))
		if err != nil {
			http.Error(w, "invalid form", 400)
			return
		}
	} else if len(raw) > 0 && json.Unmarshal(raw, &body) != nil {
		http.Error(w, "JSON required", 400)
		return
	}
	if !s.authorized(r, raw, body) {
		http.Error(w, "unauthorized", 401)
		return
	}
	if s.fixture.Auth == "leadsec" && s.leadsec(w, r, body) {
		return
	}
	for _, route := range s.fixture.Routes {
		if route.Method != r.Method || route.Path != r.URL.Path {
			continue
		}
		if route.Action != "" && route.Action != r.Header.Get("X-TC-Action") {
			continue
		}
		if route.FormAction != "" && route.FormAction != r.PostForm.Get("Action") {
			continue
		}
		if route.RPC != "" && route.RPC != body["method"] {
			continue
		}
		if route.Kind != nil && route.Kind != body["ipstate"] {
			continue
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(route.Body); err != nil {
			return
		}
		return
	}
	http.Error(w, "unknown fixture route", 404)
}
func (s *server) authorized(r *http.Request, raw []byte, b map[string]any) bool {
	switch s.fixture.Auth {
	case "basic":
		user, password, ok := r.BasicAuth()
		return ok && user == "fixture-user" && password == s.credential
	case "rsas":
		return r.URL.Query().Get("username") == "fixture-user" && r.URL.Query().Get("password") == s.credential
	case "caasm":
		return validCAASM(r, s.credential)
	case "tc3":
		return validTC3(r, raw, s.credential)
	case "aliyun-sas":
		return validSAS(r, s.credential)
	case "dbaudit":
		q := r.URL.Query()
		if r.Method == "POST" {
			q = r.PostForm
		}
		return q.Get("accessKeyId") == "fake-b4-access-key" && q.Get("accessSign") == md5String(q.Get("accessTime")+"_"+s.credential)
	case "mbs":
		return validMBS(r.URL.Path, b, s.credential)
	case "leadsec":
		if strings.HasSuffix(r.URL.Path, "/web_login/ddos") {
			return b["username"] == base64.StdEncoding.EncodeToString([]byte("fixture-user")) && b["userpwd"] == base64.StdEncoding.EncodeToString([]byte(s.credential))
		}
		return r.Header.Get("Authorization") == "Bearer fake-b4-session"
	case "secvss":
		return r.URL.Path == "/async/device/status/" || r.Header.Get("token") == s.credential
	default:
		return r.Header.Get(s.fixture.Header) == s.fixture.Prefix+s.credential
	}
}
func mac(key []byte, text string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(text))
	return h.Sum(nil)
}
func hash(text []byte) string      { h := sha256.Sum256(text); return hex.EncodeToString(h[:]) }
func md5String(text string) string { h := md5.Sum([]byte(text)); return hex.EncodeToString(h[:]) }
func validCAASM(r *http.Request, key string) bool {
	values := map[string]string{}
	for _, entry := range strings.Split(r.Header.Get("auth-credentials"), ",") {
		k, v, ok := strings.Cut(entry, "=")
		if ok {
			values[k] = v
		}
	}
	nonce, err := strconv.Atoi(values["nonce"])
	if err != nil || nonce < 100000 || nonce > 999999 || values["appKey"] != "fake-b4-app-key" || values["version"] != "1.0.0" {
		return false
	}
	expected := hex.EncodeToString(mac([]byte(key), "appKey:"+values["appKey"]+"&nonce:"+values["nonce"]+"&timestamp:"+values["timestamp"]))
	return hmac.Equal([]byte(values["signature"]), []byte(expected))
}
func validTC3(r *http.Request, raw []byte, key string) bool {
	ts, err := strconv.ParseInt(r.Header.Get("X-TC-Timestamp"), 10, 64)
	if err != nil {
		return false
	}
	date := time.Unix(ts, 0).UTC().Format("2006-01-02")
	scope := date + "/bh/tc3_request"
	canonical := "POST\n/\n\ncontent-type:application/json\nhost:" + r.Host + "\n\ncontent-type;host\n" + hash(raw)
	toSign := "TC3-HMAC-SHA256\n" + strconv.FormatInt(ts, 10) + "\n" + scope + "\n" + hash([]byte(canonical))
	signing := mac(mac(mac([]byte("TC3"+key), date), "bh"), "tc3_request")
	expected := "TC3-HMAC-SHA256 Credential=fake-b4-secret-id/" + scope + ", SignedHeaders=content-type;host, Signature=" + hex.EncodeToString(mac(signing, toSign))
	return r.Header.Get("Content-Type") == "application/json" && hmac.Equal([]byte(r.Header.Get("Authorization")), []byte(expected))
}
func validMBS(path string, b map[string]any, key string) bool {
	if b["appkey"] != "fake-b4-appkey" || b["orgCode"] != "fixture-org" {
		return false
	}
	parts := []any{b["appkey"], b["orgCode"]}
	switch path[strings.LastIndex(path, "/")+1:] {
	case "getUsers":
		c, _ := b["condition"].(map[string]any)
		parts = append(parts, b["index"], b["size"], b["orderCode"], b["orderType"], c["keyWord"], c["state"], c["isMdm"], c["deptId"])
	case "detailUser", "forceOffline":
		parts = append(parts, b["userId"])
	case "checkLoginName":
		parts = append(parts, b["loginName"])
	case "getUserByPhone":
		parts = append(parts, b["phone"])
	case "updUser":
		parts = append(parts, b["userId"], b["userName"], b["loginName"], b["deptId"])
	case "delUsers", "stateUsers":
		ids, _ := b["userIds"].([]any)
		text := []string{}
		for _, id := range ids {
			text = append(text, fmt.Sprint(id))
		}
		parts = append(parts, strings.Join(text, ","), b["type"])
		if strings.HasSuffix(path, "stateUsers") {
			parts = append(parts, b["state"])
		}
	case "importUser":
		parts = append(parts, b["lang"], b["fileId"])
	default:
		return false
	}
	var text strings.Builder
	for _, part := range parts {
		if part != nil {
			text.WriteString(fmt.Sprint(part))
		}
	}
	text.WriteString(key)
	return b["sign"] == md5String(text.String())
}

func (s *server) leadsec(w http.ResponseWriter, r *http.Request, b map[string]any) bool {
	if !strings.Contains(r.URL.Path, "/ip_bwlist/") {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	response := map[string]any{"result": 0, "message": "ok"}
	switch {
	case r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/info"):
		kind := fmt.Sprint(b["ipstate"])
		list, ok := s.lists[kind]
		if !ok {
			http.Error(w, "invalid list", 400)
			return true
		}
		ips, ok := b["ipadd"].([]any)
		if !ok || len(ips) != 1 {
			http.Error(w, "one address required", 400)
			return true
		}
		ip, ok := ips[0].(string)
		if !ok {
			http.Error(w, "invalid address", 400)
			return true
		}
		if _, exists := list[ip]; exists {
			response["result"] = -391201
		} else {
			list[ip], _ = b["remark"].(string)
		}
	case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/page_list"):
		list := s.lists[r.URL.Query().Get("listtype")]
		keys := []string{}
		for ip := range list {
			keys = append(keys, ip)
		}
		sort.Strings(keys)
		rows := []map[string]any{}
		for _, ip := range keys {
			if condition := r.URL.Query().Get("condition"); condition == "" || condition == ip {
				rows = append(rows, map[string]any{"ipadd": ip, "remark": list[ip]})
			}
		}
		response["message"] = rows
	default:
		http.Error(w, "unknown list route", 404)
		return true
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
	return true
}

// validSAS independently verifies the signature from decoded form fields. The
// signature authenticates every field, including numbered list parameters.
func validSAS(r *http.Request, key string) bool {
	p := r.PostForm
	if r.Method != "POST" || r.URL.Path != "/" || len(r.URL.Query()) != 0 || p.Get("AccessKeyId") != "fake-b4-access-key" || p.Get("Version") != "2018-12-03" || p.Get("SignatureMethod") != "HMAC-SHA1" || p.Get("SignatureVersion") != "1.0" || p.Get("Format") != "JSON" {
		return false
	}
	if _, err := time.Parse(time.RFC3339, p.Get("Timestamp")); err != nil || len(p.Get("SignatureNonce")) != 32 {
		return false
	}
	keys := make([]string, 0, len(p))
	for k, v := range p {
		if len(v) != 1 {
			return false
		}
		if k != "Signature" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, sasEscape(k)+"="+sasEscape(p.Get(k)))
	}
	digest := hmac.New(sha1.New, []byte(key+"&"))
	_, _ = digest.Write([]byte("POST&%2F&" + sasEscape(strings.Join(parts, "&"))))
	expected := base64.StdEncoding.EncodeToString(digest.Sum(nil))
	return hmac.Equal([]byte(p.Get("Signature")), []byte(expected))
}
func sasEscape(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
