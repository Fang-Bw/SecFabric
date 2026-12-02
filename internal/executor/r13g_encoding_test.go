package executor

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func encodedRequest(t *testing.T, encoding string, body any) pkgspec.Request {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"method": "POST", "path": "/data", "encoding": encoding, "body": body})
	require.NoError(t, err)
	var request pkgspec.Request
	require.NoError(t, json.Unmarshal(raw, &request))
	return request
}

func TestR13gRequestEncodingMatchesSignedWire(t *testing.T) {
	for _, tc := range []struct {
		name, encoding, contentType, expected string
		body                                  any
	}{
		{"form", "form", "application/x-www-form-urlencoded", "a=x+y&a=%26&a=%E4%B8%AD%E6%96%87&bool=false&empty=&n=3&z=%3C%26", map[string]any{"z": "<&", "a": []any{"x y", "&", "中文"}, "n": 3, "bool": false, "null": nil, "empty": ""}},
		{"xml", "xml", "application/xml", "<q attr=\"a&lt;&amp;&#34;&#39;&#xA;\"><v>a&lt;&amp;&#34;&#39;&#xA;</v></q>", `<q attr="${input.value}"><v>${input.value}</v></q>`},
		{"text", "text", "text/plain; charset=utf-8", "a<&\"'\n", `${input.value}`},
		{"json", "json", "application/json", `{"value":"a<&\"'\n"}`, map[string]any{"value": "${input.value}"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, string(body))
				assert.Equal(t, tc.contentType, r.Header.Get("Content-Type"))
				sum := sha256.Sum256(body)
				assert.Equal(t, hex.EncodeToString(sum[:]), r.Header.Get("X-Body-Hash"))
				writeJSON(w, map[string]any{"ok": true})
			}))
			defer server.Close()
			p := testPackage(pkgspec.Auth{Type: "sign", Sign: pkgspec.SignAuth{Headers: map[string]any{"X-Body-Hash": "${sha256Hex(request.bodyText)}"}}})
			p.Operations[0].Request = encodedRequest(t, tc.encoding, tc.body)
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", map[string]any{"value": "a<&\"'\n"})
			require.NoError(t, err)
		})
	}
}

func TestR13gEncodingRejectsUnsupportedBodiesBeforeSending(t *testing.T) {
	for _, tc := range []struct {
		encoding string
		body     any
	}{
		{"form", map[string]any{"nested": map[string]any{"value": "FAKE-secret"}}},
		{"form", map[string]any{"nested": []any{[]any{"bad"}}}},
		{"form", "bad"}, {"xml", map[string]any{"$expr": "input.xml"}},
		{"xml", `<q>${input.list}</q>`}, {"text", []any{1}}, {"multipart", "bad"}, {"binary", "bad"},
	} {
		t.Run(tc.encoding, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Error("invalid body reached network")
				writeJSON(w, map[string]any{})
			}))
			defer server.Close()
			p := testPackage(pkgspec.Auth{Type: "none"})
			p.Operations[0].Request = encodedRequest(t, tc.encoding, tc.body)
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", map[string]any{"xml": "<raw/>", "list": []any{1}})
			require.Error(t, err)
			require.NotContains(t, err.Error(), "FAKE-secret")
		})
	}
}

func TestR13gXMLSingleInterpolationNeverInjectsRawMarkup(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		assert.Equal(t, "&lt;raw/&gt;", string(body))
		assert.Equal(t, "application/yang-data+xml", r.Header.Get("Content-Type"))
		writeJSON(w, map[string]any{})
	}))
	defer server.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Operations[0].Request = encodedRequest(t, "xml", "${input.xml}")
	p.Operations[0].Request.Headers = map[string]any{"Content-Type": "application/yang-data+xml"}
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", map[string]any{"xml": "<raw/>"})
	require.NoError(t, err)
}

func TestR13gEncodedSecretEchoIsRedacted(t *testing.T) {
	for _, encoding := range []string{"form", "xml"} {
		for _, failed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/error=%t", encoding, failed), func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, _ := io.ReadAll(r.Body)
					if failed {
						w.WriteHeader(http.StatusBadRequest)
					}
					writeJSON(w, map[string]any{"message": string(body)})
				}))
				defer server.Close()
				p := testPackage(pkgspec.Auth{Type: "none"})
				var body any = map[string]any{"password": "${secret.password}"}
				expected := "password=***"
				if encoding == "xml" {
					body = "<q>${secret.password}</q>"
					expected = "<q>***</q>"
				}
				p.Operations[0].Request = encodedRequest(t, encoding, body)
				p.Operations[0].Response.Error = map[string]string{"message": "resp.body.message"}
				d := testDevice(p, server.URL)
				d.Secret["password"] = "FAKE-password<& a"
				e := engine()
				defer e.Close()
				result, err := e.Invoke(context.Background(), d, "test.read", nil)
				if failed {
					var safe *Error
					require.ErrorAs(t, err, &safe)
					require.Equal(t, expected, safe.Details["message"])
					return
				}
				require.NoError(t, err)
				require.Equal(t, map[string]any{"message": expected}, result.Data)
			})
		}
	}
}

func TestR13gSessionAESFormLoginAndSignedFormPagination(t *testing.T) {
	var observed []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		observed = append(observed, r.URL.Path+" "+string(body))
		switch r.URL.Path {
		case "/challenge":
			writeJSON(w, map[string]any{"iv": "FAKE-AES-IV-0001"})
		case "/login":
			assert.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
			assert.Equal(t, "password=YZ3DXE%2BK7a%2BBZCNCUpOF5w%3D%3D&user=fake-user", string(body))
			writeJSON(w, map[string]any{"code": 0, "token": "FAKE-session"})
		case "/data":
			assert.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
			assert.Empty(t, r.URL.RawQuery)
			assert.Equal(t, "FAKE-session", r.Header.Get("X-Session"))
			signature := hmac.New(md5.New, []byte("sk_test"))
			_, _ = signature.Write(body)
			assert.Equal(t, hex.EncodeToString(signature.Sum(nil)), r.Header.Get("X-Signature"))
			writeJSON(w, map[string]any{"items": []any{map[string]any{"ok": true}}, "total": 2})
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	p := testPackage(sessionAuth())
	p.Connector.Auth.Session.Before = []pkgspec.LoginRequest{{Request: pkgspec.Request{Method: "GET", Path: "/challenge"}, Extract: map[string]string{"iv": "resp.body.iv"}}}
	p.Connector.Auth.Session.Login.Request = encodedRequest(t, "form", map[string]any{"user": "${config.username}", "password": "${aesCBCEncryptBase64(secret.key, auth.iv, secret.password)}"})
	p.Connector.Auth.Session.Login.Path = "/login"
	p.Connector.Auth.Session.Apply.Sign = &pkgspec.SignAuth{Headers: map[string]any{"X-Signature": "${hmacMD5Hex(secret.app_secret, request.bodyText)}"}}
	p.Connector.Templates = map[string]pkgspec.Template{"form": {Request: encodedRequest(t, "form", map[string]any{"page": "${input.page}", "size": "${input.size}"})}}
	p.Operations[0].Request = pkgspec.Request{Template: "form"}
	p.Operations[0].Pagination = &pkgspec.Pagination{Type: "page", In: "body", PageParam: "page", LimitParam: "size", PageSize: 1}
	p.Operations[0].Response = pkgspec.Response{Items: "resp.body.items", Total: "resp.body.total"}
	d := testDevice(p, server.URL)
	d.Secret["key"] = "FAKE-AES-KEY-001"
	d.Secret["password"] = "abc"
	e := engine()
	defer e.Close()
	result, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.Len(t, result.Items, 2)
	require.Equal(t, []string{"/challenge ", "/login password=YZ3DXE%2BK7a%2BBZCNCUpOF5w%3D%3D&user=fake-user", "/data page=1&size=1", "/data page=2&size=1"}, observed)
}

func TestR13gEncodingEmptyAndNullBodies(t *testing.T) {
	for _, tc := range []struct {
		encoding    string
		body        any
		contentType string
	}{
		{"form", nil, ""}, {"form", map[string]any{}, "application/x-www-form-urlencoded"},
		{"xml", nil, ""}, {"xml", "", "application/xml"}, {"text", nil, ""}, {"text", "", "text/plain; charset=utf-8"},
	} {
		t.Run(tc.encoding+tc.contentType, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				assert.Empty(t, body)
				assert.Equal(t, tc.contentType, r.Header.Get("Content-Type"))
				writeJSON(w, map[string]any{})
			}))
			defer server.Close()
			p := testPackage(pkgspec.Auth{Type: "none"})
			p.Operations[0].Request = encodedRequest(t, tc.encoding, tc.body)
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
			require.NoError(t, err)
		})
	}
}

func TestR13gFormScalarNumbersUseJSONSpelling(t *testing.T) {
	for _, tc := range []struct {
		value any
		want  string
	}{
		{float64(1000000), "n=1000000"}, {json.Number("9007199254740993"), "n=9007199254740993"},
		{int64(-17), "n=-17"}, {uint64(18446744073709551615), "n=18446744073709551615"},
	} {
		p := testPackage(pkgspec.Auth{Type: "none"})
		p.Operations[0].Request = encodedRequest(t, "form", nil)
		// Direct library callers may supply a JSON number without a float64 decode.
		p.Operations[0].Request.Body = map[string]any{"n": tc.value}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			assert.Equal(t, tc.want, string(body))
			writeJSON(w, map[string]any{})
		}))
		e := engine()
		t.Cleanup(e.Close)
		t.Cleanup(server.Close)
		_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
		require.NoError(t, err)
	}
}
