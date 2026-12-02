package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const bootstrapPassword = "fake-r17-bootstrap-password"
const adminPassword = "fake-r17-changed-password"

// The outbound proxy restricts serve to exact mock listeners owned by this run.
// A package typo or redirect cannot reach another loopback service or the Internet.
type outbound struct {
	mu    sync.RWMutex
	hosts map[string]bool
}

func (o *outbound) allow(address string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.hosts[strings.TrimPrefix(address, "http://")] = true
}
func (o *outbound) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	o.mu.RLock()
	allowed := o.hosts[r.URL.Host]
	o.mu.RUnlock()
	if !allowed || r.URL.Scheme != "http" || r.Method == "CONNECT" {
		http.Error(w, "unowned upstream denied", http.StatusForbidden)
		return
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	defer transport.CloseIdleConnections()
	proxy := httputil.ReverseProxy{Director: func(*http.Request) {}, Transport: transport, ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) { http.Error(w, "owned upstream failed", 502) }}
	proxy.ServeHTTP(w, r)
}
func localServer(h http.Handler) (*httptest.Server, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if port >= 8080 && port <= 8083 {
		_ = listener.Close()
		return nil, fmt.Errorf("reserved port allocated")
	}
	s := httptest.NewUnstartedServer(h)
	_ = s.Listener.Close()
	s.Listener = listener
	s.Start()
	return s, nil
}
func cleanEnv() []string {
	env := []string{}
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "SF_") {
			env = append(env, v)
		}
	}
	return append(env, "SF_BOOTSTRAP_ADMIN_PASSWORD="+bootstrapPassword, "SF_META_DSN=")
}
func startServe(ctx context.Context, binary, work, proxy string) (*apiClient, func() error, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	address := "http://" + listener.Addr().String()
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	client, err := newClient(address)
	if err != nil {
		return nil, nil, err
	}
	config := fmt.Sprintf("Name: datasource-acceptance\nHost: 127.0.0.1\nPort: %d\nTimeout: 90000\nDataDir: %q\nCatalog:\n  AutoInstallBuiltin: false\nHealth:\n  Interval: 24h\nSecurity:\n  CookieSecure: false\n  EgressProxy: %q\n  EgressAllowlist: [127.0.0.1/32]\nMetadata:\n  Dialect: sqlite\n  DSN: \"\"\nLog:\n  Level: error\n", port, filepath.Join(work, "data"), proxy)
	path := filepath.Join(work, "config.yaml")
	if err = os.WriteFile(path, []byte(config), 0600); err != nil {
		return nil, nil, err
	}
	log, err := os.Create(filepath.Join(work, "serve.log"))
	if err != nil {
		return nil, nil, err
	}
	command := exec.Command(binary, "serve", "--config", path)
	command.Env = cleanEnv()
	command.Stdout, command.Stderr = log, log
	if err = command.Start(); err != nil {
		_ = log.Close()
		return nil, nil, err
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	stop := func() error {
		defer log.Close()
		client.http.CloseIdleConnections()
		_ = command.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-done:
			return err
		case <-time.After(20 * time.Second):
			_ = command.Process.Kill()
			<-done
			return fmt.Errorf("serve required forced termination")
		}
	}
	deadline := time.NewTimer(120 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			_ = log.Close()
			return nil, nil, fmt.Errorf("serve exited before readiness: %v", err)
		case <-ctx.Done():
			_ = stop()
			return nil, nil, ctx.Err()
		case <-deadline.C:
			_ = stop()
			return nil, nil, fmt.Errorf("serve readiness timeout")
		case <-ticker.C:
			if client.call(ctx, "GET", "/readyz", nil, nil) == nil {
				return client, stop, nil
			}
		}
	}
}
