package mock

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestC2QianxinMockContracts(t *testing.T) {
	for _, id := range []string{"ndr/qianxin-skyeye-v4-0-14-0-sp2", "siem/qianxin-ngsoc-v4-15-1"} {
		t.Run(id, func(t *testing.T) { testC2Package(t, id) })
	}
}

func testC2Package(t *testing.T, id string) {
	t.Helper()
	p, report := pkgspec.Load("../../packages/" + id)
	require.Empty(t, report.Errors, report.String())
	simulator, err := New(id, Options{Credential: "fake-c2-credential", Seed: 42})
	require.NoError(t, err)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); simulator.ServeHTTP(w, r) }))
	defer server.Close()
	var spec *DemoDeviceSpec
	for _, d := range List() {
		if d.ID == id {
			spec = d.Demo
		}
	}
	require.NotNil(t, spec)
	require.True(t, spec.Probe)
	require.Equal(t, "c2-qianxin-demo", spec.Labels["site"])
	config, secrets := spec.Credentials(p, server.URL, "fake-c2-credential")
	e := executor.New(executor.Options{})
	defer e.Close()
	device := executor.Device{ID: id, PackageRef: p, Config: config, Secret: secrets}
	for _, c := range p.Cases {
		testC2Case(t, e, device, c, &calls)
	}
	_, err = runner.New(e).Execute(context.Background(), device, "device.health", nil, 0)
	require.NoError(t, err)
	for key := range secrets {
		secrets[key] = "fake-wrong-credential"
	}
	device.ID += "-wrong"
	_, err = e.Invoke(context.Background(), device, p.Probe.Operation, p.Probe.Input)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "fake-wrong-credential")
	require.NotContains(t, err.Error(), "fake-c2-credential")
}

func testC2Case(t *testing.T, e *executor.Executor, d executor.Device, c pkgspec.TestCase, calls *atomic.Int32) {
	t.Helper()
	// Dataset rows and paging are verified by the package and vendor dataset tests.
	if c.Dataset != "" || (!c.Expect.Success && c.Expect.Code != "SF_OPERATION_NOT_FOUND") {
		return
	}
	t.Run(c.Name, func(t *testing.T) {
		before := calls.Load()
		input := c.Input
		if slices.Contains([]string{"alert.query", "alert.filter_options", "dashboard.query"}, c.Operation) {
			// Raw generated requests require explicit wire inputs; retain the
			// independent simulator's nonce, paging and time-range validation.
			input = map[string]any{"query": map[string]any{"r": "123456", "offset": "1", "limit": "20", "start_time": "0", "end_time": strconv.FormatInt(time.Now().UnixMilli(), 10)}}
		}
		result, err := e.Invoke(context.Background(), d, c.Operation, input)
		if c.Expect.Code == "SF_OPERATION_NOT_FOUND" {
			require.Error(t, err)
			require.Equal(t, before, calls.Load())
			return
		}
		require.NoError(t, err)
		require.NotNil(t, result.Data)
		require.Greater(t, calls.Load(), before)
	})
}
