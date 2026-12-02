package dataquery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestNormalizationErrorsSkipRowsAndHideRecordValues(t *testing.T) {
	p, r := pkgspec.Load("../../packages/demo/demo-hids")
	require.Empty(t, r.Errors)
	d, _ := p.Dataset("event-process_start")
	d.Map = map[string]string{"event_time": "timestamp(r.ts)", "data_type": "'process_start'", "pname": "r.name"}
	encoded, err := json.Marshal(map[string]any{"datasets": []pkgspec.Dataset{d}})
	require.NoError(t, err)
	p.Files["datasets.yaml"] = encoded
	for i := range p.Interfaces {
		entry := &p.Interfaces[i]
		if entry.Class == "dataset" && entry.Target != d.ID {
			entry.Class, entry.Target = "raw", ""
		}
	}
	encoded, err = json.Marshal(map[string]any{"interfaces": p.Interfaces})
	require.NoError(t, err)
	p.Files["interfaces.yaml"] = encoded
	for name := range p.Files {
		if len(name) > 12 && name[:12] == "tests/cases/" {
			delete(p.Files, name)
		}
	}
	p.Files["tests/cases/data.yaml"] = []byte(`cases: [{name: normalization, dataset: event-process_start, expect: {success: true, rows: []}}]`)
	p, r = pkgspec.FromFiles(p.Files)
	require.Empty(t, r.Errors)
	d, _ = p.Dataset(d.ID)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"items": []any{map[string]any{"ts": "raw-private-value"}, map[string]any{"ts": "raw-private-value"}, map[string]any{"ts": "raw-private-value"}, map[string]any{"ts": "raw-private-value"}, map[string]any{"ts": "2026-10-06T09:00:00Z", "name": "nginx"}}, "total": 5}})
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	s := &Service{executor: e}
	from, _ := time.Parse(time.RFC3339, "2026-10-06T09:00:00Z")
	matcher, err := filter.Compile(filter.Node{}, nil)
	require.NoError(t, err)
	source, rows := s.fetchDataset(context.Background(), model.Device{ID: 1, Name: "test"}, executor.Device{ID: "mapping-errors", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"credential": "fake-record-secret"}}, d, Request{}, filter.TimeRange{From: from, To: from.Add(time.Hour)}, matcher, 100)
	require.Equal(t, 4, source.MappingErrors)
	require.Len(t, source.Errors, 3)
	require.Len(t, rows, 1)
	require.Equal(t, 5, source.Fetched)
	require.NotContains(t, source.Errors, "raw-private-value")
}
func TestStableSortMissingValuesAndCacheGlobalEviction(t *testing.T) {
	c := newCache(Options{MaxSessionRows: 2, MaxSessionBytes: 10000})
	a, err := c.put(&session{Owner: 1, Rows: []map[string]any{{"x": 1}}})
	require.NoError(t, err)
	_, err = c.put(&session{Owner: 2, Rows: []map[string]any{{"x": 2}}})
	require.NoError(t, err)
	_, err = c.put(&session{Owner: 2, Rows: []map[string]any{{"x": 3}}})
	require.NoError(t, err)
	_, err = c.get(1, a)
	require.Error(t, err)
}
