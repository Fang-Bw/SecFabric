package skyeye

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestC2SkyeyeBlankFiltersAndPageSemantics(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/ndr/qianxin-skyeye-v4-0-14-0-sp2")
	require.Empty(t, report.Errors, report.String())
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		q := r.URL.Query()
		require.NotContains(t, q, "threat_name")
		require.NotContains(t, q, "staff_name")
		require.Equal(t, "1", q.Get("offset"))
		require.Equal(t, "20", q.Get("limit"))
		require.Equal(t, "1790812800000", q.Get("start_time"))
		require.Equal(t, "1791417600000", q.Get("end_time"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":200,"data":{"status":1000,"items":[],"total":0}}`))
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "fixture", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"csrf_token": "fake-csrf", "cookie": "session=fake-cookie"}}
	ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC))
	_, err := e.Invoke(ctx, d, "alert.list", map[string]any{"threat_name": "  "})
	require.NoError(t, err)
	require.EqualValues(t, 1, calls.Load())
	for _, input := range []map[string]any{{"offset": 0}, {"alarm_sip": "192.0.2.9"}} {
		_, err = e.Invoke(ctx, d, "alert.list", input)
		require.Error(t, err)
	}
	require.EqualValues(t, 1, calls.Load(), "invalid filters must fail before transport")
}
