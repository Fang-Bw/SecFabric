package dataquery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestSavedStateWindowAndNonFailureSourceStatuses(t *testing.T) {
	s := &Service{options: Options{}.defaults()}
	for _, kind := range []string{"risk", "event"} {
		k, _ := datakind.Lookup(kind)
		r := Request{Kind: kind, Time: filter.TimeSpec{Earliest: "2020-01-01T00:00:00Z", Latest: "2021-01-01T00:00:00Z"}}
		_, _, _, err := s.validateRequest(&r, k)
		if kind == "risk" {
			require.NoError(t, err)
		} else {
			require.Error(t, err)
		}
	}
	for _, status := range []string{"ok", "unconfigured", "unsupported"} {
		require.False(t, sourceFailed(Source{Status: status}))
	}
	for _, status := range []string{"error", "timeout"} {
		require.True(t, sourceFailed(Source{Status: status}))
	}
	require.Equal(t, "unsupported", sourceError(model.Device{}, "", &executor.Error{Code: "SF_UPSTREAM_NOT_FOUND"}).Status)
}

func TestCurrentStateIgnoresSavedEventWindowAndFiltersVendorTime(t *testing.T) {
	p, report := pkgspec.Load("../../packages/demo/demo-scanner")
	require.Empty(t, report.Errors)
	d, ok := p.Dataset("vulnerability")
	require.True(t, ok)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Empty(t, r.URL.Query().Get("from"))
		_ = json.NewEncoder(w).Encode(map[string]any{"results": []any{map[string]any{"event_time": "2020-01-01T00:00:00Z", "data_type": "", "severity": 1}}, "total": 1})
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	s := &Service{executor: e, options: Options{}.defaults()}
	device := executor.Device{ID: "state-test", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secret: map[string]any{"credential": "fake-state-key"}}
	at := time.Date(2026, 10, 7, 12, 0, 0, 0, time.UTC)
	ctx := expr.WithNow(context.Background(), at)
	k, _ := p.DataKind("vulnerability")
	for _, filtered := range []bool{false, true} {
		n := filter.Node{}
		if filtered {
			n = filter.Node{Field: "last_seen", Op: "gte", Value: "2026-01-01T00:00:00Z"}
		}
		matcher, err := filter.Compile(n, k.FieldMap())
		require.NoError(t, err)
		source, rows := s.fetchDataset(ctx, model.Device{ID: 1}, device, d, Request{Filter: n}, filter.TimeRange{From: at.Add(-48 * time.Hour), To: at.Add(-24 * time.Hour)}, matcher, 100)
		require.Equal(t, "ok", source.Status)
		require.Zero(t, source.MappingErrors)
		if filtered {
			require.Empty(t, rows)
		} else {
			require.Len(t, rows, 1)
			require.Equal(t, "2026-10-07T12:00:00Z", rows[0]["event_time"])
		}
	}
}

func TestDatasetUnconfiguredDoesNotCallDevice(t *testing.T) {
	p, report := pkgspec.Load("../../packages/hids/qingteng-hids-v5")
	require.Empty(t, report.Errors)
	d, _ := p.Dataset("baseline-results")
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(500) }))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	s := &Service{executor: e, options: Options{}.defaults()}
	matcher, err := filter.Compile(filter.Node{}, nil)
	require.NoError(t, err)
	source, rows := s.fetchDataset(context.Background(), model.Device{ID: 1}, executor.Device{ID: "missing", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"token": "fake-token"}}, d, Request{}, filter.TimeRange{}, matcher, 10)
	require.Equal(t, "unconfigured", source.Status)
	require.Zero(t, calls.Load())
	require.Empty(t, rows)
	b, err := json.Marshal(source)
	require.NoError(t, err)
	require.Contains(t, string(b), "baseline_task_id")
	require.Contains(t, string(b), "baseline_id")
}

func TestDatasetTimeoutIsCappedBySearchDeadline(t *testing.T) {
	p, report := pkgspec.Load("../../packages/demo/demo-scanner")
	require.Empty(t, report.Errors)
	d, _ := p.Dataset("vulnerability")
	require.NoError(t, json.Unmarshal([]byte(`{"timeout":"5s"}`), &d.Limits))
	var stall atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if stall.Load() {
			<-r.Context().Done()
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(80 * time.Millisecond):
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": []any{}, "total": 0})
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	s := &Service{executor: e, options: Options{DeviceTimeout: 10 * time.Millisecond}.defaults()}
	matcher, err := filter.Compile(filter.Node{}, nil)
	require.NoError(t, err)
	device := executor.Device{ID: "timeout-test", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secret: map[string]any{"credential": "fake-timeout-key"}}
	for _, duration := range []time.Duration{10 * time.Second, 20 * time.Millisecond} {
		stall.Store(duration < time.Second)
		ctx, cancel := context.WithTimeout(context.Background(), duration)
		source, _ := s.fetchDataset(ctx, model.Device{ID: 1}, device, d, Request{}, filter.TimeRange{}, matcher, 10)
		cancel()
		if duration > time.Second {
			require.Equal(t, "ok", source.Status)
		} else {
			require.Equal(t, "timeout", source.Status, "source error: %s", source.ErrorCode)
		}
	}
	// With no override, the deployment default is still enforced.
	d.Limits = pkgspec.DatasetLimits{}
	source, _ := s.fetchDataset(context.Background(), model.Device{ID: 1}, device, d, Request{}, filter.TimeRange{}, matcher, 10)
	require.Equal(t, "timeout", source.Status)
}
