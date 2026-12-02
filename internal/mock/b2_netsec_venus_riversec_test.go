package mock_test

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/expr"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

const b2Venus = "waf/venus-maf"
const b2River = "waf/riversec-waf-v26-03"

func b2VRDevice(t *testing.T, id string, h http.Handler) (*executor.Executor, executor.Device) {
	t.Helper()
	p, r := pkgspec.Load(filepath.Join("../../packages", id))
	require.Empty(t, r.Errors, r.String())
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	policy, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.1/32"}})
	require.NoError(t, err)
	e := executor.New(executor.Options{Egress: policy})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "tls_verify": false, "username": "demo", "device_type": "api", "auth_token": "CMCC_NFV", "token_id": "fake-river-id"}, Secret: map[string]any{"password": "fake-vr-password", "authorization": "fake-vr-password-session", "token_value": "fake-vr-password"}}
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestB2VRInventory(t *testing.T) {
	for _, tc := range []struct {
		id       string
		n        int
		excluded string
	}{{b2Venus, 4, "UploadCustomSensitiveWords"}, {b2River, 30, "UpgradeCluster"}} {
		t.Run(tc.id, func(t *testing.T) {
			p, r := pkgspec.Load(filepath.Join("../../packages", tc.id))
			require.Empty(t, r.Errors, r.String())
			require.GreaterOrEqual(t, len(p.Operations), tc.n)
			for _, f := range []string{"operations/main.yaml", "interfaces.yaml"} {
				b, err := os.ReadFile(filepath.Join("../../packages", tc.id, f))
				require.NoError(t, err)
				require.NotContains(t, string(b), tc.excluded)
			}
			b, err := os.ReadFile(filepath.Join("../../packages", tc.id, "README.md"))
			require.NoError(t, err)
			require.Contains(t, string(b), "不支持的方法")
			require.Contains(t, string(b), "#"+tc.excluded)
		})
	}
}
func TestB2VenusWire(t *testing.T) {
	var got []string
	e, d := b2VRDevice(t, b2Venus, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3/login" {
			var b map[string]string
			require.NoError(t, json.NewDecoder(r.Body).Decode(&b))
			sum := sha256.Sum256([]byte("fake-vr-password"))
			require.Equal(t, map[string]string{"username": "demo", "password": hex.EncodeToString(sum[:])}, b)
			io.WriteString(w, `{"code":0,"data":{"authorization":"new-sensitive-auth"}}`)
			return
		}
		require.Equal(t, "fake-vr-password-session", r.Header.Get("Authorization"))
		require.Equal(t, "api", r.Header.Get("device-type"))
		require.Equal(t, "CMCC_NFV", r.Header.Get("auth-token"))
		if r.Method == "GET" {
			require.Equal(t, "1000000", r.URL.Query().Get("page"))
			require.Equal(t, "10", r.URL.Query().Get("pageSize"))
			io.WriteString(w, `{"code":0,"data":{"list":[],"total":0}}`)
			return
		}
		var body any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.Equal(t, []any{map[string]any{"id": float64(7), "name": "test"}}, body)
		io.WriteString(w, `{"code":0}`)
	}))
	out, err := e.Invoke(context.Background(), d, "health.login", map[string]any{})
	require.NoError(t, err)
	b, _ := json.Marshal(out)
	require.NotContains(t, string(b), "new-sensitive-auth")
	_, err = e.Invoke(context.Background(), d, "sites.list", map[string]any{"page": float64(1000000), "page_size": float64(10)})
	require.NoError(t, err)
	_, err = e.Invoke(context.Background(), d, "sites.delete", map[string]any{"id": 7, "name": "test"})
	require.NoError(t, err)
	require.Equal(t, []string{"POST /api/v3/login", "GET /api/v3/protect/vs/find", "POST /api/v3/protect/vs/delete"}, got)
}
func b2VRVerifySignature(t *testing.T, r *http.Request, body []byte) {
	t.Helper()
	q := r.URL.Query()
	signature := q.Get("signature")
	ts, nonce, id := q.Get("timestamp"), q.Get("nonce"), q.Get("tokenid")
	require.NotEmpty(t, ts)
	require.NotEmpty(t, nonce)
	require.Equal(t, "fake-river-id", id)
	for _, k := range []string{"signature", "timestamp", "nonce", "tokenid"} {
		q.Del(k)
	}
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	encode := func(s string) string {
		return strings.ReplaceAll(strings.ReplaceAll(url.QueryEscape(s), "+", "%20"), "~", "%7E")
	}
	parts := []string{}
	for _, k := range keys {
		parts = append(parts, encode(k)+"="+encode(q.Get(k)))
	}
	signedBody := body
	if r.Method == "GET" || r.Method == "DELETE" {
		signedBody = nil
	}
	digest := md5.Sum(signedBody)
	canonical := strings.Join([]string{r.Method, r.URL.EscapedPath(), strings.Join(parts, "&"), ts, nonce, id, hex.EncodeToString(digest[:])}, "\n")
	mac := hmac.New(sha256.New, []byte("fake-vr-password"))
	mac.Write([]byte(canonical))
	require.Equal(t, hex.EncodeToString(mac.Sum(nil)), signature)
}
func TestB2RiverNativeWire(t *testing.T) {
	cases := []struct {
		op, method, path string
		input, body      map[string]any
		query            string
	}{
		{"blacklist.status", "GET", "/api/v1/ip_black_list/switch", nil, nil, ""},
		{"blacklist.set_status", "POST", "/api/v1/ip_black_list/switch", map[string]any{"status": "on"}, map[string]any{"value": "on"}, ""},
		{"blacklist.get", "GET", "/api/v1/ip_black_list", nil, nil, ""},
		{"blacklist.set", "POST", "/api/v1/ip_black_list", map[string]any{"items": []any{"192.0.2.2/32"}}, map[string]any{"items": []any{"192.0.2.2/32"}}, ""},
		{"blacklist.add", "PUT", "/api/v1/ip_black_list", map[string]any{"items": []any{"192.0.2.2/32"}}, map[string]any{"items": []any{"192.0.2.2/32"}}, ""},
		{"blacklist.clear", "DELETE", "/api/v1/ip_black_list", nil, nil, ""},
		{"blacklist.block", "PUT", "/api/v1/ip_black_list", map[string]any{"items": []any{"192.0.2.2/32"}}, map[string]any{"items": []any{"192.0.2.2/32"}}, ""},
		{"blacklist.unblock_replace", "POST", "/api/v1/ip_black_list", map[string]any{"remaining_items": []any{"192.0.2.3/32"}}, map[string]any{"items": []any{"192.0.2.3/32"}}, ""},
		{"blacklist.unblock_clear", "DELETE", "/api/v1/ip_black_list", nil, nil, ""},
		{"sites.list", "GET", "/api/v1/protected_sites", nil, nil, ""},
		{"sites.get", "GET", "/api/v1/protected_sites/site-1", map[string]any{"id": "site-1"}, nil, ""},
		{"sites.update", "PUT", "/api/v1/protected_sites/site-1", map[string]any{"id": "site-1", "config": map[string]any{"name": "changed"}}, map[string]any{"name": "changed"}, ""},
		{"sites.delete", "DELETE", "/api/v1/protected_sites/site-1", map[string]any{"id": "site-1"}, nil, ""},
		{"sites.batch_update", "PUT", "/api/v1/batch_protected_sites", map[string]any{"site_list": []any{"site-1"}, "config": map[string]any{"protection_mode": "monitor"}}, map[string]any{"site_list": []any{"site-1"}, "config": map[string]any{"protection_mode": "monitor"}}, ""},
		{"cluster.sso", "GET", "/api/v1/rcm/sso_token", map[string]any{"username": "demo"}, nil, "username=demo"},
		{"cluster.info", "GET", "/api/v1/rcm/cluster_info", nil, nil, ""},
		{"cluster.rollback", "GET", "/api/v1/rcm/rollback", nil, nil, ""},
		{"editor.status", "GET", "/api/v1/ubbv2/manual_rule/switch", nil, nil, ""},
		{"editor.set_status", "POST", "/api/v1/ubbv2/manual_rule/switch", map[string]any{"status": "off"}, map[string]any{"status": "off"}, ""},
		{"rules.web", "POST", "/api/v1/ubbv2/manual_rule/web", map[string]any{"manual_rule": "fake-rule"}, map[string]any{"manual_rule": "fake-rule"}, ""},
		{"rules.app", "POST", "/api/v1/ubbv2/manual_rule/app", map[string]any{"manual_rule": "fake-rule"}, map[string]any{"manual_rule": "fake-rule"}, ""},
		{"rules.status", "GET", "/api/v1/ubbv2/rule/switch", map[string]any{"id": "rule-1"}, nil, "id=rule-1"},
		{"rules.set_status", "POST", "/api/v1/ubbv2/rule/switch", map[string]any{"id": "rule-1", "status": "on"}, map[string]any{"id": "rule-1", "status": "on"}, ""},
		{"resources.upload", "POST", "/api/v1/ubbv2/resource_file", map[string]any{"file_name": "example.list", "type": "list", "file_content": "192.0.2.2\n"}, map[string]any{"file_name": "example.list", "type": "list", "file_content": "192.0.2.2"}, ""},
		{"apis.list", "GET", "/api/v1/abd/api", nil, nil, ""},
		{"apis.delete", "DELETE", "/api/v1/abd/api", map[string]any{"api_id": "api-1"}, nil, "api_id=api-1"},
		{"apis.ignore", "PUT", "/api/v1/abd/ignore_api", map[string]any{"api_id": "api-1"}, map[string]any{"api_id": "api-1"}, ""},
		{"apis.set_online", "POST", "/api/v1/abd/api_online", map[string]any{"id": "api-1", "status": "off"}, map[string]any{"id": "api-1", "status": "off"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.op, func(t *testing.T) {
			calls := 0
			e, d := b2VRDevice(t, b2River, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				require.Equal(t, tc.method, r.Method)
				require.Equal(t, tc.path, r.URL.Path)
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				b2VRVerifySignature(t, r, body)
				if tc.body != nil {
					var actual map[string]any
					require.NoError(t, json.Unmarshal(body, &actual))
					require.Equal(t, tc.body, actual)
				} else {
					require.Empty(t, body)
				}
				q := r.URL.Query()
				for _, k := range []string{"timestamp", "nonce", "tokenid", "signature"} {
					q.Del(k)
				}
				require.Equal(t, tc.query, q.Encode())
				io.WriteString(w, `{"err_no":0,"items":[],"sites":[],"api_list":[],"status":"off","added_number":1,"total_number":1,"invalid_ip":[],"url":"https://example.invalid/sso?token=new-sensitive-token"}`)
			}))
			in := tc.input
			if in == nil {
				in = map[string]any{}
			}
			out, err := e.Invoke(context.Background(), d, tc.op, in)
			require.NoError(t, err)
			require.Equal(t, 1, calls)
			if tc.op == "cluster.sso" {
				b, _ := json.Marshal(out)
				require.NotContains(t, string(b), "new-sensitive-token")
			}
		})
	}
}
func TestB2VRNativeErrorsAndSchema(t *testing.T) {
	for _, id := range []string{b2Venus, b2River} {
		for _, response := range []string{`{"code":9,"err_no":10}`, `{"unexpected":true}`} {
			t.Run(id+response, func(t *testing.T) {
				e, d := b2VRDevice(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, response) }))
				_, err := e.Invoke(context.Background(), d, "sites.list", map[string]any{})
				require.Error(t, err)
			})
		}
	}
	e, d := b2VRDevice(t, b2River, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("invalid input reached upstream") }))
	for _, tc := range []struct {
		op string
		in map[string]any
	}{{"sites.get", map[string]any{"id": "../../rcm/rollback"}}, {"sites.list", map[string]any{"action": "delete"}}, {"resources.upload", map[string]any{"file_name": "../evil", "type": "list", "file_content": "x"}}, {"sites.update", map[string]any{"id": "site-1", "config": map[string]any{}}}, {"blacklist.set_status", map[string]any{"status": "anything"}}} {
		_, err := e.Invoke(context.Background(), d, tc.op, tc.in)
		require.Error(t, err)
	}
}
func TestB2VRBadCredentials(t *testing.T) {
	for _, id := range []string{b2Venus, b2River} {
		t.Run(id, func(t *testing.T) {
			h, err := mock.New(id, mock.Options{Credential: "fake-vr-password"})
			require.NoError(t, err)
			e, d := b2VRDevice(t, id, h)
			d.Secret["authorization"] = "bad"
			d.Secret["token_value"] = "bad"
			_, err = e.Invoke(context.Background(), d, "sites.list", map[string]any{})
			require.Error(t, err)
		})
	}
}

func b2VRInvoke(t *testing.T, e *executor.Executor, d executor.Device, op string, input map[string]any) executor.Result {
	t.Helper()
	out, err := e.Invoke(context.Background(), d, op, input)
	require.NoError(t, err)
	return out
}
func b2VRMap(t *testing.T, out executor.Result) map[string]any {
	t.Helper()
	b, err := json.Marshal(out.Data)
	require.NoError(t, err)
	var data map[string]any
	require.NoError(t, json.Unmarshal(b, &data))
	return data
}
func b2VRSite() map[string]any {
	return map[string]any{"type": "domain", "site": "example.test", "protocol": "http", "port": 80, "protection_mode": "intercept", "upstream": map[string]any{"protocol": "http", "upstream_list": []any{map[string]any{"enable": true, "ip": "192.0.2.10", "port": 8080}}}, "name": "original"}
}
func TestB2RiverStateAndIdentity(t *testing.T) {
	h, err := mock.New(b2River, mock.Options{Credential: "fake-vr-password"})
	require.NoError(t, err)
	e, d := b2VRDevice(t, b2River, h)
	require.Empty(t, b2VRMap(t, b2VRInvoke(t, e, d, "sites.list", map[string]any{}))["sites"])
	first := b2VRMap(t, b2VRInvoke(t, e, d, "sites.create", b2VRSite()))["id"].(string)
	next := b2VRSite()
	next["site"] = "second.test"
	next["name"] = "original"
	second := b2VRMap(t, b2VRInvoke(t, e, d, "sites.create", next))["id"].(string)
	require.NotEqual(t, first, second)
	b2VRInvoke(t, e, d, "sites.update", map[string]any{"id": first, "config": map[string]any{"name": "changed"}})
	one := b2VRMap(t, b2VRInvoke(t, e, d, "sites.get", map[string]any{"id": first}))
	require.Equal(t, "changed", one["name"])
	require.Equal(t, "intercept", one["protection_mode"])
	require.Equal(t, "example.test", one["site"])
	require.NotEmpty(t, one["upstream"])
	two := b2VRMap(t, b2VRInvoke(t, e, d, "sites.get", map[string]any{"id": second}))
	require.Equal(t, "original", two["name"])
	b2VRInvoke(t, e, d, "sites.batch_update", map[string]any{"site_list": []any{first}, "config": map[string]any{"protection_mode": "monitor"}})
	require.Equal(t, "monitor", b2VRMap(t, b2VRInvoke(t, e, d, "sites.get", map[string]any{"id": first}))["protection_mode"])
	require.Equal(t, "intercept", b2VRMap(t, b2VRInvoke(t, e, d, "sites.get", map[string]any{"id": second}))["protection_mode"])
	_, err = e.Invoke(context.Background(), d, "sites.update", map[string]any{"id": "missing", "config": map[string]any{"name": "no"}})
	require.Error(t, err)
	b2VRInvoke(t, e, d, "sites.delete", map[string]any{"id": first})
	_, err = e.Invoke(context.Background(), d, "sites.get", map[string]any{"id": first})
	require.Error(t, err)
	require.Len(t, b2VRMap(t, b2VRInvoke(t, e, d, "sites.list", map[string]any{}))["sites"], 1)
	b2VRInvoke(t, e, d, "blacklist.set", map[string]any{"items": []any{"192.0.2.1"}})
	b2VRInvoke(t, e, d, "blacklist.block", map[string]any{"items": []any{"2001:db8::1"}})
	require.ElementsMatch(t, []any{"192.0.2.1/32", "2001:db8::1/128"}, b2VRMap(t, b2VRInvoke(t, e, d, "blacklist.get", map[string]any{}))["items"])
	_, err = e.Invoke(context.Background(), d, "blacklist.block", map[string]any{"items": []any{"192.0.2.1"}})
	require.Error(t, err)
	b2VRInvoke(t, e, d, "blacklist.unblock_replace", map[string]any{"remaining_items": []any{"2001:db8::1/128"}})
	require.Equal(t, []any{"2001:db8::1/128"}, b2VRMap(t, b2VRInvoke(t, e, d, "blacklist.get", map[string]any{}))["items"])
	b2VRInvoke(t, e, d, "blacklist.unblock_clear", map[string]any{})
	require.Empty(t, b2VRMap(t, b2VRInvoke(t, e, d, "blacklist.get", map[string]any{}))["items"])
}
func TestB2RiverAPIState(t *testing.T) {
	h, err := mock.New(b2River, mock.Options{Credential: "fake-vr-password"})
	require.NoError(t, err)
	e, d := b2VRDevice(t, b2River, h)
	for _, name := range []string{"one", "two"} {
		b2VRInvoke(t, e, d, "apis.add", map[string]any{"api_name": name, "group_name": "default", "method": "GET", "port": 80, "host": "example.test", "api_endpoint": "/" + name, "match_sub_path": "false"})
	}
	list := b2VRMap(t, b2VRInvoke(t, e, d, "apis.list", map[string]any{}))["api_list"].([]any)
	require.Len(t, list, 2)
	first := list[0].(map[string]any)["id"].(string)
	second := list[1].(map[string]any)["id"].(string)
	b2VRInvoke(t, e, d, "apis.set_online", map[string]any{"id": first, "status": "off"})
	b2VRInvoke(t, e, d, "apis.ignore", map[string]any{"api_id": first})
	list = b2VRMap(t, b2VRInvoke(t, e, d, "apis.list", map[string]any{}))["api_list"].([]any)
	require.Equal(t, false, list[0].(map[string]any)["online_status"])
	require.NotContains(t, list[0].(map[string]any), "ignored")
	require.Equal(t, true, list[1].(map[string]any)["online_status"])
	b2VRInvoke(t, e, d, "apis.delete", map[string]any{"api_id": first})
	list = b2VRMap(t, b2VRInvoke(t, e, d, "apis.list", map[string]any{}))["api_list"].([]any)
	require.Len(t, list, 1)
	require.Equal(t, second, list[0].(map[string]any)["id"])
	_, err = e.Invoke(context.Background(), d, "apis.ignore", map[string]any{"api_id": first})
	require.Error(t, err)
}
func TestB2VenusStateAndLogin(t *testing.T) {
	h, err := mock.New(b2Venus, mock.Options{Credential: "fake-vr-password"})
	require.NoError(t, err)
	e, d := b2VRDevice(t, b2Venus, h)
	b2VRInvoke(t, e, d, "health.login", map[string]any{})
	d.Secret["password"] = "wrong"
	_, err = e.Invoke(context.Background(), d, "health.login", map[string]any{})
	require.Error(t, err)
	d.Secret["password"] = "fake-vr-password"
	for _, name := range []string{"one", "two"} {
		b2VRInvoke(t, e, d, "sites.create", map[string]any{"name": name, "ip": "192.0.2.10", "port": 80, "server_name": []any{name + ".test"}, "upstream": map[string]any{"http_type": "http", "load_balance_algo": "round_robin", "server_addr": []any{map[string]any{"ip": "192.0.2.11", "port": 8080}}}})
	}
	data := b2VRMap(t, b2VRInvoke(t, e, d, "sites.list", map[string]any{"page": 1, "page_size": 1}))
	require.Equal(t, float64(2), data["total"])
	require.Len(t, data["list"], 1)
	first := data["list"].([]any)[0].(map[string]any)
	require.Equal(t, "one", first["name"])
	b2VRInvoke(t, e, d, "sites.delete", map[string]any{"id": first["id"], "name": "one"})
	data = b2VRMap(t, b2VRInvoke(t, e, d, "sites.list", map[string]any{}))
	require.Len(t, data["list"], 1)
	require.Equal(t, "two", data["list"].([]any)[0].(map[string]any)["name"])
	_, err = e.Invoke(context.Background(), d, "sites.delete", map[string]any{"id": first["id"], "name": "one"})
	require.Error(t, err)
}
func TestB2VRUnknownRoutesAndTampering(t *testing.T) {
	for _, id := range []string{b2Venus, b2River} {
		t.Run(id, func(t *testing.T) {
			h, err := mock.New(id, mock.Options{Credential: "fake-vr-password"})
			require.NoError(t, err)
			e, d := b2VRDevice(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { r.URL.Path = "/unexpected"; h.ServeHTTP(w, r) }))
			_, err = e.Invoke(context.Background(), d, "sites.list", map[string]any{})
			require.Error(t, err)
		})
	}
	h, err := mock.New(b2River, mock.Options{Credential: "fake-vr-password"})
	require.NoError(t, err)
	e, d := b2VRDevice(t, b2River, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		q.Set("username", "other")
		r.URL.RawQuery = q.Encode()
		h.ServeHTTP(w, r)
	}))
	_, err = e.Invoke(context.Background(), d, "cluster.sso", map[string]any{"username": "demo"})
	require.Error(t, err)
}

func TestB2RiverPartialUpstreamUpdate(t *testing.T) {
	e, d := b2VRDevice(t, b2River, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.JSONEq(t, `{"upstream":{"load_balance":"round_robin"}}`, string(body))
		b2VRVerifySignature(t, r, body)
		io.WriteString(w, `{"err_no":0}`)
	}))
	_, err := e.Invoke(context.Background(), d, "sites.update", map[string]any{"id": "site-1", "config": map[string]any{"upstream": map[string]any{"load_balance": "round_robin"}}})
	require.NoError(t, err)
}
func TestB2VenusNativeTextSuccess(t *testing.T) {
	createInput := map[string]any{"name": "test-site", "ip": "192.0.2.10", "port": 80, "server_name": []any{"example.test"}, "upstream": map[string]any{"server_addr": []any{map[string]any{"ip": "192.0.2.11", "port": 8080}}}}
	for _, op := range []string{"sites.create", "sites.delete"} {
		for _, tc := range []struct {
			name, body string
			success    bool
		}{{"exact", "success", true}, {"newline", "success\n", true}, {"padded_uppercase", " SUCCESS ", true}, {"real_failure", "failed\n", false}} {
			t.Run(op+"/"+tc.name, func(t *testing.T) {
				calls := 0
				e, d := b2VRDevice(t, b2Venus, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls++
					w.Header().Set("Content-Type", "text/plain")
					_, _ = io.WriteString(w, tc.body)
				}))
				input := map[string]any{"id": 7}
				if op == "sites.create" {
					input = createInput
				}
				out, err := e.Invoke(context.Background(), d, op, input)
				if tc.success {
					require.NoError(t, err)
					require.Equal(t, 200, out.Status)
				} else {
					require.ErrorContains(t, err, "SF_UPSTREAM_ERROR")
				}
				require.Equal(t, 1, calls)
			})
		}
	}
}

func TestB2RiverSignatureLiteralGoldens(t *testing.T) {
	for _, tc := range []struct {
		op, signature string
		in            map[string]any
	}{
		{"rules.status", "950aa605243c606b3ab3603b38b74b55ee7ceb31b27da4108e13bcd900e2b916", map[string]any{"id": "rule-1"}},
		{"blacklist.set_status", "8ed03de4e2d1c4c9dc7d7eceec8d344ec3e1dcdf3b3898befecfce049d6d79c9", map[string]any{"status": "on"}},
	} {
		t.Run(tc.op, func(t *testing.T) {
			_, d := b2VRDevice(t, b2River, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, tc.signature, r.URL.Query().Get("signature"))
				io.WriteString(w, `{"err_no":0,"status":"off"}`)
			}))
			policy, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.1/32"}})
			require.NoError(t, err)
			e := executor.New(executor.Options{Egress: policy, Expressions: expr.New(expr.Options{Now: func() time.Time { return time.Unix(1700000000, 0).UTC() }, UUID: func() string { return "00000000-0000-4000-8000-000000000001" }})})
			t.Cleanup(e.Close)
			b2VRInvoke(t, e, d, tc.op, tc.in)
		})
	}
}
func TestB2VRReadCapabilitiesAndFreshDemo(t *testing.T) {
	defs := map[string]mock.Definition{}
	for _, d := range mock.List() {
		defs[d.ID] = d
	}
	require.Nil(t, defs[b2Venus].Demo)
	for _, credential := range []string{"fake-fresh-one", "fake-fresh-two"} {
		h, err := mock.New(b2River, mock.Options{Credential: credential})
		require.NoError(t, err)
		e, d := b2VRDevice(t, b2River, h)
		demo := defs[b2River].Demo
		require.NotNil(t, demo)
		require.True(t, demo.Probe)
		require.Equal(t, "b2-netsec-demo", demo.Labels["site"])
		d.Config, d.Secret = demo.Credentials(d.PackageRef, d.Config["base_url"].(string), credential)
		d.Config["tls_verify"] = false
		require.Equal(t, credential, d.Secret["token_value"])
		for k, v := range d.Config {
			if strings.Contains(k, "verified") || strings.Contains(k, "enforced") || strings.Contains(k, "managed") {
				require.NotEqual(t, true, v)
			}
		}
		out := b2VRInvoke(t, e, d, d.PackageRef.Probe.Operation, d.PackageRef.Probe.Input)
		require.Empty(t, b2VRMap(t, out)["sites"])
		result, err := runner.New(e).Execute(context.Background(), d, "x-riversec.sites.read", map[string]any{}, 0)
		require.NoError(t, err)
		b, _ := json.Marshal(result.Data)
		require.JSONEq(t, `{"sites":[]}`, string(b))
	}
	h, err := mock.New(b2Venus, mock.Options{Credential: "fake-vr-password"})
	require.NoError(t, err)
	e, d := b2VRDevice(t, b2Venus, h)
	result, err := runner.New(e).Execute(context.Background(), d, "x-venus.sites.read", map[string]any{}, 0)
	require.NoError(t, err)
	b, _ := json.Marshal(result.Data)
	require.JSONEq(t, `{"page":1,"pageSize":1,"total":0,"items":[]}`, string(b))
	for _, tc := range []struct{ id, op string }{{b2Venus, "health.login"}, {b2River, "cluster.sso"}, {b2River, "cluster.rollback"}} {
		p, r := pkgspec.Load(filepath.Join("../../packages", tc.id))
		require.Empty(t, r.Errors)
		op, ok := p.Operation(tc.op)
		require.True(t, ok)
		require.Equal(t, "mutation", op.Kind)
		require.Equal(t, "L2", op.Risk)
		require.False(t, op.Idempotent)
	}
}
func TestB2VRCreateNativeBodies(t *testing.T) {
	e, d := b2VRDevice(t, b2River, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		b2VRVerifySignature(t, r, b)
		if r.URL.Path == "/api/v1/protected_sites" {
			require.JSONEq(t, `{"type":"domain","site":"example.test","protocol":"http","port":80,"protection_mode":"intercept","upstream":{"protocol":"http","upstream_list":[{"enable":true,"ip":"192.0.2.10","port":8080}]},"name":"original"}`, string(b))
			io.WriteString(w, `{"err_no":0,"id":"site-1"}`)
			return
		}
		require.Equal(t, "/api/v1/abd/api", r.URL.Path)
		require.JSONEq(t, `{"api_name":"test","group_name":"default","method":"GET","port":80,"host":"example.test","api_endpoint":"/v1","match_sub_path":"false","enable_args":"false","api_max_body_size":1000000,"manual_tags":[]}`, string(b))
		io.WriteString(w, `{"err_no":0}`)
	}))
	b2VRInvoke(t, e, d, "sites.create", b2VRSite())
	b2VRInvoke(t, e, d, "apis.add", map[string]any{"api_name": "test", "group_name": "default", "method": "GET", "port": float64(80), "host": "example.test", "api_endpoint": "/v1", "match_sub_path": "false", "enable_args": "false", "api_max_body_size": float64(1000000)})
	e, d = b2VRDevice(t, b2Venus, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.JSONEq(t, `{"name":"test","description":"desc","enable":0,"http_type":"http","ip":"192.0.2.10","port":80,"server_name":["example.test"],"net_mode":0,"safe_mode":0,"upstream":{"http_type":"http","load_balance_algo":"round_robin","server_addr":[{"ip":"192.0.2.11","port":8080,"weight":0}]}}`, string(b))
		io.WriteString(w, `{"code":0}`)
	}))
	b2VRInvoke(t, e, d, "sites.create", map[string]any{"name": " test ", "description": " desc ", "ip": "192.0.2.10", "port": 80, "server_name": []any{"example.test"}, "upstream": map[string]any{"http_type": "http", "load_balance_algo": "round_robin", "server_addr": []any{map[string]any{"ip": "192.0.2.11", "port": 8080}}}})
}
func TestB2RiverBlockNativeFailureAndSafeUnknownRoute(t *testing.T) {
	for _, body := range []string{`{"err_no":0,"added_number":0,"invalid_ip":[]}`, `{"err_no":0,"added_number":1,"invalid_ip":["192.0.2.2/32"]}`, `{"err_no":0,"added_number":1}`} {
		e, d := b2VRDevice(t, b2River, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, body) }))
		_, err := e.Invoke(context.Background(), d, "blacklist.block", map[string]any{"items": []any{"192.0.2.2"}})
		require.Error(t, err)
	}
	h, err := mock.New(b2River, mock.Options{Credential: "fake-vr-password"})
	require.NoError(t, err)
	req := httptest.NewRequest("GET", "http://example.invalid/unknown?timestamp=1700000000&nonce=fake-nonce&tokenid=fake-river-id", nil)
	sum := md5.Sum(nil)
	canonical := strings.Join([]string{"GET", "/unknown", "", "1700000000", "fake-nonce", "fake-river-id", hex.EncodeToString(sum[:])}, "\n")
	mac := hmac.New(sha256.New, []byte("fake-vr-password"))
	mac.Write([]byte(canonical))
	q := req.URL.Query()
	q.Set("signature", hex.EncodeToString(mac.Sum(nil)))
	req.URL.RawQuery = q.Encode()
	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, req)
	require.Equal(t, 404, recorder.Code)
}

func TestB2VenusNestedNativeDefaults(t *testing.T) {
	e, d := b2VRDevice(t, b2Venus, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&b))
		up := b["upstream"].(map[string]any)
		require.Equal(t, "http", up["http_type"])
		require.Equal(t, "round_robin", up["load_balance_algo"])
		io.WriteString(w, `{"code":0}`)
	}))
	_, err := e.Invoke(context.Background(), d, "sites.create", map[string]any{"name": "test", "ip": "192.0.2.10", "port": 80, "server_name": []any{"example.test"}, "upstream": map[string]any{"server_addr": []any{map[string]any{"ip": "192.0.2.11", "port": 8080}}}})
	require.NoError(t, err)
}

func TestB2VRNativeStringNormalization(t *testing.T) {
	for _, tc := range []struct {
		id, op string
		input  map[string]any
		body   string
		query  string
	}{
		{b2River, "rules.web", map[string]any{"manual_rule": "  fake-rule\n"}, `{"manual_rule":"fake-rule"}`, ""},
		{b2River, "rules.app", map[string]any{"manual_rule": "  fake-rule\n"}, `{"manual_rule":"fake-rule"}`, ""},
		{b2River, "apis.add", map[string]any{"api_name": " test ", "group_name": " default ", "method": " GET ", "port": 80, "host": " example.test ", "api_endpoint": " /v1 ", "match_sub_path": "false"}, `{"api_name":"test","group_name":"default","method":"GET","port":80,"host":"example.test","api_endpoint":"/v1","match_sub_path":"false","manual_tags":[]}`, ""},
		{b2Venus, "sites.delete", map[string]any{"id": 7, "name": " test "}, `[{"id":7,"name":"test"}]`, ""},
		{b2Venus, "sites.list", map[string]any{"name": "  "}, "", "page=1&pageSize=1"},
	} {
		t.Run(tc.id+tc.op, func(t *testing.T) {
			e, d := b2VRDevice(t, tc.id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				if tc.body != "" {
					require.JSONEq(t, tc.body, string(b))
				}
				if tc.query != "" {
					require.Equal(t, tc.query, r.URL.RawQuery)
				}
				if tc.id == b2River {
					b2VRVerifySignature(t, r, b)
				}
				io.WriteString(w, `{"err_no":0,"code":0,"data":{"list":[],"total":0}}`)
			}))
			b2VRInvoke(t, e, d, tc.op, tc.input)
		})
	}
}

func TestB2VRCompleteSourceMethodCoverage(t *testing.T) {
	expected := map[string][]string{
		b2Venus: {"HealthCheck", "CreateSite", "DeleteSite", "ListSites"},
		b2River: {"GetBlacklistStatus", "SetBlacklistStatus", "GetBlacklist", "SetBlacklist", "AddBlacklistItems", "ClearBlacklist", "BlockIP", "UnblockIP", "ListProtectedSites", "CreateProtectedSite", "GetProtectedSite", "UpdateProtectedSite", "DeleteProtectedSite", "BatchUpdateProtectedSites", "GetSSOToken", "GetClusterInfo", "RollbackCluster", "GetEditorStatus", "SetEditorStatus", "UpdateWebRule", "UpdateAppRule", "GetRuleStatus", "SetRuleStatus", "UploadResourceFile", "ListAPIs", "AddAPI", "DeleteAPI", "IgnoreAPI", "SetAPIOnlineStatus"},
	}
	for id, methods := range expected {
		p, r := pkgspec.Load(filepath.Join("../../packages", id))
		require.Empty(t, r.Errors)
		require.Len(t, p.Interfaces, len(p.Operations))
		seen := map[string]bool{}
		for _, o := range p.Operations {
			parts := strings.Split(o.SourceRef, "#")
			require.Len(t, parts, 2)
			require.True(t, strings.HasPrefix(parts[0], "octobus@fe5f59b:services/"))
			seen[parts[1]] = true
			if o.Kind == "mutation" {
				require.Equal(t, "L2", o.Risk)
				require.False(t, o.Idempotent)
			}
		}
		got := []string{}
		for method := range seen {
			got = append(got, method)
		}
		require.ElementsMatch(t, methods, got)
	}
}

func TestB2RiverMockDoesNotInventNativeStatusFields(t *testing.T) {
	h, err := mock.New(b2River, mock.Options{Credential: "fake-vr-password"})
	require.NoError(t, err)
	e, d := b2VRDevice(t, b2River, h)
	b2VRInvoke(t, e, d, "cluster.rollback", map[string]any{})
	data := b2VRMap(t, b2VRInvoke(t, e, d, "cluster.info", map[string]any{}))
	require.NotContains(t, data, "rollback_count")
}

func TestB2VenusNativePageSizeDefault(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input map[string]any
		want  string
	}{
		{"omitted", map[string]any{}, "page=1&pageSize=1"},
		{"explicit", map[string]any{"page": float64(2), "page_size": float64(10)}, "page=2&pageSize=10"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var query string
			e, d := b2VRDevice(t, b2Venus, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query = r.URL.RawQuery
				_, _ = io.WriteString(w, `{"code":0,"data":{"list":[],"total":0}}`)
			}))
			_, err := e.Invoke(context.Background(), d, "sites.list", tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.want, query)
		})
	}
}
