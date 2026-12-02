package dataquery_test

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/demo/datasources"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

// The latency budget is asserted only under `make perf` (SF_TEST_PERF=1), which
// runs this test alone; inside the parallel default suite wall-clock time is
// dominated by CPU contention, so that run uses a small cap and only checks it is
// saturated on every source.
func TestFederationFiveSourcePerformance(t *testing.T) {
	perf := os.Getenv("SF_TEST_PERF") == "1"
	samples, sourceCap := 3, 500
	if perf {
		samples, sourceCap = 20, 5000
	}
	f := testutil.Setup(t)
	exec := executor.New(executor.Options{})
	defer exec.Close()
	keys, err := secret.Load(t.TempDir(), nil)
	require.NoError(t, err)
	reg := registry.New(f.DB, f.Auth, true)
	devices := device.New(f.DB, f.Auth, reg, keys, exec)
	for _, name := range datasources.Names {
		imported, err := reg.ImportSystem(context.Background(), filepath.Join("../../packages/demo", "demo-"+name))
		require.NoError(t, err)
		server := httptest.NewServer(datasources.New(datasources.Options{Name: name, Seed: 42, Credential: "fake-performance-key", RowsPerHour: 5000}))
		defer server.Close()
		_, err = devices.Create(f.Context, device.WriteInput{Name: name, PackageName: "demo-" + name, PackageVersion: imported.Package.Version, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secrets: map[string]any{"credential": "fake-performance-key"}})
		require.NoError(t, err)
	}
	svc := dataquery.New(f.DB, f.Auth, devices, exec, dataquery.Options{MaxRowsPerDevice: sourceCap})
	durations := []time.Duration{}
	fetched := 0
	for range samples {
		started := time.Now()
		total := 0
		for _, r := range []dataquery.Request{{Kind: "event", DataTypes: []string{"process_start", "network_connection"}}, {Kind: "vulnerability"}, {Kind: "intel", DataTypes: []string{"ip"}}} {
			r.Time = filter.TimeSpec{Earliest: "-1h", Latest: "now"}
			result, err := svc.Search(f.Context, r)
			require.NoError(t, err)
			total += result.Basis.Fetched
			for _, source := range result.Sources {
				require.Equal(t, "ok", source.Status)
			}
		}
		require.Equal(t, 5*sourceCap, total, "saturate the row cap on all five sources")
		fetched = total
		durations = append(durations, time.Since(started))
	}
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	p95 := durations[(len(durations)*95+99)/100-1]
	t.Logf("five-source recent-hour workload: samples=%d sourceCap=%d fetched=%d p50=%s p95=%s max=%s", samples, sourceCap, fetched, durations[(len(durations)-1)/2], p95, durations[len(durations)-1])
	if perf {
		require.Less(t, p95, 3*time.Second)
	}
}
