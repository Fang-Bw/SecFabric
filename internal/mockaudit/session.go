package mockaudit

import (
	"context"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
)

const credential = "fake-mock-audit-credential"

var auditTime = time.Date(2026, 10, 8, 4, 0, 0, 0, time.UTC)

type session struct {
	server *httptest.Server
	exec   *executor.Executor
	device executor.Device
	trace  *traffic
}

// Each check owns a new simulator and executor. Writes cannot contaminate later
// reads, and neither author-supplied URLs nor environment proxies select a target.
func start(p *pkgspec.Package, definition mock.Definition, c pkgspec.TestCase, readonly bool) (*session, error) {
	h, err := mock.New(definition.ID, mock.Options{Seed: 42, Credential: credential})
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	trace := &traffic{handler: h, statuses: map[int]bool{}}
	server := httptest.NewUnstartedServer(trace)
	_ = server.Listener.Close()
	server.Listener = listener
	server.Start()
	config, secrets, err := credentials(p, definition, c, server.URL, !readonly)
	if err != nil {
		server.Close()
		return nil, err
	}
	copy := *p
	copy.Connector.HTTP.BaseURL = server.URL
	exec := executor.New(executor.Options{ReadOnly: readonly, RetryDelay: time.Millisecond})
	return &session{server, exec, executor.Device{ID: "mock-audit", PackageRef: &copy, Config: config, Secret: secrets}, trace}, nil
}

func (s *session) close() {
	s.exec.Close()
	s.server.Close()
}

func credentials(p *pkgspec.Package, definition mock.Definition, c pkgspec.TestCase, address string, mutation bool) (map[string]any, map[string]any, error) {
	values := map[string]any{}
	maps.Copy(values, c.Config)
	secrets := map[string]any{}
	if definition.Demo != nil {
		config, secret := definition.Demo.Credentials(p, address, credential)
		maps.Copy(values, config)
		maps.Copy(secrets, secret)
	} else {
		values["username"] = "demo"
		secrets = syntheticSecrets(p)
	}
	if mutation {
		// Explicit successful offline-case confirmations apply only inside this
		// private simulator, never to a persisted device or its verification tier.
		for key, value := range c.Config {
			if _, ok := value.(bool); ok {
				values[key] = value
			}
		}
	}
	values["base_url"] = address
	maps.Copy(values, secrets)
	normalized, err := schema.Defaults(p.Connector.Credentials, values)
	if err != nil {
		return nil, nil, err
	}
	config, secret := map[string]any{}, map[string]any{}
	properties, _ := p.Connector.Credentials["properties"].(map[string]any)
	for key, value := range normalized.(map[string]any) {
		property, _ := properties[key].(map[string]any)
		if property["x-sf-secret"] == true {
			secret[key] = value
		} else {
			config[key] = value
		}
	}
	return config, secret, nil
}

// traffic stores no request/response bodies, headers, URLs or credentials.
type traffic struct {
	handler  http.Handler
	mu       sync.Mutex
	requests int
	statuses map[int]bool
}

func (t *traffic) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	recorder := &statusWriter{ResponseWriter: w, status: 200}
	t.handler.ServeHTTP(recorder, r)
	t.mu.Lock()
	defer t.mu.Unlock()
	t.requests++
	t.statuses[recorder.status] = true
}

func (t *traffic) snapshot() (int, []int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	statuses := []int{}
	for status := range t.statuses {
		statuses = append(statuses, status)
	}
	sort.Ints(statuses)
	return t.requests, statuses
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func fixedContext(ctx context.Context) context.Context { return expr.WithNow(ctx, auditTime) }
