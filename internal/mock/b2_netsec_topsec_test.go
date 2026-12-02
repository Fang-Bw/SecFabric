package mock_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

var b2TopsecIDs = []string{"firewall/topsec-fw-2u", "firewall/topsec-fw-5u", "firewall/topsec-fw-v3-7-6", "waf/topsec-waf-v3-2294-20238", "waf/topsec-waf-v3-262406-30229"}

func b2TopsecDevice(t *testing.T, id string, h http.Handler) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load(filepath.Join("../../packages", id))
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	policy, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.1/32"}})
	require.NoError(t, err)
	e := executor.New(executor.Options{Egress: policy})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "tls_verify": false, "username": "demo"}, Secret: map[string]any{"password": "fake-topsec-pass", "aes_key": "fake-key-16bytes", "aes_iv": "fake-iv--16bytes", "session_token": "fake-token", "session_secret": "fake-session-secret", "cookie": "SESSID=fake-sid", "user_mark": "fake-mark"}}
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestB2TopsecNativeInventory(t *testing.T) {
	for i, id := range b2TopsecIDs {
		t.Run(id, func(t *testing.T) {
			p, r := pkgspec.Load(filepath.Join("../../packages", id))
			require.Empty(t, r.Errors, r.String())
			require.GreaterOrEqual(t, len(p.Operations), []int{5, 5, 4, 7, 17}[i])
		})
	}
}
func TestB2TopsecLoginFormGolden(t *testing.T) {
	for _, id := range []string{b2TopsecIDs[0], b2TopsecIDs[1], b2TopsecIDs[2], b2TopsecIDs[4]} {
		t.Run(id, func(t *testing.T) {
			var request string
			e, d := b2TopsecDevice(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" {
					request = r.URL.RawQuery
				} else {
					b, _ := io.ReadAll(r.Body)
					request = string(b)
					require.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Set-Cookie", "SESSID=fake-new-session; Path=/")
				_, _ = io.WriteString(w, `{"result":true,"data":{"authid":"new-mark"},"tokens":["new-sensitive-token"],"secret":"new-sensitive-secret"}`)
			}))
			out, err := e.Invoke(context.Background(), d, "login", map[string]any{})
			require.NoError(t, err)
			encoded, _ := json.Marshal(out)
			require.NotContains(t, string(encoded), "sensitive")
			require.NotContains(t, string(encoded), "new-mark")
			expected := map[string]string{
				b2TopsecIDs[0]: "name=demo&password=t3kgqdVoHTc5rMBsLUF%2BJA%3D%3D&pwdlen=16",
				b2TopsecIDs[1]: "name=demo&password=%27t3kgqdVoHTc5rMBsLUF%2BJA%3D%3D%27&pwdlen=16",
				b2TopsecIDs[2]: "name=demo&ngtosAuth=0186d30ecf18672f27579c1c182c55dc&password=b77920a9d5681d3739acc06c2d417e24",
				b2TopsecIDs[4]: "name=demo&ngtosAuth=oCG5cV48sl0Qai%2F7m0zUkQ%3D%3D&password=t3kgqdVoHTc5rMBsLUF%2BJI3nCRljYRgozm2G9sL35Xw%3D",
			}
			require.Equal(t, expected[id], request)
		})
	}
}
func TestB2TopsecBusinessFailuresClosed(t *testing.T) {
	for _, id := range []string{b2TopsecIDs[0], b2TopsecIDs[1], b2TopsecIDs[2], b2TopsecIDs[4]} {
		for _, body := range []string{`{"result":false,"msg":"denied"}`, `eyJyZXN1bHQiOnRydWV9`, `?[0123456789abcdef]?{"result":true}`} {
			t.Run(id+body, func(t *testing.T) {
				e, d := b2TopsecDevice(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, body) }))
				op := "blacklist.add"
				input := map[string]any{"ip": "192.0.2.51"}
				if strings.HasPrefix(id, "waf/") {
					op = "ip_groups.show"
					input = map[string]any{}
				}
				_, err := e.Invoke(context.Background(), d, op, input)
				require.Error(t, err)
			})
		}
	}
}
func TestB2Topsec2294BeforeLoginAndRead(t *testing.T) {
	var paths []string
	e, d := b2TopsecDevice(t, b2TopsecIDs[3], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/api/v1/get_miks":
			require.Equal(t, "POST", r.Method)
			w.Header().Set("Set-Cookie", "PHPSESSID=fake-waf-sid; Path=/")
			_, _ = io.WriteString(w, "ZmFrZS1rZXktMTZieXRlcw==")
		case "/api/v1/login":
			require.Equal(t, "PHPSESSID=fake-waf-sid", r.Header.Get("Cookie"))
			require.NoError(t, r.ParseForm())
			require.Equal(t, "demo", r.Form.Get("name"))
			require.Equal(t, "Flc/cRimyJlfuoz+WsRiCw==", r.Form.Get("password"))
			_, _ = io.WriteString(w, "ok?fake-reusable-token")
		case "/api/v1/ip_group_show":
			require.Equal(t, "text/plain;charset=UTF-8", r.Header.Get("Content-Type"))
			require.Equal(t, "PHPSESSID=fake-waf-sid", r.Header.Get("Cookie"))
			var body map[string]any
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			require.Equal(t, "fake-reusable-token", body["token"])
			_, _ = io.WriteString(w, `{"result":"success","rows":[],"total":0}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	for i := 0; i < 2; i++ {
		out, err := e.Invoke(context.Background(), d, "blacklist.list", map[string]any{})
		require.NoError(t, err)
		require.Equal(t, 200, out.Status)
	}
	require.Equal(t, []string{"/api/v1/get_miks", "/api/v1/login", "/api/v1/ip_group_show", "/api/v1/ip_group_show"}, paths)
}

func TestB2TopsecIndependentMockAndTokenReuse(t *testing.T) {
	for _, id := range []string{b2TopsecIDs[0], b2TopsecIDs[1], b2TopsecIDs[2], b2TopsecIDs[4]} {
		t.Run(id, func(t *testing.T) {
			h, err := mock.New(id, mock.Options{Credential: "fake-topsec-pass"})
			require.NoError(t, err)
			var calls int
			e, d := b2TopsecDevice(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; h.ServeHTTP(w, r) }))
			d.Secret["session_token"] = "fake-topsec-pass-token-0"
			d.Secret["session_secret"] = "fake-topsec-pass-session"
			d.Secret["cookie"] = "SESSID=fake-topsec-pass-sid"
			d.Secret["user_mark"] = "demo"
			op := "blacklist.add"
			input := map[string]any{"ip": "192.0.2.51"}
			if strings.HasPrefix(id, "waf/") {
				op = "ip_groups.show"
				input = map[string]any{}
			}
			_, err = e.Invoke(context.Background(), d, op, input)
			require.NoError(t, err)
			_, err = e.Invoke(context.Background(), d, op, input)
			require.Error(t, err)
			require.Equal(t, 2, calls)
			if !strings.HasPrefix(id, "waf/") {
				d.Secret["session_token"] = "fake-topsec-pass-token-1"
				_, err = e.Invoke(context.Background(), d, "blacklist.delete", input)
				require.NoError(t, err)
				d.Secret["session_token"] = "fake-topsec-pass-token-2"
				_, err = e.Invoke(context.Background(), d, "blacklist.delete", input)
				require.Error(t, err)
			}
		})
	}
}
func TestB2TopsecManualReadDoesNotRetry(t *testing.T) {
	var calls int
	e, d := b2TopsecDevice(t, b2TopsecIDs[4], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(500) }))
	_, err := e.Invoke(context.Background(), d, "ip_groups.show", map[string]any{})
	require.Error(t, err)
	require.Equal(t, 1, calls)
}
func TestB2TopsecAESWrongCredentials(t *testing.T) {
	for _, id := range []string{b2TopsecIDs[0], b2TopsecIDs[1], b2TopsecIDs[2], b2TopsecIDs[4]} {
		for _, key := range []string{"password", "aes_key", "aes_iv"} {
			t.Run(id+key, func(t *testing.T) {
				h, err := mock.New(id, mock.Options{Credential: "fake-topsec-pass"})
				require.NoError(t, err)
				e, d := b2TopsecDevice(t, id, h)
				d.Secret[key] = "bad-value-16byte!"
				_, err = e.Invoke(context.Background(), d, "login", map[string]any{})
				require.Error(t, err)
			})
		}
	}
}

func TestB2TopsecWAFNativeSignatureAndState(t *testing.T) {
	h, err := mock.New(b2TopsecIDs[4], mock.Options{Credential: "fake-topsec-pass"})
	require.NoError(t, err)
	var form string
	e, d := b2TopsecDevice(t, b2TopsecIDs[4], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			b, _ := io.ReadAll(r.Body)
			form = string(b)
			r.Body = io.NopCloser(strings.NewReader(form))
		}
		h.ServeHTTP(w, r)
	}))
	d.Secret["session_token"] = "fake-topsec-pass-token-0"
	d.Secret["session_secret"] = "fake-topsec-pass-session"
	d.Secret["cookie"] = "SESSID=fake-topsec-pass-sid"
	d.Secret["user_mark"] = "demo"
	_, err = e.Invoke(context.Background(), d, "ip_groups.add_black", map[string]any{"name": "test-black", "ip": "192.0.2.51"})
	require.NoError(t, err)
	require.Equal(t, "codeRun=87204ff53cf042702a4aa46031c0fd62&commands%5B0%5D%5Bwaf_ip_group_add%5D%5Baddress%5D=192.0.2.51%2F32%2Cblack&commands%5B0%5D%5Bwaf_ip_group_add%5D%5Bgroup%5D=global&commands%5B0%5D%5Bwaf_ip_group_add%5D%5Bname%5D=test-black&errorMode=1&token=fake-topsec-pass-token-0&userMark=demo", form)
	d.Secret["session_token"] = "fake-topsec-pass-token-1"
	out, err := e.Invoke(context.Background(), d, "ip_groups.show", map[string]any{})
	require.NoError(t, err)
	data, err := json.Marshal(out.Data)
	require.NoError(t, err)
	require.Contains(t, string(data), "192.0.2.51/32,black")
	d.Secret["session_token"] = "fake-topsec-pass-token-2"
	_, err = e.Invoke(context.Background(), d, "ip_groups.delete", map[string]any{"name": "test-black"})
	require.NoError(t, err)
	d.Secret["session_token"] = "fake-topsec-pass-token-3"
	out, err = e.Invoke(context.Background(), d, "ip_groups.show", map[string]any{})
	require.NoError(t, err)
	data, _ = json.Marshal(out.Data)
	require.Contains(t, string(data), `"rows":[]`)
}
func TestB2Topsec2294StateAndReauthentication(t *testing.T) {
	h, err := mock.New(b2TopsecIDs[3], mock.Options{Credential: "fake-topsec-pass"})
	require.NoError(t, err)
	var paths []string
	expire := false
	e, d := b2TopsecDevice(t, b2TopsecIDs[3], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if expire && r.URL.Path == "/api/v1/ip_group_show" {
			expire = false
			w.WriteHeader(401)
			return
		}
		h.ServeHTTP(w, r)
	}))
	_, err = e.Invoke(context.Background(), d, "blacklist.add", map[string]any{"name": "test-group", "ip_addresses": []any{"192.0.2.51"}})
	require.NoError(t, err)
	expire = true
	out, err := e.Invoke(context.Background(), d, "blacklist.list", map[string]any{})
	require.NoError(t, err)
	data, _ := json.Marshal(out.Data)
	require.Contains(t, string(data), "192.0.2.51")
	require.Equal(t, []string{"/api/v1/get_miks", "/api/v1/login", "/api/v1/ip_group_add", "/api/v1/ip_group_show", "/api/v1/get_miks", "/api/v1/login", "/api/v1/ip_group_show"}, paths)
	_, err = e.Invoke(context.Background(), d, "blacklist.delete", map[string]any{"name": "test-group"})
	require.NoError(t, err)
	out, err = e.Invoke(context.Background(), d, "blacklist.list", map[string]any{})
	require.NoError(t, err)
	data, _ = json.Marshal(out.Data)
	require.Contains(t, string(data), `"rows":[]`)
}
func TestB2Topsec2294AuthenticationErrorsStopBusiness(t *testing.T) {
	for _, step := range []string{"key", "cookie", "login", "business"} {
		t.Run(step, func(t *testing.T) {
			calls := 0
			e, d := b2TopsecDevice(t, b2TopsecIDs[3], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				switch r.URL.Path {
				case "/api/v1/get_miks":
					if step != "cookie" {
						w.Header().Set("Set-Cookie", "PHPSESSID=fake; Path=/")
					}
					if step == "key" {
						_, _ = io.WriteString(w, "bad-base64")
					} else {
						_, _ = io.WriteString(w, "ZmFrZS1rZXktMTZieXRlcw==")
					}
				case "/api/v1/login":
					if step == "login" {
						w.WriteHeader(401)
					} else {
						_, _ = io.WriteString(w, "ok?fake-token")
					}
				default:
					_, _ = io.WriteString(w, `{"result":"failed","info":"no permission"}`)
				}
			}))
			_, err := e.Invoke(context.Background(), d, "blacklist.list", map[string]any{})
			require.Error(t, err)
			require.Equal(t, map[string]int{"key": 1, "cookie": 1, "login": 2, "business": 3}[step], calls)
		})
	}
}

func TestB2TopsecWAFEveryNativeCommandSignature(t *testing.T) {
	p, report := pkgspec.Load(filepath.Join("../../packages", b2TopsecIDs[4]))
	require.Empty(t, report.Errors, report.String())
	for _, tc := range p.Cases {
		if !tc.Expect.Success || tc.Operation == "login" || strings.HasSuffix(tc.Operation, ".delete") {
			continue
		}
		t.Run(tc.Operation, func(t *testing.T) {
			h, err := mock.New(b2TopsecIDs[4], mock.Options{Credential: "fake-topsec-pass"})
			require.NoError(t, err)
			e, d := b2TopsecDevice(t, b2TopsecIDs[4], h)
			d.Secret["session_token"] = "fake-topsec-pass-token-0"
			d.Secret["session_secret"] = "fake-topsec-pass-session"
			d.Secret["cookie"] = "SESSID=fake-topsec-pass-sid"
			d.Secret["user_mark"] = "demo"
			if strings.HasSuffix(tc.Operation, ".modify") {
				_, err = e.Invoke(context.Background(), d, strings.TrimSuffix(tc.Operation, ".modify")+".add", tc.Input)
				require.NoError(t, err)
				d.Secret["session_token"] = "fake-topsec-pass-token-1"
			}
			_, err = e.Invoke(context.Background(), d, tc.Operation, tc.Input)
			require.NoError(t, err)
		})
	}
}

func TestB2TopsecBusinessResponseDropsNewSessionValues(t *testing.T) {
	for _, id := range b2TopsecIDs {
		t.Run(id, func(t *testing.T) {
			if id == b2TopsecIDs[3] {
				return
			}
			e, d := b2TopsecDevice(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, `{"result":true,"token":"rotated-unseen-token","secret":"rotated-unseen-secret","authid":"rotated-unseen-mark","data":{"tokens":["rotated-unseen-token"]},"rows":[],"total":0}`)
			}))
			op := "blacklist.add"
			input := map[string]any{"ip": "192.0.2.51"}
			if id == b2TopsecIDs[4] {
				op = "ip_groups.show"
				input = map[string]any{}
			}
			out, err := e.Invoke(context.Background(), d, op, input)
			require.NoError(t, err)
			raw, err := json.Marshal(out)
			require.NoError(t, err)
			require.NotContains(t, string(raw), "rotated-unseen")
		})
	}
}
func TestB2TopsecUTF16LengthAndUTF8Encryption(t *testing.T) {
	var length, password string
	e, d := b2TopsecDevice(t, b2TopsecIDs[0], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		length = r.Form.Get("pwdlen")
		password = r.Form.Get("password")
		_, _ = io.WriteString(w, `{"result":true,"data":{"authid":"m"},"tokens":["t"]}`)
	}))
	d.Secret["password"] = "中😀x"
	_, err := e.Invoke(context.Background(), d, "login", map[string]any{})
	require.NoError(t, err)
	require.Equal(t, "4", length)
	require.Equal(t, "0jMn5qmMBCa6nrMxwZp2hw==", password)
}

func TestB2TopsecFWProbeIsInvalidMutation(t *testing.T) {
	for _, id := range b2TopsecIDs[:3] {
		t.Run(id, func(t *testing.T) {
			calls := 0
			e, d := b2TopsecDevice(t, id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++ }))
			_, err := e.Invoke(context.Background(), d, "blacklist.add", map[string]any{})
			require.Error(t, err)
			require.Zero(t, calls)
			for _, op := range d.PackageRef.Operations {
				require.Equal(t, "mutation", op.Kind)
				require.False(t, op.Idempotent)
			}
		})
	}
}

func TestB2Topsec376PartialFailureFailsClosed(t *testing.T) {
	e, d := b2TopsecDevice(t, b2TopsecIDs[2], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"result":true,"data":{"failures":[{"ip":"192.0.2.51","reason":"denied"}],"fail":["192.0.2.51"]}}`)
	}))
	_, err := e.Invoke(context.Background(), d, "blacklist.add", map[string]any{"ip": "192.0.2.51"})
	require.Error(t, err)
}
