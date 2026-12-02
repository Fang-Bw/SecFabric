package flocks

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConverted360SessionsWireAndRelogin(t *testing.T) {
	for _, name := range []string{"360_fw_v5_5", "360_waf_v5_5"} {
		t.Run(name, func(t *testing.T) {
			p := convertedAuthPackage(t, name)
			require.Equal(t, "session", p.Connector.Auth.Type)
			waf := strings.Contains(name, "waf")
			var vectors struct {
				WAF []struct{ Input, Base64 string } `json:"waf360Encoding"`
			}
			b, err := os.ReadFile("../../../testdata/flocks-auth-vectors.json")
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(b, &vectors))
			encoding := map[string]string{}
			for _, v := range vectors.WAF {
				encoding[v.Input] = v.Base64
			}
			loginCount, readCount := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == "POST" && r.URL.Path == p.Connector.Auth.Session.Login.Path {
					loginCount++
					var body map[string]any
					assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
					assert.Empty(t, r.Header.Get("Authorization"))
					assert.Empty(t, r.Header.Get("Cookie"))
					if waf {
						assert.Equal(t, map[string]any{"lang": "zh_CN", "username": encoding["fake-user"], "password": encoding["fake-password"]}, body)
						fmt.Fprintf(w, `{"success":true,"result":[{"token":"fake-token-%d","fromrootvsys":1,"role":"admin","vsysId":0,"platform":"fixture"}]}`, loginCount)
					} else {
						assert.Equal(t, map[string]any{"user": "fake-user", "pwd": "fake-password"}, body)
						fmt.Fprintf(w, `{"result":true,"authorization":"fake-token-%d"}`, loginCount)
					}
					return
				}
				readCount++
				if waf {
					assert.Equal(t, `{"filter":"测试"}`, r.URL.Query().Get("query"))
					assert.Equal(t, fmt.Sprintf("username=fake-user; token=fake-token-%d; fromrootvsys=1; role=admin; vsysId=0; platform=fixture", loginCount), r.Header.Get("Cookie"))
				} else {
					assert.Equal(t, fmt.Sprintf("fake-token-%d", loginCount), r.Header.Get("Authorization"))
				}
				if readCount == 1 {
					if waf {
						fmt.Fprint(w, `{"success":false,"exception":{"code":"loginError_1002","message":"expired"}}`)
					} else {
						fmt.Fprint(w, `{"code":"401","message":"expired"}`)
					}
					return
				}
				fmt.Fprint(w, `{"result":true,"success":true,"accepted":true}`)
			}))
			defer server.Close()
			input := map[string]any{}
			for k, v := range p.Probe.Input {
				input[k] = v
			}
			if waf {
				input["query"] = map[string]any{"filter": "测试"}
			}
			_, err = authExecutor(t).Invoke(context.Background(), sessionAuthDevice(p, server.URL), p.Probe.Operation, input)
			require.NoError(t, err)
			require.Equal(t, 2, loginCount)
			require.Equal(t, 2, readCount)
			if waf {
				require.NotNil(t, p.Connector.Auth.Session.Logout)
				require.Equal(t, "DELETE", p.Connector.Auth.Session.Logout.Method)
			}
		})
	}
}

func TestConvertedHuorongMatchesUpstreamVectors(t *testing.T) {
	p := convertedAuthPackage(t, "huorong_edr_v1_0")
	require.Equal(t, "sign", p.Connector.Auth.Type)
	var vectors struct {
		Huorong []struct {
			Name                                  string
			SecretID                              string `json:"secretId"`
			SecretKey                             string `json:"secretKey"`
			Method, Path, BodyText, Authorization string
		}
	}
	b, err := os.ReadFile("../../../testdata/flocks-auth-vectors.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(b, &vectors))
	for _, v := range vectors.Huorong {
		t.Run(v.Name, func(t *testing.T) {
			// Reuse the converted connector and one converted POST operation's input/response;
			// substitute vector path/body to cover signing byte boundaries independently of device semantics.
			cp := *p
			cp.Operations = append(p.Operations[:0:0], p.Operations[0])
			cp.Operations[0].Request.Path = v.Path
			cp.Operations[0].Request.Method = v.Method
			cp.Operations[0].Request.Body = nil
			var body any = map[string]any{}
			if v.BodyText != "" {
				require.NoError(t, json.Unmarshal([]byte(v.BodyText), &body))
				cp.Operations[0].Request.Body = "${input.body}"
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				wire, e := io.ReadAll(r.Body)
				assert.NoError(t, e)
				assert.Equal(t, v.BodyText, string(wire))
				assert.Equal(t, v.Authorization, r.Header.Get("Authorization"))
				assert.Equal(t, "application/json;charset=UTF-8", r.Header.Get("Content-Type"))
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"accepted":true}`)
			}))
			defer server.Close()
			_, err := authExecutor(t).Invoke(context.Background(), executor.Device{ID: v.Name, PackageRef: &cp, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"secret_id": v.SecretID, "secret_key": v.SecretKey}}, cp.Operations[0].ID, map[string]any{"body": body})
			require.NoError(t, err)
		})
	}
}

func TestConverted360WAFCookiesMatchUpstreamVectors(t *testing.T) {
	p := convertedAuthPackage(t, "360_waf_v5_5")
	var vectors struct {
		Cookies []struct {
			Name, Username, Cookie string
			Session                map[string]any
		} `json:"waf360Cookies"`
	}
	b, err := os.ReadFile("../../../testdata/flocks-auth-vectors.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(b, &vectors))
	require.Len(t, vectors.Cookies, 4)
	for _, v := range vectors.Cookies {
		t.Run(v.Name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == "POST" && r.URL.Path == "/rest/api/login" {
					_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": []any{v.Session}})
					return
				}
				assert.Equal(t, v.Cookie, r.Header.Get("Cookie"))
				fmt.Fprint(w, `{"success":true}`)
			}))
			defer server.Close()
			device := sessionAuthDevice(p, server.URL)
			device.Secret["username"] = v.Username
			_, err := authExecutor(t).Invoke(context.Background(), device, p.Probe.Operation, p.Probe.Input)
			require.NoError(t, err)
		})
	}
}

func TestConverted360SessionsRejectIncompleteLogin(t *testing.T) {
	for _, name := range []string{"360_fw_v5_5", "360_waf_v5_5"} {
		t.Run(name, func(t *testing.T) {
			p := convertedAuthPackage(t, name)
			bodies := []string{`{}`, `{"result":true}`, `{"result":true,"authorization":""}`, `{"result":false,"authorization":"fake-token"}`}
			if strings.Contains(name, "waf") {
				bodies = []string{`{}`, `{"success":true,"result":[]}`, `{"success":false,"result":[{"token":"t","fromrootvsys":1,"role":1,"vsysId":0}]}`, `{"success":true,"result":[{"token":"","fromrootvsys":1,"role":1,"vsysId":0}]}`, `{"success":true,"result":[{"token":"t","role":1,"vsysId":0}]}`}
			}
			for i, body := range bodies {
				t.Run(fmt.Sprint(i), func(t *testing.T) {
					calls := 0
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						calls++
						assert.Equal(t, p.Connector.Auth.Session.Login.Path, r.URL.Path)
						w.Header().Set("Content-Type", "application/json")
						fmt.Fprint(w, body)
					}))
					defer server.Close()
					_, err := authExecutor(t).Invoke(context.Background(), sessionAuthDevice(p, server.URL), p.Probe.Operation, p.Probe.Input)
					require.ErrorContains(t, err, "SF_UPSTREAM_AUTH")
					require.Equal(t, 1, calls)
				})
			}
		})
	}
}

func Test360ExpiryConditionsHandleNullAndPythonFalsyFallbacks(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		waf, want  bool
	}{
		{"fw-null", `{"code":null}`, false, false},
		{"fw-false-message", `{"message":false,"msg":"token expired"}`, false, true},
		{"fw-zero-message", `{"message":0,"msg":"authorization expired"}`, false, true},
		{"fw-empty-message", `{"message":[],"error":"TOKEN expired"}`, false, true},
		{"waf-null", `{"exception":{"code":null,"message":null}}`, true, false},
		{"waf-code", `{"exception":{"code":400000005}}`, true, true},
		{"waf-message", `{"exception":{"message":"INVALID LOGIN"}}`, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := fw360Auth()
			if tc.waf {
				a = waf360Auth()
			}
			p, err := expr.New(expr.Options{}).Compile(expr.LoginResponse, a.Session.ReloginWhen)
			require.NoError(t, err)
			var body any
			require.NoError(t, json.Unmarshal([]byte(tc.body), &body))
			v, err := p.Eval(context.Background(), map[string]any{"resp": map[string]any{"status": 200, "body": body}})
			require.NoError(t, err)
			require.Equal(t, tc.want, v)
		})
	}
}
