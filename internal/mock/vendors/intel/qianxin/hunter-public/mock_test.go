package mockvendor

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestIndependentMockContract(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/qianxin-hunter-public")
	require.Empty(t, report.Errors)
	s := httptest.NewServer(New(71, "fake-domestic-key"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	for _, c := range p.Cases {
		if c.Operation == "" || p.IsHidden(c.Operation) || !c.Expect.Success {
			continue
		}
		cfg := map[string]any{}
		for k, v := range c.Config {
			cfg[k] = v
		}
		cfg["base_url"] = s.URL
		d := executor.Device{ID: "fixture", PackageRef: p, Config: cfg, Secret: c.Secret}
		_, err := e.Invoke(context.Background(), d, c.Operation, c.Input)
		require.NoError(t, err, c.Name)
		bad := map[string]any{}
		for k := range c.Secret {
			bad[k] = "wrong-fake-key"
		}
		d.Secret = bad
		_, err = e.Invoke(context.Background(), d, c.Operation, c.Input)
		require.Error(t, err, c.Name)
	}
}
func TestMockRejectsUnknownRouteAndMalformedInput(t *testing.T) {
	h := New(71, "fake-domestic-key")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/unknown", nil))
	require.Equal(t, 404, w.Code)
	r := httptest.NewRequest("GET", "/search?api-key=fake-domestic-key&search=aXA9IjE5Mi4wLjIuNzEi&page=1&page_size=10&unexpected=1", strings.NewReader(""))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, 400, w.Code)
}

func TestBatchSearchFormContract(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/qianxin-hunter-public")
	require.Empty(t, report.Errors)
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		require.Equal(t, "POST", r.Method)
		require.Equal(t, "/search/batch", r.URL.Path)
		require.Equal(t, "fake-domestic-key", r.URL.Query().Get("api-key"))
		require.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.Equal(t, "assets_limit=25&end_time=2026-10-07&fields=ip%2Cport&search=aXA9IjE5Mi4wLjIuNzEi&search_type=1", string(body))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":200,"message":"ok","data":{"task_id":17}}`)
	}))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "form", PackageRef: p, Config: map[string]any{"base_url": s.URL}, Secret: map[string]any{"api_key": "fake-domestic-key"}}
	_, err := e.Invoke(context.Background(), d, "batch.search", map[string]any{"search": `  ip="192.0.2.71"  `, "is_web": "  ", "assets_limit": 25, "fields": " ip,port ", "end_time": "2026-10-07", "search_type": "1"})
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	_, err = e.Invoke(context.Background(), d, "batch.search", map[string]any{"search": "synthetic", "file_content": "192.0.2.71"})
	require.ErrorContains(t, err, "SF_INPUT_INVALID")
	require.Equal(t, 1, calls)
}

func TestBatchSearchRejectsBlankSearch(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/qianxin-hunter-public")
	require.Empty(t, report.Errors)
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "blank-search", PackageRef: p}
	_, err := e.Invoke(context.Background(), d, "batch.search", map[string]any{"search": "  "})
	require.ErrorContains(t, err, "SF_INPUT_INVALID")
}
