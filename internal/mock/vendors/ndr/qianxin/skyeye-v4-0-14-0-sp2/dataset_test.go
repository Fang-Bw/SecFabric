package skyeye

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestC2SkyeyeDatasetMockPaginationAndTime(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/qianxin-skyeye-v4-0-14-0-sp2")
	require.Empty(t, report.Errors, report.String())
	dataset, ok := p.Dataset("alert-detections")
	require.True(t, ok)
	var mu sync.Mutex
	var pages []string
	mock := New(42, "fake-c2-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		pages = append(pages, r.URL.Query().Get("offset"))
		mu.Unlock()
		mock.ServeHTTP(w, r)
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	device := executor.Device{ID: "c2-alert", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"csrf_token": "fake-c2-token", "cookie": "session=fake-c2-token"}}
	now := time.Now().UTC()
	input := map[string]any{"start_time": now.Add(-time.Hour).UnixMilli(), "end_time": now.Add(time.Minute).UnixMilli()}
	result, err := e.Invoke(context.Background(), device, dataset.Operation, input, executor.WithLimit(5000))
	require.NoError(t, err)
	require.Len(t, result.Items, 21)
	require.Equal(t, 2, result.Pages)
	require.False(t, result.Truncated)
	mu.Lock()
	require.Equal(t, []string{"1", "2"}, pages)
	mu.Unlock()
	for _, raw := range result.Items {
		row, err := dataset.Normalize(context.Background(), raw)
		require.NoError(t, err)
		require.Equal(t, "other", row["data_type"])
		require.Equal(t, "198.51.100.84", row["src_ip"])
		require.Equal(t, "192.0.2.84", row["dst_ip"])
		require.EqualValues(t, 3, row["severity"])
		occurred, err := time.Parse(time.RFC3339, row["event_time"].(string))
		require.NoError(t, err)
		require.True(t, occurred.Before(now), "alert time must be the vendor occurrence time")
	}
	input["start_time"] = now.Add(time.Hour).UnixMilli()
	input["end_time"] = now.Add(2 * time.Hour).UnixMilli()
	empty, err := e.Invoke(context.Background(), device, dataset.Operation, input)
	require.NoError(t, err)
	require.Empty(t, empty.Items)
}
