package mock_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

var b2AliyunPackages = []string{"waf/aliyun-waf3", "firewall/aliyun-cloud-firewall", "firewall/aliyun-simple-application-server-firewall"}

func b2AliyunEscape(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }

// Verify independently with Go stdlib, on decoded values from actual wire bytes.
func b2AliyunSignature(method string, values url.Values, key string) string {
	keys := make([]string, 0, len(values))
	for k := range values {
		if k != "Signature" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, b2AliyunEscape(k)+"="+b2AliyunEscape(values.Get(k)))
	}
	mac := hmac.New(sha1.New, []byte(key+"&"))
	_, _ = io.WriteString(mac, method+"&%2F&"+b2AliyunEscape(strings.Join(pairs, "&")))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
func b2AliyunExecutor(t *testing.T, id string, handler http.Handler) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load(filepath.Join("../../packages", id))
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewTLSServer(handler)
	t.Cleanup(s.Close)
	policy, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.1/32"}})
	require.NoError(t, err)
	e := executor.New(executor.Options{Egress: policy, Expressions: expr.New(expr.Options{Now: func() time.Time { return time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC) }, UUID: func() string { return "fake-b2-nonce" }})})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "tls_verify": false, "region_id": "cn-hangzhou", "instance_id": "fake-b2-instance", "access_key_id": "fake-b2-access-id"}, Secret: map[string]any{"access_key_secret": "fake-b2-secret"}}
}
func TestB2AliyunSignedWireAndErrors(t *testing.T) {
	for _, id := range b2AliyunPackages {
		t.Run(id, func(t *testing.T) {
			cases := []struct {
				name, secret string
				code         bool
				wantErr      bool
			}{{"success", "fake-b2-secret", false, false}, {"wrong-key", "fake-b2-wrong-secret", false, true}, {"http200-code", "fake-b2-secret", true, true}}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					var calls int
					e, d := b2AliyunExecutor(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						calls++
						require.NoError(t, r.ParseForm())
						if id == "waf/aliyun-waf3" {
							require.NotEmpty(t, r.Form.Get("Action"))
							require.Equal(t, "fake-b2-access-id", r.Form.Get("AccessKeyId"))
						} else {
							require.Equal(t, "POST", r.Method)
							require.NotEmpty(t, r.Header.Get("X-Acs-Action"))
							require.Empty(t, r.Form.Get("Signature"))
						}
						w.Header().Set("Content-Type", "application/json")
						valid := b2AliyunSignature(r.Method, r.Form, "fake-b2-secret") == r.Form.Get("Signature")
						if id != "waf/aliyun-waf3" {
							valid = b2AliyunACS(r, "", "fake-b2-secret") == r.Header.Get("Authorization")
						}
						if !valid {
							_, _ = io.WriteString(w, `{"Code":"SignatureDoesNotMatch","Message":"rejected"}`)
							return
						}
						if tc.code {
							_, _ = io.WriteString(w, `{"Code":"Forbidden","Message":"rejected"}`)
							return
						}
						_, _ = io.WriteString(w, `{"RequestId":"fake-request","Resources":[],"Acls":[],"FirewallRules":[]}`)
					}))
					d.Secret["access_key_secret"] = tc.secret
					_, err := e.Invoke(context.Background(), d, "native.list", map[string]any{})
					if tc.wantErr {
						require.Error(t, err)
					} else {
						require.NoError(t, err)
					}
					require.Equal(t, 1, calls)
				})
			}
		})
	}
}

func TestB2AliyunNativeInventory(t *testing.T) {
	inventories := map[string][]string{
		"waf/aliyun-waf3":                                    {"native.list", "rules.list", "blacklist.list", "rule.get", "block_ip.create", "whitelist.create", "acl.create", "rule.delete", "metrics.top", "unblock.read", "unblock.modify", "unblock.delete", "templates.list"},
		"firewall/aliyun-cloud-firewall":                     {"native.list", "address_books.list", "address_book.create", "address_book.delete", "internet.list", "internet.create", "internet.update", "internet.delete", "vpcs.list", "vpc.list", "vpc.create", "vpc.update", "vpc.delete", "nat.list", "nat.create", "nat.update", "nat.delete"},
		"firewall/aliyun-simple-application-server-firewall": {"native.list", "rule.create", "rules.create", "rule.modify", "rule.delete", "rules.delete", "rule.enable", "rule.disable"},
	}
	for id, names := range inventories {
		t.Run(id, func(t *testing.T) {
			p, report := pkgspec.Load(filepath.Join("../../packages", id))
			require.Empty(t, report.Errors, report.String())
			for _, name := range names {
				ok := false
				for _, o := range p.Operations {
					if o.ID == name {
						ok = true
					}
				}
				require.True(t, ok, "missing native primitive %s", name)
			}
		})
	}
}

func b2AliyunACS(r *http.Request, body, key string) string {
	digest := sha256.Sum256([]byte(body))
	hash := hex.EncodeToString(digest[:])
	headers := []string{"host", "x-acs-action", "x-acs-content-sha256", "x-acs-date", "x-acs-signature-nonce", "x-acs-version"}
	canonical := r.Method + "\n" + r.URL.EscapedPath() + "\n" + strings.ReplaceAll(r.URL.Query().Encode(), "+", "%20") + "\n"
	for _, k := range headers {
		v := r.Header.Get(k)
		if k == "host" {
			v = r.Host
		}
		canonical += k + ":" + strings.TrimSpace(v) + "\n"
	}
	canonical += "\n" + strings.Join(headers, ";") + "\n" + hash
	d := sha256.Sum256([]byte(canonical))
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = io.WriteString(mac, "ACS3-HMAC-SHA256\n"+hex.EncodeToString(d[:]))
	return "ACS3-HMAC-SHA256 Credential=fake-b2-access-id,SignedHeaders=" + strings.Join(headers, ";") + ",Signature=" + hex.EncodeToString(mac.Sum(nil))
}

func TestB2AliyunAllOperationWire(t *testing.T) {
	for _, id := range b2AliyunPackages {
		t.Run(id, func(t *testing.T) {
			var file struct {
				Cases []struct {
					Name, Operation string
					Input           map[string]any
					Mock            []struct{ Respond struct{ Body map[string]any } }
				}
			}
			raw, err := os.ReadFile(filepath.Join("../../packages", id, "tests/cases/native.yaml"))
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(raw, &file))
			for _, c := range file.Cases {
				if c.Name == "native business error" {
					continue
				}
				t.Run(c.Operation, func(t *testing.T) {
					var calls int
					e, d := b2AliyunExecutor(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						calls++
						body, err := io.ReadAll(r.Body)
						require.NoError(t, err)
						r.Body = io.NopCloser(bytes.NewReader(body))
						require.NoError(t, r.ParseForm())
						for k, v := range c.Input {
							expected := fmt.Sprint(v)
							if number, ok := v.(float64); ok {
								expected = strconv.FormatFloat(number, 'f', -1, 64)
							}
							require.Equal(t, expected, r.Form.Get(k), "native field %s", k)
						}
						if id == "waf/aliyun-waf3" {
							require.Equal(t, b2AliyunSignature(r.Method, r.Form, "fake-b2-secret"), r.Form.Get("Signature"))
							if c.Operation == "block_ip.create" {
								require.Equal(t, "0SVdWACnLilvFrLGqPUfYXhqDm8=", r.Form.Get("Signature"))
							}
							if r.Method == "POST" {
								require.Empty(t, r.URL.RawQuery)
								require.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
								require.Contains(t, string(body), "Signature=")
							}
						} else {
							require.Empty(t, body)
							require.Empty(t, r.Header.Get("Content-Type"))
							require.Equal(t, "POST", r.Method)
							require.Equal(t, b2AliyunACS(r, string(body), "fake-b2-secret"), r.Header.Get("Authorization"))
						}
						w.Header().Set("Content-Type", "application/json")
						require.NoError(t, json.NewEncoder(w).Encode(c.Mock[0].Respond.Body))
					}))
					out, err := e.Invoke(context.Background(), d, c.Operation, c.Input)
					require.NoError(t, err)
					require.Equal(t, c.Mock[0].Respond.Body, out.Data)
					require.Equal(t, 1, calls)
				})
			}
		})
	}
}
func TestB2AliyunRegisteredMockRejectsTampering(t *testing.T) {
	for _, id := range b2AliyunPackages {
		t.Run(id, func(t *testing.T) {
			h, err := mock.New(id, mock.Options{Credential: "fake-b2-secret"})
			require.NoError(t, err)
			for _, change := range []string{"none", "query", "body", "signature"} {
				t.Run(change, func(t *testing.T) {
					e, d := b2AliyunExecutor(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if change == "query" {
							q := r.URL.Query()
							q.Set("Injected", "bad")
							r.URL.RawQuery = q.Encode()
						}
						if change == "body" {
							r.Body = io.NopCloser(strings.NewReader("Injected=bad"))
							r.ContentLength = int64(len("Injected=bad"))
						}
						if change == "signature" {
							if id == "waf/aliyun-waf3" {
								q := r.URL.Query()
								q.Set("Signature", "fake-tampered")
								r.URL.RawQuery = q.Encode()
							} else {
								r.Header.Set("Authorization", "fake-tampered")
							}
						}
						h.ServeHTTP(w, r)
					}))
					_, err := e.Invoke(context.Background(), d, "native.list", map[string]any{})
					if change == "none" {
						require.NoError(t, err)
					} else {
						require.Error(t, err)
					}
				})
			}
		})
	}
}
func TestB2AliyunRejectsAuthenticationOverride(t *testing.T) {
	for _, id := range b2AliyunPackages {
		e, d := b2AliyunExecutor(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("invalid input reached network") }))
		for _, key := range []string{"Action", "Version", "AccessKeyId", "Signature", "Timestamp", "SignatureNonce", "RegionId", "InstanceId", "Authorization"} {
			_, err := e.Invoke(context.Background(), d, "native.list", map[string]any{key: "injected"})
			require.Error(t, err)
		}
	}
}

// Literal vectors calculated independently with Python hashlib/hmac and verified
// using OpenSSL dgst. The expected values are never produced by package helpers.
func TestB2AliyunIndependentGoldenVectors(t *testing.T) {
	v := url.Values{"AccessKeyId": {"fake-b2-access-id"}, "Action": {"CreateDefenseRule"}, "DefenseScene": {"ip_blacklist"}, "Format": {"JSON"}, "InstanceId": {"fake-b2-instance"}, "RegionId": {"cn-hangzhou"}, "Rules": {`[{"name":"演示 space+slash/测试","remoteAddr":["192.0.2.41"],"action":"block","status":1}]`}, "SignatureMethod": {"HMAC-SHA1"}, "SignatureNonce": {"fake-b2-nonce"}, "SignatureVersion": {"1.0"}, "TemplateId": {"7"}, "Timestamp": {"2026-10-08T00:00:00Z"}, "Version": {"2021-10-01"}}
	require.Equal(t, "0SVdWACnLilvFrLGqPUfYXhqDm8=", b2AliyunSignature("POST", v, "fake-b2-secret"))
	r, err := http.NewRequest("POST", "https://example.invalid:443/?CurrentPage=1&PageSize=20&SearchItem=%E6%BC%94%E7%A4%BA%20space%2Bslash%2F%E6%B5%8B%E8%AF%95", nil)
	require.NoError(t, err)
	r.Header.Set("X-Acs-Action", "DescribeAssetList")
	r.Header.Set("X-Acs-Version", "2017-12-07")
	r.Header.Set("X-Acs-Date", "2026-10-08T00:00:00Z")
	r.Header.Set("X-Acs-Signature-Nonce", "fake-b2-nonce")
	r.Header.Set("X-Acs-Content-Sha256", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")
	require.Equal(t, "ACS3-HMAC-SHA256 Credential=fake-b2-access-id,SignedHeaders=host;x-acs-action;x-acs-content-sha256;x-acs-date;x-acs-signature-nonce;x-acs-version,Signature=c85de81048b2c90aacb31e26e86a396b0788276b67f5e761e5ec38171f436a76", b2AliyunACS(r, "", "fake-b2-secret"))
}
func TestB2AliyunDemoFreshCredentialProbes(t *testing.T) {
	defs := map[string]mock.Definition{}
	for _, d := range mock.List() {
		defs[d.ID] = d
	}
	for _, id := range b2AliyunPackages {
		t.Run(id, func(t *testing.T) {
			demo := defs[id].Demo
			require.NotNil(t, demo)
			require.True(t, demo.Probe)
			require.Equal(t, "b2-netsec-demo", demo.Labels["site"])
			for _, credential := range []string{"fake-fresh-b2-credential-one", "fake-fresh-b2-credential-two"} {
				h, err := mock.New(id, mock.Options{Credential: credential})
				require.NoError(t, err)
				e, d := b2AliyunExecutor(t, id, h)
				d.Config, d.Secret = demo.Credentials(d.PackageRef, d.Config["base_url"].(string), credential)
				d.Config["tls_verify"] = false
				require.Equal(t, credential, d.Secret["access_key_secret"])
				public, err := json.Marshal(d.Config)
				require.NoError(t, err)
				require.NotContains(t, string(public), credential)
				for k, v := range d.Config {
					if strings.Contains(k, "verified") || strings.Contains(k, "enforced") || strings.Contains(k, "managed") {
						require.NotEqual(t, true, v)
					}
				}
				op, ok := d.PackageRef.Operation(d.PackageRef.Probe.Operation)
				require.True(t, ok)
				require.Equal(t, "readonly", op.Kind)
				out, err := e.Invoke(context.Background(), d, d.PackageRef.Probe.Operation, d.PackageRef.Probe.Input)
				require.NoError(t, err)
				require.Equal(t, 200, out.Status)
			}
		})
	}
}

func TestB2AliyunMappedReadonlyFields(t *testing.T) {
	for id, expected := range map[string]struct{ field, capability string }{
		"waf/aliyun-waf3":                                    {"Resources", "x-aliyun.waf.resources.read"},
		"firewall/aliyun-cloud-firewall":                     {"Assets", "x-aliyun.cloudfw.assets.read"},
		"firewall/aliyun-simple-application-server-firewall": {"FirewallRules", "x-aliyun.swas.rules.read"},
	} {
		t.Run(id, func(t *testing.T) {
			field := expected.field
			h, err := mock.New(id, mock.Options{Credential: "fake-b2-secret"})
			require.NoError(t, err)
			e, d := b2AliyunExecutor(t, id, h)
			require.GreaterOrEqual(t, len(d.PackageRef.Bindings), 1)
			result, err := runner.New(e).Execute(context.Background(), d, expected.capability, map[string]any{}, 0)
			require.NoError(t, err)
			data, ok := result.Data.(map[string]any)
			require.True(t, ok)
			require.EqualValues(t, 1, data["page"])
			require.EqualValues(t, 20, data["pageSize"])
			require.EqualValues(t, 1, data["total"])
			rows, ok := data["items"].([]any)
			require.True(t, ok)
			require.NotEmpty(t, rows)
			if field == "Assets" {
				row := rows[0].(map[string]any)
				require.Equal(t, "fake-b2-ecs", row["ResourceInstanceId"])
				require.Equal(t, "192.0.2.41", row["InternetAddress"])
				require.NotContains(t, row, "PublicIp")
			}
			for _, op := range d.PackageRef.Operations {
				if op.Kind == "mutation" {
					require.Equal(t, "L2", op.Risk)
					for _, binding := range d.PackageRef.Bindings {
						for _, step := range binding.Steps {
							require.NotEqual(t, op.ID, step.Operation)
						}
					}
				}
			}
		})
	}
}

func TestB2AliyunExplicitPagination(t *testing.T) {
	for _, id := range b2AliyunPackages {
		t.Run(id, func(t *testing.T) {
			page := "PageNumber"
			if id == "firewall/aliyun-cloud-firewall" {
				page = "CurrentPage"
			}
			calls := 0
			e, d := b2AliyunExecutor(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				require.NoError(t, r.ParseForm())
				require.Equal(t, "2", r.Form.Get(page))
				require.Equal(t, "1", r.Form.Get("PageSize"))
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"RequestId":"fake-request","TotalCount":100,"Resources":[],"Assets":[],"FirewallRules":[]}`)
			}))
			_, err := e.Invoke(context.Background(), d, "native.list", map[string]any{page: 2, "PageSize": 1})
			require.NoError(t, err)
			require.Equal(t, 1, calls)
			for _, input := range []map[string]any{{page: 0}, {"PageSize": 0}, {"PageSize": 101}} {
				_, err = e.Invoke(context.Background(), d, "native.list", input)
				require.Error(t, err)
			}
			require.Equal(t, 1, calls)
		})
	}
}

// These inputs deliberately take the REST/offline JSON decoding path (float64),
// not Go integer literals. The expected wire values are literal decimal text.
func TestB2AliyunJSONIntegerWireDecimal(t *testing.T) {
	cases := []struct {
		id, op, patch string
		want          map[string]string
	}{
		{"waf/aliyun-waf3", "metrics.top", `{"StartTime":1700000000,"EndTime":1700003600}`, map[string]string{"StartTime": "1700000000", "EndTime": "1700003600", "Limit": "5"}},
		{"waf/aliyun-waf3", "native.list", `{"PageNumber":10000000,"PageSize":1}`, map[string]string{"PageNumber": "10000000", "PageSize": "1"}},
		{"firewall/aliyun-cloud-firewall", "native.list", `{"CurrentPage":10000000,"PageSize":1}`, map[string]string{"CurrentPage": "10000000", "PageSize": "1"}},
		{"firewall/aliyun-simple-application-server-firewall", "native.list", `{"PageNumber":10000000,"PageSize":1}`, map[string]string{"PageNumber": "10000000", "PageSize": "1"}},
	}
	for _, op := range []string{"internet.create", "internet.update", "vpc.create", "vpc.update", "nat.create", "nat.update"} {
		cases = append(cases, struct {
			id, op, patch string
			want          map[string]string
		}{"firewall/aliyun-cloud-firewall", op, `{"StartTime":1700000000,"EndTime":9007199254740991}`, map[string]string{"StartTime": "1700000000", "EndTime": "9007199254740991"}})
	}
	for _, tc := range cases {
		t.Run(tc.id+"/"+tc.op, func(t *testing.T) {
			input := b2AliyunJSONCaseInput(t, tc.id, tc.op)
			require.NoError(t, json.Unmarshal([]byte(tc.patch), &input))
			b2AliyunAssertDecimalWire(t, tc.id, tc.op, input, tc.want)
		})
	}
}
func b2AliyunJSONCaseInput(t *testing.T, id, op string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../packages", id, "tests/cases/native.yaml"))
	require.NoError(t, err)
	var file struct {
		Cases []struct {
			Operation string
			Input     map[string]any
		}
	}
	require.NoError(t, json.Unmarshal(raw, &file))
	for _, c := range file.Cases {
		if c.Operation == op {
			return c.Input
		}
	}
	t.Fatalf("missing %s", op)
	return nil
}
func b2AliyunAssertDecimalWire(t *testing.T, id, op string, input map[string]any, want map[string]string) {
	t.Helper()
	var values url.Values
	var signatureValid bool
	calls := 0
	e, d := b2AliyunExecutor(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		raw, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(raw))
		_ = r.ParseForm()
		values = r.Form
		signatureValid = b2AliyunSignature(r.Method, r.Form, "fake-b2-secret") == r.Form.Get("Signature")
		if id != "waf/aliyun-waf3" {
			signatureValid = b2AliyunACS(r, string(raw), "fake-b2-secret") == r.Header.Get("Authorization")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"RequestId":"fake-b2-request"}`)
	}))
	_, err := e.Invoke(context.Background(), d, op, input)
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	for k, v := range want {
		require.Equal(t, v, values.Get(k), "%s must use decimal integer text", k)
	}
	require.True(t, signatureValid, "signature must authenticate the actual decimal wire values")
}
func TestB2AliyunMonthlyRepeatDay31Wire(t *testing.T) {
	const id = "firewall/aliyun-cloud-firewall"
	for _, op := range []string{"internet.create", "internet.update", "vpc.create", "vpc.update", "nat.create", "nat.update"} {
		t.Run(op, func(t *testing.T) {
			input := b2AliyunJSONCaseInput(t, id, op)
			require.NoError(t, json.Unmarshal([]byte(`{"RepeatType":"Monthly","RepeatDays.1":31}`), &input))
			b2AliyunAssertDecimalWire(t, id, op, input, map[string]string{"RepeatType": "Monthly", "RepeatDays.1": "31"})
			e, d := b2AliyunExecutor(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("invalid recurrence reached network") }))
			for _, patch := range []string{`{"RepeatType":"Monthly","RepeatDays.1":0}`, `{"RepeatType":"Monthly","RepeatDays.1":32}`, `{"RepeatType":"Weekly","RepeatDays.1":7}`, `{"RepeatType":"Weekly","RepeatDays.1":-1}`} {
				require.NoError(t, json.Unmarshal([]byte(patch), &input))
				_, err := e.Invoke(context.Background(), d, op, input)
				require.Error(t, err)
			}
		})
	}
}
