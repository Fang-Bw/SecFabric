package executor

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignedHeaderSnapshotMatchesNormalizedWire(t *testing.T) {
	for _, h2 := range []bool{false, true} {
		t.Run(map[bool]string{false: "HTTP1", true: "HTTP2"}[h2], func(t *testing.T) {
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				if h2 {
					assert.Equal(t, 2, r.ProtoMajor)
				}
				var snapshot struct {
					Headers map[string]string `json:"headers"`
					Names   []string          `json:"names"`
				}
				assert.NoError(t, json.Unmarshal([]byte(r.Header.Get("X-Snapshot")), &snapshot))
				assert.Equal(t, []string{"accept-encoding", "content-type", "cookie", "te", "user-agent", "x-padded", "x-unicode"}, snapshot.Names)
				for name, value := range snapshot.Headers {
					assert.Equal(t, r.Header.Get(name), value, name)
				}
				assert.Equal(t, "fake-padded-value", snapshot.Headers["x-padded"])
				assert.Equal(t, "first=fake-a; second=fake-b", snapshot.Headers["cookie"])
				assert.Equal(t, "\u00a0fake-value\u00a0", snapshot.Headers["x-unicode"])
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
			p.Connector.HTTP.Headers = map[string]any{"X-Padded": " \tfake-padded-value\t ", "X-Unicode": "\u00a0fake-value\u00a0", "Content-Type": " \tapplication/json \t", "User-Agent": " fake-agent ", "Accept-Encoding": "gzip", "TE": "trailers", "Cookie": "first=fake-a;  second=fake-b; "}
			p.Operations[0].Request.Method = "POST"
			p.Operations[0].Request.Body = map[string]any{"payload": 1}
			e := engine()
			defer e.Close()
			_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
			require.NoError(t, err)
		})
	}
}

func TestTransportOwnedHeadersRejectedAtEveryWriteBoundary(t *testing.T) {
	for _, stage := range []string{"http", "request", "sign", "apikey", "session-apply", "login", "before"} {
		t.Run(stage, func(t *testing.T) {
			for _, name := range []string{"hOsT", "Content-Length", "Transfer-Encoding", "Trailer", "Connection", "Proxy-Connection", "Keep-Alive", "Upgrade"} {
				t.Run(name, func(t *testing.T) { checkRejectedHeader(t, stage, name, "${secret.password}") })
			}
		})
	}
}

func TestInvalidHeadersFailBeforeWireWithoutLeakingValues(t *testing.T) {
	for _, test := range []struct{ name, value string }{
		{"Bad Name", "${secret.password}"},
		{"X-Bad", "${secret.password + '\\r\\nInjected: true'}"},
		{"X-Bad", "${secret.password + '\\u0000'}"},
	} {
		t.Run(test.name+test.value, func(t *testing.T) { checkRejectedHeader(t, "request", test.name, test.value) })
	}
}

func checkRejectedHeader(t *testing.T, stage, name, value string) {
	t.Helper()
	var businessCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/data" {
			businessCalls.Add(1)
		}
		writeJSON(w, map[string]any{"code": 0, "token": "fake-session-token"})
	}))
	defer server.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	header := map[string]any{name: value}
	switch stage {
	case "http":
		p.Connector.HTTP.Headers = header
	case "request":
		p.Operations[0].Request.Headers = header
	case "sign":
		p.Connector.Auth = pkgspec.Auth{Type: "sign", Sign: pkgspec.SignAuth{Headers: header}}
	case "apikey":
		p.Connector.Auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "header", Name: name, Value: value}}
	default:
		p.Connector.Auth = sessionAuth()
		switch stage {
		case "session-apply":
			p.Connector.Auth.Session.Apply.Headers = header
		case "login":
			p.Connector.Auth.Session.Login.Headers = header
		case "before":
			p.Connector.Auth.Session.Before = []pkgspec.Login{{Request: pkgspec.Request{Method: "GET", Path: "/before", Headers: header}}}
		}
	}
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_PROTOCOL")
	require.NotContains(t, err.Error(), "fake-password")
	require.Zero(t, businessCalls.Load())
}

func TestEmptyTransportSpecialHeadersDoNotEnterSignatureSnapshot(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "[]", r.Header.Get("X-Names"))
		assert.Empty(t, r.Header.Get("User-Agent"))
		assert.Empty(t, r.Header.Get("Cookie"))
		assert.Equal(t, "gzip", r.Header.Get("Accept-Encoding"))
		writeJSON(w, map[string]any{"ok": true})
	}))
	defer server.Close()
	p := testPackage(pkgspec.Auth{Type: "sign", Sign: pkgspec.SignAuth{Headers: map[string]any{"X-Names": "${jsonCompact(request.headerNames)}"}}})
	p.Connector.HTTP.Headers = map[string]any{"User-Agent": "  ", "Accept-Encoding": "", "Cookie": ""}
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
	require.NoError(t, err)
}

func TestSessionCookieRejectsInvalidSecretBeforeSerialization(t *testing.T) {
	var businessCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/data" {
			businessCalls.Add(1)
		}
		writeJSON(w, map[string]any{"code": 0, "token": "fake-cookie-secret\nvalue"})
	}))
	defer server.Close()
	p := testPackage(sessionAuth())
	p.Connector.Auth.Session.Apply.Headers = nil
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_PROTOCOL")
	require.NotContains(t, err.Error(), "fake-cookie-secret")
	require.Zero(t, businessCalls.Load())
}
