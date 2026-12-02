// Package protocol implements independently authored synthetic Topsec protocols.
package protocol

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"
)

const testKey = "fake-key-16bytes"
const testIV = "fake-iv--16bytes"

type server struct {
	resources           map[resourceKey]map[string]string
	mu                  sync.Mutex
	variant, credential string
	token               int
	active              bool
	records             map[string]map[string]string
}

// New starts with empty business state. Manual-session tests can provision the
// explicitly synthetic initial credential-token-0; consumed tokens never work again.
func New(variant, credential string) http.Handler {
	return &server{variant: variant, credential: credential, active: true, records: map[string]map[string]string{}, resources: map[resourceKey]map[string]string{}}
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if s.variant == "2294" {
		s.reusable(w, r)
		return
	}
	if strings.Contains(r.URL.Path, "Login") || strings.HasPrefix(r.URL.Path, "/home/login/") {
		s.login(w, r)
		return
	}
	if !s.active || r.Header.Get("Cookie") != "SESSID="+s.credential+"-sid" {
		reject(w, 401)
		return
	}
	if err := r.ParseForm(); err != nil {
		reject(w, 400)
		return
	}
	if r.Form.Get("userMark") != "demo" {
		reject(w, 403)
		return
	}
	if r.URL.Path == "/home/index/" && r.Method == "POST" {
		reply(w, map[string]any{"result": true})
		return
	}
	if r.Form.Get("token") != s.nextToken() {
		reject(w, 403)
		return
	}
	if s.variant == "262406" {
		s.signedWAF(w, r)
		return
	}
	s.firewall(w, r)
}
func (s *server) nextToken() string      { return fmt.Sprintf("%s-token-%d", s.credential, s.token) }
func reply(w http.ResponseWriter, v any) { _ = json.NewEncoder(w).Encode(v) }
func reject(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
	reply(w, map[string]any{"result": false, "msg": "synthetic request rejected"})
}
func encrypt(value, key, iv string, pkcs bool, hexOutput bool) string {
	b := []byte(value)
	padding := (16 - len(b)%16) % 16
	if pkcs {
		padding = 16 - len(b)%16
		b = append(b, bytes.Repeat([]byte{byte(padding)}, padding)...)
	} else {
		b = append(b, make([]byte, padding)...)
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return ""
	}
	cipher.NewCBCEncrypter(block, []byte(iv)).CryptBlocks(b, b)
	if hexOutput {
		return hex.EncodeToString(b)
	}
	return base64.StdEncoding.EncodeToString(b)
}
func (s *server) login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		reject(w, 400)
		return
	}
	expectedPath := map[string]string{"2u": "/home/login/addNoCode/", "5u": "/home/login/", "376": "/home/restLogin/", "262406": "/home/restLogin/"}[s.variant]
	expectedMethod := "POST"
	if s.variant == "262406" {
		expectedMethod = "GET"
	}
	if r.URL.Path != expectedPath || r.Method != expectedMethod || r.Form.Get("name") != "demo" {
		reject(w, 400)
		return
	}
	password := encrypt(s.credential, testKey, testIV, s.variant == "262406", s.variant == "376")
	if s.variant == "5u" {
		password = "'" + password + "'"
	}
	length := strconv.Itoa(len(utf16.Encode([]rune(s.credential))))
	field := "pwdlen"
	expectedLength := length
	if s.variant == "376" || s.variant == "262406" {
		field = "ngtosAuth"
		expectedLength = encrypt(length, testKey, testIV, s.variant == "262406", s.variant == "376")
	}
	if r.Form.Get("password") != password || r.Form.Get(field) != expectedLength {
		reject(w, 401)
		return
	}
	s.token++
	s.active = true
	w.Header().Set("Set-Cookie", "SESSID="+s.credential+"-sid; Path=/; HttpOnly")
	reply(w, map[string]any{"result": true, "tokens": []string{s.nextToken()}, "secret": s.credential + "-session", "data": map[string]any{"authid": "demo"}})
}
func digest(s string) string { x := md5.Sum([]byte(s)); return hex.EncodeToString(x[:]) }
func (s *server) validSignature(r *http.Request, serialized string) bool {
	return r.Form.Get("codeRun") == digest(s.credential+"-session"+s.nextToken()+r.URL.Path+serialized)
}
func (s *server) firewall(w http.ResponseWriter, r *http.Request) {
	logoutPath := "/home/index/logout/"
	if s.variant == "376" {
		logoutPath = "/home/restLogout/"
	}
	if r.URL.Path == logoutPath {
		if r.Method != "GET" || (s.variant == "376" && !s.validSignature(r, "{}")) {
			reject(w, 400)
			return
		}
		s.token++
		s.active = false
		reply(w, map[string]any{"result": true})
		return
	}
	if r.Method != "POST" {
		reject(w, 405)
		return
	}
	remove := r.URL.Path == "/home/default/blackListSpread/deleteLots/"
	add := r.URL.Path == "/home/default/blackListSpread/addTuple/" || (s.variant == "376" && r.URL.Path == "/home/default/blackWhite/whiteIpAdd/")
	if !remove && !add {
		reject(w, 404)
		return
	}
	var ip string
	if s.variant == "376" {
		serialized := r.Form.Get("commands")
		if !s.validSignature(r, serialized) {
			reject(w, 403)
			return
		}
		var commands []map[string]any
		if json.Unmarshal([]byte(serialized), &commands) != nil || !flattenMatches(r.Form, commands) {
			reject(w, 400)
			return
		}
		field := "commands[0][blacklist_cfg_add_ip][ipaddr]"
		if remove {
			field = "commands[1][blacklist_cfg_delete_ip][ipaddr]"
		}
		ip = r.Form.Get(field)
	} else {
		field := "commands[0][pf_blacklist_add_tuple][0][tuple]"
		if remove {
			field = "commands[0][pf_blacklist_delete][0][sip]"
		}
		ip = strings.TrimSuffix(r.Form.Get(field), ",,,,,;")
	}
	if ip == "" {
		reject(w, 400)
		return
	}
	s.token++
	if remove {
		if _, ok := s.records[ip]; !ok {
			reply(w, map[string]any{"result": false})
			return
		}
		delete(s.records, ip)
	} else {
		s.records[ip] = map[string]string{"ip": ip}
	}
	reply(w, map[string]any{"result": true})
}
func flattenMatches(values url.Values, commands []map[string]any) bool {
	for i, command := range commands {
		if !commandFieldsMatch(values, i, command) {
			return false
		}
	}
	return true
}
func commandFieldsMatch(values url.Values, index int, command map[string]any) bool {
	for name, args := range command {
		prefix := fmt.Sprintf("commands[%d][%s]", index, name)
		if !argumentFieldsMatch(values, prefix, args) {
			return false
		}
	}
	return true
}
func argumentFieldsMatch(values url.Values, prefix string, args any) bool {
	fields, nested := args.(map[string]any)
	if !nested {
		return values.Get(prefix) == fmt.Sprint(args)
	}
	for key, value := range fields {
		if values.Get(prefix+"["+key+"]") != fmt.Sprint(value) {
			return false
		}
	}
	return true
}

// Wire field ordering below is specified independently from package CEL. Every
// expected signature is rebuilt from received form fields, never trusted from a
// supplied serialized message. A sorted-map JSON signature is rejected.
var commandOrder = map[string][]string{
	"waf_ip_group_show": {}, "waf_server_policy_show": {},
	"waf_ip_group_add": {"name", "group", "address"}, "waf_ip_group_delete": {"name"},
	"waf_server_policy_add":    {"name", "enable", "traffic-log", "mode", "security-policy", "ip-group", "server-environment"},
	"waf_server_policy_modify": {"name", "enable", "traffic-log", "mode", "security-policy", "ip-group", "server-environment"},
	"waf_server_policy_delete": {"name"}, "waf_url_rewrite_show_name": {"security-policy"},
	"waf_user_policy_delete": {"security-policy", "name"}, "waf_defence_policy_show": {"security-policy"}, "waf_rule_action_show_ruletype": {"security-policy"},
}

func jsonString(s string) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}
func orderedForm(values url.Values, fields []string, prefix string) (string, map[string]string) {
	var b strings.Builder
	b.WriteByte('{')
	suffix := ""
	if prefix != "" {
		suffix = "]"
	}
	record := map[string]string{}
	for i, key := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		value := values.Get(prefix + key + suffix)
		record[key] = value
		b.WriteString(jsonString(key))
		b.WriteByte(':')
		b.WriteString(jsonString(value))
	}
	b.WriteByte('}')
	return b.String(), record
}
func signedCommand(values url.Values) (string, string, map[string]string) {
	for name, fields := range commandOrder {
		lookup := "commands[0][" + name + "]"
		if len(fields) > 0 {
			lookup += "[" + fields[0] + "]"
		}
		if _, found := values[lookup]; !found {
			continue
		}
		if len(fields) == 0 {
			return "[{" + jsonString(name) + ":\"\"}]", name, map[string]string{}
		}
		args, record := orderedForm(values, fields, "commands[0]["+name+"][")
		return "[{" + jsonString(name) + ":" + args + "}]", name, record
	}
	return "", "", nil
}
func signedParameters(r *http.Request) (string, string, map[string]string) {
	if !strings.HasPrefix(r.URL.Path, "/SE/") {
		return signedCommand(r.Form)
	}
	orders := map[string][]string{
		"/SE/Security/userDefinedAdd/":  {"security_policy", "name", "enable", "level", "processPhase", "action_type", "action_data", "logInfo", "conditionList1"},
		"/SE/Security/userDefinedEdit/": {"security_policy", "name", "enable", "level", "processPhase", "action_type", "action_data", "logInfo", "conditionList1"},
		"/SE/builtRule/showList/":       {"security_policy", "rule_type", "page", "rows"},
		"/SE/builtRule/searchList/":     {"security_policy", "rule_type", "attack_type", "conditionQuery", "page", "rows"},
	}
	fields, found := orders[r.URL.Path]
	if !found {
		return "", "", nil
	}
	serialized, record := orderedForm(r.Form, fields, "")
	return serialized, r.URL.Path, record
}
func (s *server) signedWAF(w http.ResponseWriter, r *http.Request) {
	serialized, command, record := signedParameters(r)
	contract, known := signedResources[command]
	if !known || r.Method != contract.method || r.URL.Path != contract.path || !validSignedFields(r.Form, command) {
		reject(w, 400)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/home/") && r.Form.Get("errorMode") != "1" {
		reject(w, 400)
		return
	}
	if !s.validSignature(r, serialized) {
		reject(w, 403)
		return
	}
	s.token++
	s.resourceResponse(w, contract, record, false)
}
func (s *server) reusable(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		reject(w, 405)
		return
	}
	if r.URL.Path == "/api/v1/get_miks" {
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Set-Cookie", "PHPSESSID="+s.credential+"-sid; Path=/")
		_, _ = io.WriteString(w, base64.StdEncoding.EncodeToString([]byte(testKey)))
		return
	}
	if r.Header.Get("Cookie") != "PHPSESSID="+s.credential+"-sid" {
		reject(w, 401)
		return
	}
	if r.URL.Path == "/api/v1/login" {
		if r.ParseForm() != nil || r.Form.Get("name") != "demo" || r.Form.Get("password") != encrypt(s.credential, testKey, testKey, false, false) {
			reject(w, 401)
			return
		}
		s.active = true
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "ok?"+s.credential+"-reusable")
		return
	}
	var input struct {
		Token    string                         `json:"token"`
		Commands []map[string]map[string]string `json:"commands"`
	}
	if json.NewDecoder(r.Body).Decode(&input) != nil || input.Token != s.credential+"-reusable" || len(input.Commands) != 1 {
		reject(w, 403)
		return
	}
	if len(input.Commands[0]) != 1 {
		reject(w, 400)
		return
	}
	for command, args := range input.Commands[0] {
		contract, known := reusableResources[command]
		if !known || contract.path != r.URL.Path || contract.method != r.Method {
			reject(w, 400)
			return
		}
		s.resourceResponse(w, contract, args, true)
	}
}
