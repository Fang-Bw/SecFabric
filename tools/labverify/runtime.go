package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/JimWen/secfabric/internal/pkgspec"
)

const bootstrap = "fake-lab-bootstrap-password"
const password = "fake-lab-changed-password"

type runtime struct {
	origin  string
	client  *http.Client
	command *exec.Cmd
	done    chan error
	proxy   *httptest.Server
	work    string
}

func listener() (net.Listener, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, errors.New("cannot allocate owned listener")
	}
	port := l.Addr().(*net.TCPAddr).Port
	if port >= 8080 && port <= 8083 {
		l.Close()
		return nil, errors.New("reserved listener denied")
	}
	return l, nil
}
func start(ctx context.Context, binary string, guard *outbound) (*runtime, error) {
	work, err := os.MkdirTemp("", "secfabric-lab-")
	if err != nil {
		return nil, errors.New("cannot create private runtime")
	}
	r := &runtime{work: work}
	l, err := listener()
	if err != nil {
		r.close()
		return nil, err
	}
	r.proxy = httptest.NewUnstartedServer(guard)
	r.proxy.Listener.Close()
	r.proxy.Listener = l
	r.proxy.Start()
	l, err = listener()
	if err != nil {
		r.close()
		return nil, err
	}
	port := l.Addr().(*net.TCPAddr).Port
	r.origin = "http://" + l.Addr().String()
	l.Close()
	cfg := fmt.Sprintf("Name: laboratory\nHost: 127.0.0.1\nPort: %d\nTimeout: 120000\nDataDir: %q\nCatalog:\n  AutoInstallBuiltin: false\nHealth:\n  Interval: 24h\nSecurity:\n  CookieSecure: false\n  EgressProxy: %q\nMetadata:\n  Dialect: sqlite\n  DSN: \"\"\nLog:\n  Level: error\n", port, filepath.Join(work, "data"), r.proxy.URL)
	path := filepath.Join(work, "config.yaml")
	if err = os.WriteFile(path, []byte(cfg), 0600); err != nil {
		r.close()
		return nil, errors.New("cannot write runtime configuration")
	}
	jar, _ := cookiejar.New(nil)
	r.client = &http.Client{Jar: jar, Transport: &http.Transport{Proxy: nil}, Timeout: 120 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r.command = exec.Command(binary, "serve", "--config", path)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "SF_") {
			r.command.Env = append(r.command.Env, entry)
		}
	}
	r.command.Env = append(r.command.Env, "SF_BOOTSTRAP_ADMIN_PASSWORD="+bootstrap)
	// A laboratory server can include private upstream values in errors. Never log them.
	r.command.Stdout = io.Discard
	r.command.Stderr = io.Discard
	if err = r.command.Start(); err != nil {
		r.command = nil
		r.close()
		return nil, errors.New("cannot start binary")
	}
	r.done = make(chan error, 1)
	go func() { r.done <- r.command.Wait() }()
	deadline := time.NewTimer(120 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			r.close()
			return nil, errors.New("runtime canceled")
		case <-r.done:
			r.command = nil
			r.close()
			return nil, errors.New("binary exited before readiness")
		case <-deadline.C:
			r.close()
			return nil, errors.New("binary readiness timed out")
		case <-ticker.C:
			if r.call(ctx, "GET", "/readyz", nil, nil) == nil {
				return r, nil
			}
		}
	}
}
func (r *runtime) close() {
	if r.command != nil && r.command.Process != nil {
		_ = r.command.Process.Signal(syscall.SIGTERM)
		select {
		case <-r.done:
		case <-time.After(10 * time.Second):
			_ = r.command.Process.Kill()
			<-r.done
		}
		r.command = nil
	}
	if r.client != nil {
		r.client.CloseIdleConnections()
	}
	if r.proxy != nil {
		r.proxy.Close()
	}
	if r.work != "" {
		_ = os.RemoveAll(r.work)
	}
}
func (r *runtime) request(ctx context.Context, method, path, content string, body io.Reader, output any) error {
	req, err := http.NewRequestWithContext(ctx, method, r.origin+path, body)
	if err != nil {
		return errors.New("invalid local request")
	}
	req.Header.Set("Content-Type", content)
	req.Header.Set("X-SF-CSRF", "1")
	response, err := r.client.Do(req)
	if err != nil {
		return errors.New("local API transport failed")
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return fmt.Errorf("local API rejected request (HTTP %d)", response.StatusCode)
	}
	if output == nil {
		_, err = io.Copy(io.Discard, io.LimitReader(response.Body, 4<<20))
		return err
	}
	if json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(output) != nil {
		return errors.New("local API response invalid")
	}
	return nil
}
func (r *runtime) call(ctx context.Context, method, path string, input, output any) error {
	if input == nil {
		input = map[string]any{}
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return errors.New("local input invalid")
	}
	return r.request(ctx, method, path, "application/json", bytes.NewReader(raw), output)
}
func (r *runtime) login(ctx context.Context) error {
	if err := r.call(ctx, "POST", "/api/v1/auth/login", map[string]string{"username": "admin", "password": bootstrap}, nil); err != nil {
		return err
	}
	return r.call(ctx, "POST", "/api/v1/auth/change-password", map[string]string{"currentPassword": bootstrap, "newPassword": password}, nil)
}
func (r *runtime) install(ctx context.Context, path string) error {
	archive := filepath.Join(r.work, "package.sfpkg")
	defer os.Remove(archive)
	if pkgspec.Pack(path, archive) != nil {
		return errors.New("cannot pack reviewed package")
	}
	f, err := os.Open(archive)
	if err != nil {
		return errors.New("cannot read package archive")
	}
	defer f.Close()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "package.sfpkg")
	if err != nil {
		return err
	}
	if _, err = io.Copy(part, f); err != nil {
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	return r.request(ctx, "POST", "/api/v1/packages/import", writer.FormDataContentType(), &body, nil)
}
