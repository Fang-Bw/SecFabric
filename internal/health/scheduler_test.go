package health_test

import (
	"bytes"
	"context"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/demo/firewall"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/health"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestHealthLeaseSingleExecutionAndStateTransitions(t *testing.T) {
	exerciseHealth(t, testutil.Setup(t))
}

func TestPostgresHealthLeaseSingleExecution(t *testing.T) {
	exerciseHealth(t, testutil.Postgres(t))
}

func exerciseHealth(t *testing.T, f testutil.Metadata) {
	t.Helper()
	reg := registry.New(f.DB, f.Auth, true)
	_, err := reg.Import(f.Context, testutil.PackagePath(t))
	require.NoError(t, err)
	key, err := secret.New(bytes.Repeat([]byte{8}, 32))
	require.NoError(t, err)
	exec := executor.New(executor.Options{RetryDelay: time.Millisecond})
	defer exec.Close()
	devices := device.New(f.DB, f.Auth, reg, key, exec)
	fw := firewall.New(firewall.Options{Username: "demo", Password: "fake-health-password"})
	server := httptest.NewServer(fw)
	defer server.Close()
	d, err := devices.Create(f.Context, device.WriteInput{Name: "health", PackageName: "demo-firewall", PackageVersion: testutil.PackageVersion(t), Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secrets: map[string]any{"password": "fake-health-password"}})
	require.NoError(t, err)
	a := health.New(f.DB, devices, health.Options{Interval: time.Minute, Concurrency: 1})
	b := health.New(f.DB, devices, health.Options{Interval: time.Minute, Concurrency: 1})
	counts := make(chan bool, 2)
	failures := make(chan error, 2)
	var group sync.WaitGroup
	for _, scheduler := range []*health.Scheduler{a, b} {
		group.Add(1)
		go func(s *health.Scheduler) {
			defer group.Done()
			ran, err := s.RunOnce(context.Background())
			counts <- ran
			failures <- err
		}(scheduler)
	}
	group.Wait()
	close(counts)
	close(failures)
	for err := range failures {
		require.NoError(t, err)
	}
	runs := 0
	for ran := range counts {
		if ran {
			runs++
		}
	}
	require.Equal(t, 1, runs)
	var row model.Device
	require.NoError(t, f.DB.First(&row, d.ID).Error)
	require.Equal(t, "healthy", row.HealthStatus)
	require.Equal(t, "1.0.0-demo", row.ProductVersion)
	require.NotNil(t, row.LastCheckedAt)
	fw.SetFaults(firewall.Faults{Down: true})
	require.NoError(t, f.DB.Exec("UPDATE sf_lease SET expires_at = ? WHERE name = ?", time.Now().UTC().Add(-time.Hour), "scheduler:health").Error)
	ran, err := b.RunOnce(context.Background())
	require.NoError(t, err)
	require.True(t, ran)
	require.NoError(t, f.DB.First(&row, d.ID).Error)
	require.Equal(t, "down", row.HealthStatus)
}
