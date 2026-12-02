package executor

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func outboundEngine(t *testing.T, cfg egress.Config) *Executor {
	t.Helper()
	policy, err := egress.New(cfg)
	require.NoError(t, err)
	e := New(Options{Egress: policy, RetryDelay: time.Millisecond})
	t.Cleanup(e.Close)
	return e
}

func TestExplicitHTTPProxyPreservesOriginAndRedactsCredentials(t *testing.T) {
	credential := "Basic " + base64.StdEncoding.EncodeToString([]byte("fake-proxy-user:fake-proxy-password"))
	var calls atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		assert.Equal(t, "device.example:8080", r.Host)
		assert.Equal(t, "http://device.example:8080/data", r.URL.String())
		assert.Equal(t, credential, r.Header.Get("Proxy-Authorization"))
		writeJSON(w, map[string]any{"echo": "fake-proxy-user fake-proxy-password " + credential})
	}))
	t.Cleanup(proxy.Close)
	proxyURL, err := url.Parse(proxy.URL)
	require.NoError(t, err)
	proxyURL.User = url.UserPassword("fake-proxy-user", "fake-proxy-password")
	e := outboundEngine(t, egress.Config{ProxyURL: proxyURL.String(), Allowlist: []string{"device.example"}})
	d := testDevice(testPackage(pkgspec.Auth{Type: "none"}), "http://device.example:8080")
	result, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	raw, err := json.Marshal(result)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "fake-proxy")
	require.NotContains(t, string(raw), credential)
	require.True(t, result.Redacted)
	require.EqualValues(t, 1, calls.Load())
	d.PackageRef.Operations[0].Request.Path = proxy.URL + "/escape"
	_, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.ErrorContains(t, err, "SF_EGRESS_DENIED")
	require.EqualValues(t, 1, calls.Load())
}

func TestProxyCannotRedirectToOtherAllowedOrigin(t *testing.T) {
	var calls atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Redirect(w, r, "http://other.example/stolen", http.StatusFound)
	}))
	t.Cleanup(proxy.Close)
	e := outboundEngine(t, egress.Config{ProxyURL: proxy.URL, Allowlist: []string{"*.example"}})
	_, err := e.Invoke(context.Background(), testDevice(testPackage(pkgspec.Auth{Type: "none"}), "http://device.example"), "test.read", nil)
	require.ErrorContains(t, err, "SF_EGRESS_DENIED")
	require.EqualValues(t, 1, calls.Load())
}

func TestAllowlistRechecksEveryInvocationAndIgnoresProxyHost(t *testing.T) {
	var calls atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); writeJSON(w, map[string]any{}) }))
	t.Cleanup(proxy.Close)
	e := outboundEngine(t, egress.Config{ProxyURL: proxy.URL, Allowlist: []string{"device.example"}})
	d := testDevice(testPackage(pkgspec.Auth{Type: "none"}), "http://device.example")
	_, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	d.Config["base_url"] = "http://other.example"
	_, err = e.Invoke(context.Background(), d, "test.read", nil)
	require.ErrorContains(t, err, "SF_EGRESS_DENIED")
	require.EqualValues(t, 1, calls.Load())
}

func TestDefaultExecutorIgnoresEnvironmentProxy(t *testing.T) {
	var proxies atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { proxies.Add(1); w.WriteHeader(500) }))
	t.Cleanup(proxy.Close)
	for _, key := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		t.Setenv(key, proxy.URL)
	}
	t.Setenv("NO_PROXY", "")
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, map[string]any{}) }))
	t.Cleanup(target.Close)
	e := outboundEngine(t, egress.Config{})
	d := testDevice(testPackage(pkgspec.Auth{Type: "none"}), target.URL)
	_, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.Zero(t, proxies.Load())
	require.Nil(t, e.devices[d.ID].client.Transport.(*http.Transport).Proxy)
}

func TestSOCKS5ProxyUsesDeviceHostAndAuthentication(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		greeting := make([]byte, 2)
		if _, err = io.ReadFull(conn, greeting); err != nil {
			done <- err
			return
		}
		methods := make([]byte, int(greeting[1]))
		_, err = io.ReadFull(conn, methods)
		if err != nil {
			done <- err
			return
		}
		_, _ = conn.Write([]byte{5, 2})
		user, pass, err := readSOCKSCredentials(conn)
		if err != nil {
			done <- err
			return
		}
		assert.Equal(t, "fake-proxy-user", user)
		assert.Equal(t, "fake-proxy-password", pass)
		_, _ = conn.Write([]byte{1, 0})
		header := make([]byte, 5)
		_, err = io.ReadFull(conn, header)
		if err != nil {
			done <- err
			return
		}
		assert.Equal(t, []byte{5, 1, 0, 3}, header[:4])
		address := make([]byte, int(header[4])+2)
		_, err = io.ReadFull(conn, address)
		if err != nil {
			done <- err
			return
		}
		assert.Equal(t, "device.example", string(address[:len(address)-2]))
		_, _ = conn.Write([]byte{5, 0, 0, 1, 127, 0, 0, 1, 0, 80})
		_, err = conn.Read(make([]byte, 8192))
		if err == nil {
			_, err = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nContent-Type: application/json\r\nConnection: close\r\n\r\n{}")
		}
		done <- err
	}()
	e := outboundEngine(t, egress.Config{ProxyURL: "socks5://fake-proxy-user:fake-proxy-password@" + listener.Addr().String(), Allowlist: []string{"device.example"}})
	_, err = e.Invoke(context.Background(), testDevice(testPackage(pkgspec.Auth{Type: "none"}), "http://device.example"), "test.read", nil)
	require.NoError(t, err)
	require.NoError(t, <-done)
}

func readSOCKSCredentials(conn net.Conn) (string, string, error) {
	header := make([]byte, 2)
	if _, err := io.ReadFull(conn, header); err != nil {
		return "", "", err
	}
	user := make([]byte, int(header[1])+1)
	if _, err := io.ReadFull(conn, user); err != nil {
		return "", "", err
	}
	pass := make([]byte, int(user[len(user)-1]))
	_, err := io.ReadFull(conn, pass)
	return string(user[:len(user)-1]), string(pass), err
}

func TestProxyAuthenticationErrorRedactsEncodedCredentialComponents(t *testing.T) {
	user, password := "fake-user@proxy", "fake-proxy/p?ss"
	encodedUser := url.User(user).String()
	encodedPassword := url.UserPassword("", password).String()[1:]
	wire := base64.StdEncoding.EncodeToString([]byte(user + ":" + password))
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusProxyAuthRequired)
		writeJSON(w, map[string]any{"message": user + " " + password + " " + encodedUser + " " + encodedPassword + " " + wire})
	}))
	t.Cleanup(proxy.Close)
	u, err := url.Parse(proxy.URL)
	require.NoError(t, err)
	u.User = url.UserPassword(user, password)
	e := outboundEngine(t, egress.Config{ProxyURL: u.String()})
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Operations[0].Response.Error = map[string]string{"message": "resp.body.message"}
	_, err = e.Invoke(context.Background(), testDevice(p, "http://device.example"), "test.read", nil)
	require.Error(t, err)
	for _, value := range []string{user, password, encodedUser, encodedPassword, wire} {
		require.NotContains(t, err.Error(), value)
	}
}

func TestPackageCannotSupplyProxyAuthorization(t *testing.T) {
	e := outboundEngine(t, egress.Config{})
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Operations[0].Request.Headers = map[string]any{"Proxy-Authorization": "fake-package-proxy-credential"}
	_, err := e.Invoke(context.Background(), testDevice(p, "http://127.0.0.1:1"), "test.read", nil)
	require.ErrorContains(t, err, "SF_UPSTREAM_PROTOCOL")
}
