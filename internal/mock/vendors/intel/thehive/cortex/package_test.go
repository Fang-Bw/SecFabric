package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"strings"
	"testing"
)

func newClient(t *testing.T) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load("../../../../../../packages/intel/thehive-cortex")
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewServer(New(42, "fake-root-mock-key"))
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: "root-mock", PackageRef: p, Config: map[string]any{"base_url": s.URL}, Secret: map[string]any{"api_key": "fake-root-mock-key"}}
}
func call(t *testing.T, e *executor.Executor, d executor.Device, op string, input map[string]any) executor.Result {
	t.Helper()
	r, err := e.Invoke(context.Background(), d, op, input)
	require.NoError(t, err, op)
	return r
}
func TestMockRejectsInvalidRequests(t *testing.T) {
	h := New(42, "fake-root-mock-key")
	for _, tc := range []struct {
		method, path, body, auth string
		want                     int
	}{
		{"GET", "/api/analyzer", "{}", "wrong", 401},
		{"GET", "/unknown", "", "Bearer fake-root-mock-key", 404},
		{"POST", "/api/analyzer/synthetic-analyzer/run", "{", "Bearer fake-root-mock-key", 400},
		{"POST", "/api/analyzer/synthetic-analyzer/run", "{}", "Bearer fake-root-mock-key", 400},
		{"POST", "/api/analyzer/synthetic-analyzer/run", "{} {}", "Bearer fake-root-mock-key", 400},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Authorization", tc.auth)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		require.Equal(t, tc.want, w.Code, tc.path+" "+tc.body)
		require.NotContains(t, w.Body.String(), "fake-root-mock-key")
	}
}

func TestCortexAnalyzeThenFindJob(t *testing.T) {
	e, d := newClient(t)
	require.Empty(t, call(t, e, d, "jobs.list", map[string]any{"data": "fresh-observable.example"}).Items)
	analyzers := call(t, e, d, "analyzers.list", nil)
	require.NotEmpty(t, analyzers.Items)
	aid := analyzers.Items[0].(map[string]any)["id"].(string)
	result := call(t, e, d, "jobs.analyze", map[string]any{"analyzer_id": aid, "observable": map[string]any{"data": "fresh-observable.example", "dataType": "domain"}})
	job := result.Data.(map[string]any)
	id := job["id"].(string)
	found := call(t, e, d, "jobs.list", map[string]any{"data": "fresh-observable.example", "data_type": "domain", "analyzer": aid})
	require.Len(t, found.Items, 1)
	require.Equal(t, id, found.Items[0].(map[string]any)["id"])
	require.Empty(t, call(t, e, d, "jobs.list", map[string]any{"data": "uncreated.example"}).Items)
	status := call(t, e, d, "jobs.status", map[string]any{"job_id": id})
	require.Equal(t, "Success", status.Data.(map[string]any)["status"])
	report := call(t, e, d, "jobs.report", map[string]any{"job_id": id})
	require.Contains(t, report.Data.(map[string]any), "report")
	_, err := e.Invoke(context.Background(), d, "jobs.status", map[string]any{"job_id": "missing"})
	require.Error(t, err)
}

func TestCortexRangeAndTypeFilter(t *testing.T) {
	e, d := newClient(t)
	for _, value := range []string{"first.example", "second.example"} {
		call(t, e, d, "jobs.analyze", map[string]any{"analyzer_id": "synthetic-analyzer", "observable": map[string]any{"data": value, "dataType": "domain"}})
	}
	first := call(t, e, d, "jobs.list", map[string]any{"range": "0-0"})
	second := call(t, e, d, "jobs.list", map[string]any{"range": "1-1"})
	require.Len(t, first.Items, 1)
	require.Len(t, second.Items, 1)
	require.NotEqual(t, first.Items[0], second.Items[0])
	require.Empty(t, call(t, e, d, "jobs.list", map[string]any{"data_type": "ip"}).Items)
}

func TestCortexAnalyzerTypeEndpoint(t *testing.T) {
	e, d := newClient(t)
	supported := call(t, e, d, "analyzers.by_type", map[string]any{"data_type": "domain"})
	require.Len(t, supported.Items, 1)
	unsupported := call(t, e, d, "analyzers.by_type", map[string]any{"data_type": "unsupported"})
	require.Empty(t, unsupported.Items)
}
