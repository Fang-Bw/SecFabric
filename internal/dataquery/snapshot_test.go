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
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestCollectionClockRespectsSnapshotAndHistoricalRange(t *testing.T) {
	p, report := pkgspec.Load("../../packages/demo/demo-hids")
	require.Empty(t, report.Errors)
	for i := range p.Datasets {
		if p.Datasets[i].ID == "event-process_start" {
			p.Datasets[i].Map = map[string]string{"event_time": "now", "data_type": "'process_start'", "pname": "r.name"}
		}
	}
	encoded, err := json.Marshal(map[string]any{"datasets": p.Datasets})
	require.NoError(t, err)
	p.Files["datasets.yaml"] = encoded
	p, report = pkgspec.FromFiles(p.Files)
	require.Empty(t, report.Errors)
	d, _ := p.Dataset("event-process_start")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"items": []any{map[string]any{"name": "inventory"}}, "total": 1}})
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	s := &Service{executor: e}
	matcher, err := filter.Compile(filter.Node{}, nil)
	require.NoError(t, err)
	at := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	ctx := expr.WithNow(context.Background(), at.Add(-time.Nanosecond))
	device := executor.Device{ID: "snapshot", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"credential": "fake-snapshot-key"}}
	for _, historical := range []bool{false, true} {
		to := at
		if historical {
			to = to.Add(-24 * time.Hour)
		}
		source, rows := s.fetchDataset(ctx, model.Device{ID: 1}, device, d, Request{}, filter.TimeRange{From: to.Add(-time.Hour), To: to}, matcher, 100)
		require.Equal(t, "ok", source.Status)
		require.Zero(t, source.MappingErrors)
		if historical {
			require.Empty(t, rows)
		} else {
			require.Len(t, rows, 1)
			require.Equal(t, "2026-10-06T23:59:59.999999999Z", rows[0]["event_time"])
		}
	}
}
