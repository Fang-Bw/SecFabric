package ngsoc

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestC2NGSOCRequiredValuesAndEmptyBody(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/siem/qianxin-ngsoc-v4-15-1")
	require.Empty(t, report.Errors, report.String())
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Empty(t, body, "optional risk body must be absent when no body filter was provided")
		assert.Empty(t, r.Header.Get("Content-Type"))
		assert.Equal(t, "1", r.URL.Query().Get("viewId"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errCode":0,"data":{}}`))
	}))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "ngsoc-shapes", PackageRef: p, Config: map[string]any{"base_url": s.URL}, Secret: map[string]any{"access_token": "fake-ngsoc-token"}}
	_, err := e.Invoke(context.Background(), d, "asset_risk.list", map[string]any{"viewId": 1})
	require.NoError(t, err)
	require.EqualValues(t, 1, calls.Load())
	for _, input := range []map[string]any{{"queryParams": map[string]any{}}, {"queryParams": nil}} {
		_, err = e.Invoke(context.Background(), d, "alert.list", input)
		require.Error(t, err)
	}
	_, err = e.Invoke(context.Background(), d, "alert.summary", map[string]any{"uuid": "  "})
	require.Error(t, err)
	require.EqualValues(t, 1, calls.Load(), "blank required values must fail before transport")
}
