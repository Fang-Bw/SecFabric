package executor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestR13iOptionalHeadersWireAndSignature(t *testing.T) {
	for _, h2 := range []bool{false, true} {
		t.Run(map[bool]string{false: "HTTP1", true: "HTTP2"}[h2], func(t *testing.T) {
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, map[bool]int{false: 1, true: 2}[h2], r.ProtoMajor)
				var signed struct {
					Headers map[string]string
					Names   []string
				}
				assert.NoError(t, json.Unmarshal([]byte(r.Header.Get("X-Snapshot")), &signed))
				for _, name := range []string{"X-Empty", "X-Null", "X-Inherited", "User-Agent", "Accept-Encoding"} {
					assert.NotContains(t, r.Header, name)
					assert.NotContains(t, signed.Headers, strings.ToLower(name))
					assert.NotContains(t, signed.Names, strings.ToLower(name))
				}
				for name, value := range map[string]string{"X-Legacy": "", "X-Legacy-Null": "", "X-Value": "fake-key", "X-Zero": "0", "X-False": "false", "X-Space": ""} {
					assert.Equal(t, []string{value}, r.Header.Values(name), name)
					assert.Equal(t, value, signed.Headers[strings.ToLower(name)], name)
					assert.Contains(t, signed.Names, strings.ToLower(name))
				}
				writeJSON(w, map[string]any{"ok": true})
			}))
			server.EnableHTTP2 = h2
			if h2 {
				server.StartTLS()
			} else {
				server.Start()
			}
			defer server.Close()
			p := testPackage(pkgspec.Auth{Type: "sign", Sign: pkgspec.SignAuth{Headers: map[string]any{"X-Snapshot": "${jsonCompact({'headers': request.headers, 'names': request.headerNames})}"}}})
			p.Connector.HTTP.TLSVerify = !h2
			p.Connector.HTTP.Headers = map[string]any{"X-Inherited": "fake-old"}
			require.NoError(t, json.Unmarshal([]byte(`{"method":"GET","path":"/data","optionalHeaders":["x-empty","X-Null","X-Inherited","X-Value","X-Zero","X-False","X-Space","User-Agent","Accept-Encoding"],"headers":{"X-Empty":"${''}","X-Null":"${null}","X-Inherited":"","X-Legacy":"","X-Legacy-Null":null,"X-Value":"fake-key","X-Zero":0,"X-False":false,"X-Space":" ","User-Agent":"","Accept-Encoding":"${null}"}}`), &p.Operations[0].Request))
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
			require.NoError(t, err)
		})
	}
}

func TestR13iOptionalAutoHeadersDoNotAffectConcurrentLegacyCalls(t *testing.T) {
	for _, h2 := range []bool{false, true} {
		t.Run(map[bool]string{false: "HTTP1", true: "HTTP2"}[h2], func(t *testing.T) {
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, map[bool]int{false: 1, true: 2}[h2], r.ProtoMajor)
				if r.URL.Path == "/optional" {
					assert.NotContains(t, r.Header, "User-Agent")
					assert.NotContains(t, r.Header, "Accept-Encoding")
				} else {
					assert.Contains(t, r.Header.Get("User-Agent"), "Go-http-client/")
					assert.Equal(t, "gzip", r.Header.Get("Accept-Encoding"))
				}
				writeJSON(w, map[string]any{"ok": true})
			}))
			server.EnableHTTP2 = h2
			if h2 {
				server.StartTLS()
			} else {
				server.Start()
			}
			defer server.Close()
			p := testPackage(pkgspec.Auth{Type: "none"})
			p.Connector.HTTP.TLSVerify = !h2
			legacy := p.Operations[0]
			legacy.ID, legacy.Request.Path = "test.legacy", "/legacy"
			p.Operations = append(p.Operations, legacy)
			p.Operations[0].Request = pkgspec.Request{Method: "GET", Path: "/optional", OptionalHeaders: []string{"User-Agent", "Accept-Encoding"}, Headers: map[string]any{"User-Agent": "", "Accept-Encoding": nil}}
			e := engine()
			defer e.Close()
			d := testDevice(p, server.URL)
			errors := make(chan error, 6)
			for i := range 6 {
				go func() {
					id := "test.read"
					if i%2 == 1 {
						id = "test.legacy"
					}
					_, err := e.Invoke(context.Background(), d, id, nil)
					errors <- err
				}()
			}
			for range 6 {
				require.NoError(t, <-errors)
			}
		})
	}
}
