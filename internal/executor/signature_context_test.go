package executor

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignatureCanonicalContextMatchesWire(t *testing.T) {
	for _, ipv6 := range []bool{false, true} {
		t.Run(map[bool]string{false: "IPv4-with-port", true: "IPv6-with-port"}[ipv6], func(t *testing.T) {
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var snapshot map[string]any
				assert.NoError(t, json.Unmarshal([]byte(r.Header.Get("X-Snapshot")), &snapshot))
				assert.Equal(t, r.Host, snapshot["host"])
				assert.Equal(t, []any{"accept", "content-type", "x-alpha", "x-zulu"}, snapshot["names"])
				assert.Equal(t, map[string]any{"accept": r.Header.Get("Accept"), "content-type": r.Header.Get("Content-Type"), "x-alpha": r.Header.Get("X-Alpha"), "x-zulu": r.Header.Get("X-Zulu")}, snapshot["headers"])
				assert.Equal(t, "false", r.Header.Get("X-Has-Signature"))
				writeJSON(w, map[string]any{"ok": true})
			}))
			if ipv6 {
				listener, err := net.Listen("tcp6", "[::1]:0")
				if err != nil {
					server.Close()
					t.Skipf("IPv6 loopback unavailable: %v", err)
				}
				server.Listener.Close()
				server.Listener = listener
			}
			server.Start()
			defer server.Close()
			a := pkgspec.Auth{Type: "sign", Sign: pkgspec.SignAuth{Headers: map[string]any{
				"X-Snapshot":      "${jsonCompact({'host': request.host, 'names': request.headerNames, 'headers': request.headers})}",
				"X-Has-Signature": "${'x-snapshot' in request.headers || 'x-has-signature' in request.headerNames}",
			}}}
			p := testPackage(a)
			p.Connector.HTTP.Headers = map[string]any{"Accept": "application/json", "X-ZULU": "connector"}
			p.Operations[0].Request.Method = "POST"
			p.Operations[0].Request.Headers = map[string]any{"x-alpha": "operation", "x-zulu": "override"}
			p.Operations[0].Request.Body = map[string]any{"query": "unchanged"}
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
			require.NoError(t, err)
		})
	}
}

func TestSignatureHostFormatting(t *testing.T) {
	for _, tc := range []struct{ raw, host string }{
		{"http://example.test/path", "example.test"},
		{"https://example.test:8443/path", "example.test:8443"},
		{"https://bücher.example:8443/path", "xn--bcher-kva.example:8443"},
		{"http://[2001:db8::1]/path", "[2001:db8::1]"},
		{"http://[fe80::1%25en0]:8080/path", "[fe80::1]:8080"},
	} {
		u, err := url.Parse(tc.raw)
		require.NoError(t, err)
		require.Equal(t, tc.host, requestVars(&wireRequest{url: u, headers: http.Header{}})["host"])
	}
}
