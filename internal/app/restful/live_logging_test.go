package restful

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/JimWen/secfabric/internal/dal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/logx"
)

// Bound production handlers differ from Application.Handler: go-zero separately
// decorates the not-found handler, which also hosts the SPA. Exercise that exact
// handler after Server.StartWithOpts has bound routes, not the test route copy.
func TestLiveServerVerboseFallbackNeverLogsCredentials(t *testing.T) {
	db, err := dal.Open(dal.Config{DataDir: t.TempDir()})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = pool.Close() })
	config := DefaultConfig()
	config.DataDir = t.TempDir()
	config.Verbose = true
	config.Middlewares.Log = true
	app, err := New(config, db)
	require.NoError(t, err)
	t.Cleanup(app.Close)
	live := boundServerHandler(t, app)

	var logs synchronizedLogBuffer
	previous := logx.Reset()
	logx.SetWriter(logx.NewWriter(&logs))
	t.Cleanup(func() { logx.SetWriter(previous) })
	logx.Info("test-only-log-capture-active")
	server := httptest.NewServer(live)
	t.Cleanup(server.Close)

	const cookie = "test-only-live-cookie-secret"
	const bearer = "sfp_test-only-live-bearer-secret"
	const password = "test-only-live-password-secret"
	for _, test := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/api/v1/unknown", 404},
		{"GET", "/system/users", 200},
		{"POST", "/api/v1/unknown", 404},
	} {
		request, err := http.NewRequest(test.method, server.URL+test.path, strings.NewReader(`{"password":"`+password+`"}`))
		require.NoError(t, err)
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Cookie", "sf_session="+cookie)
		request.Header.Set("Authorization", "Bearer "+bearer)
		response, err := server.Client().Do(request)
		require.NoError(t, err)
		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, test.status, response.StatusCode, string(body))
		require.NotEmpty(t, response.Header.Get("X-Request-ID"))
	}
	server.Close()
	output := logs.String()
	require.Contains(t, output, "test-only-log-capture-active", "the test must actually capture enabled logging")
	for _, marker := range []string{cookie, bearer, password, "Cookie:", "Authorization:"} {
		assert.NotContains(t, output, marker)
	}
}

func boundServerHandler(t *testing.T, app *Application) (handler http.Handler) {
	t.Helper()
	// Stop in the public StartOption hook, after go-zero bound the real router but
	// before it enters its process-wide listener/shutdown lifecycle. No production
	// implementation or framework private field is replaced for this test.
	sentinel := new(int)
	defer func() { require.Same(t, sentinel, recover()); require.NotNil(t, handler) }()
	app.Server.StartWithOpts(func(server *http.Server) { handler = server.Handler; panic(sentinel) })
	return handler
}

type synchronizedLogBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *synchronizedLogBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(data)
}
func (b *synchronizedLogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}
