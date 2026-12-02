package egress

import (
	"encoding/base64"
	"fmt"
	"github.com/stretchr/testify/assert"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAllowlistDomainAndCIDRBoundaries(t *testing.T) {
	policy, err := New(Config{Allowlist: []string{"EXACT.example", "*.devices.example", "192.0.2.0/24", "2001:db8::/32"}})
	require.NoError(t, err)
	for _, tc := range []struct {
		host    string
		allowed bool
	}{
		{"exact.example", true}, {"EXACT.example.", true}, {"child.exact.example", false}, {"evil-exact.example", false}, {"exact.example.attacker", false},
		{"a.devices.example", true}, {"a.b.devices.example", true}, {"devices.example", false}, {"ev il.devices.example", false},
		{"192.0.2.0", true}, {"192.0.2.255", true}, {"192.0.3.0", false}, {"192.0.1.255", false},
		{"[2001:db8::1]", true}, {"[2001:db9::1]", false}, {"[::ffff:192.0.2.1]", true},
		{"localhost", false}, {"127.0.0.1", false}, {"[fe80::1%25en0]", false},
	} {
		t.Run(tc.host, func(t *testing.T) {
			target, err := url.Parse("https://" + tc.host + ":443/api")
			if err != nil {
				require.False(t, tc.allowed)
				return
			}
			err = policy.Check(target)
			if tc.allowed {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestInvalidPolicyNeverEchoesCredentials(t *testing.T) {
	for _, proxy := range []string{"ftp://fake-proxy-user:fake-proxy-password@localhost", "http://fake-proxy-user:fake-proxy-password@", "http://fake-proxy-user:fake-proxy-password@localhost/path", "http://fake-proxy-user:fake-proxy-password@localhost?x=1", "http://fake-proxy-user:%zz-password@localhost", "socks5://localhost:0", "https://localhost:65536"} {
		_, err := New(Config{ProxyURL: proxy})
		require.Error(t, err)
		require.NotContains(t, err.Error(), "fake-proxy")
		require.NotContains(t, err.Error(), "bad-password")
	}
	for _, entry := range []string{"", "https://example.com", "example.com:443", "192.0.2.0/33", "*", "bad*example.com", ".example.com", "-bad.example", "x..example", "[::1]"} {
		_, err := New(Config{Allowlist: []string{entry}})
		require.Error(t, err, entry)
	}
	p, err := New(Config{ProxyURL: "http://fake-proxy-user:fake-proxy-password@127.0.0.1:8888"})
	require.NoError(t, err)
	require.NotContains(t, fmt.Sprintf("%v %+v %#v", p, p, p), "fake-proxy")
}

func TestHTTPSProxyAlwaysVerifiesTLS(t *testing.T) {
	proxy := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	t.Cleanup(proxy.Close)
	policy, err := New(Config{ProxyURL: proxy.URL})
	require.NoError(t, err)
	// Disabling device TLS verification must not disable verification of the proxy.
	transport := policy.Transport(false)
	t.Cleanup(transport.CloseIdleConnections)
	client := &http.Client{Transport: transport}
	_, err = client.Get("http://device.example/")
	require.Error(t, err)
	// Trust the local fixture's certificate, as a deployment's system trust would.
	policy.proxyTLS = proxy.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	transport = policy.Transport(false)
	t.Cleanup(transport.CloseIdleConnections)
	client.Transport = transport
	response, err := client.Get("http://device.example/")
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	require.Equal(t, 200, response.StatusCode)
}

func TestHTTPSDeviceThroughHTTPAndHTTPSProxyDoesNotLeakProxyCredentials(t *testing.T) {
	for _, secureProxy := range []bool{false, true} {
		t.Run(fmt.Sprint(secureProxy), func(t *testing.T) { checkProxyTunnel(t, secureProxy) })
	}
}

func checkProxyTunnel(t *testing.T, secureProxy bool) {
	t.Helper()
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Proxy-Authorization"))
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(target.Close)
	targetURL, err := url.Parse(target.URL)
	require.NoError(t, err)
	var requests atomic.Int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		assert.Equal(t, http.MethodConnect, r.Method)
		assert.Equal(t, targetURL.Host, r.Host)
		assert.Equal(t, "Basic "+base64.StdEncoding.EncodeToString([]byte("fake-proxy-user:fake-proxy-password")), r.Header.Get("Proxy-Authorization"))
		upstream, err := net.DialTimeout("tcp", targetURL.Host, time.Second)
		if !assert.NoError(t, err) {
			w.WriteHeader(502)
			return
		}
		downstream, buffer, err := w.(http.Hijacker).Hijack()
		if !assert.NoError(t, err) {
			_ = upstream.Close()
			return
		}
		_, _ = buffer.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n")
		_ = buffer.Flush()
		finished := make(chan struct{})
		go func() { _, _ = io.Copy(upstream, buffer); _ = upstream.Close(); close(finished) }()
		_, _ = io.Copy(downstream, upstream)
		_ = downstream.Close()
		<-finished
	})
	var proxy *httptest.Server
	if secureProxy {
		proxy = httptest.NewTLSServer(handler)
	} else {
		proxy = httptest.NewServer(handler)
	}
	t.Cleanup(proxy.Close)
	proxyURL, err := url.Parse(proxy.URL)
	require.NoError(t, err)
	proxyURL.User = url.UserPassword("fake-proxy-user", "fake-proxy-password")
	policy, err := New(Config{ProxyURL: proxyURL.String()})
	require.NoError(t, err)
	if secureProxy {
		policy.proxyTLS = proxy.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	}
	transport := policy.Transport(false)
	t.Cleanup(transport.CloseIdleConnections)
	response, err := (&http.Client{Transport: transport, Timeout: 5 * time.Second}).Get(target.URL + "/probe")
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusNoContent, response.StatusCode)
	require.EqualValues(t, 1, requests.Load())
}
