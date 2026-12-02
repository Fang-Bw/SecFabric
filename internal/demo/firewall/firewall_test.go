package firewall

import (
	"context"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDemoPackageAndReadOperations(t *testing.T) {
	p, report := pkgspec.Load("../../../packages/demo/demo-firewall")
	require.Empty(t, report.Errors)
	require.Empty(t, report.Warnings)
	fw := New(Options{Username: "demo", Password: "fake-demo-password"})
	server := httptest.NewServer(fw)
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "demo-test", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secret: map[string]any{"password": "fake-demo-password"}}
	_, err := e.Invoke(context.Background(), d, "blocklist.add", map[string]any{"ip": "192.0.2.1", "expireAt": "2030-01-01T00:00:00Z", "comment": "test"})
	require.NoError(t, err)
	for _, op := range p.Operations {
		if op.Kind != "readonly" {
			continue
		}
		r, err := e.Invoke(context.Background(), d, op.ID, map[string]any{"ip": "192.0.2.1", "from": "2026-10-06T09:00:00Z", "to": "2026-10-06T10:00:00Z"})
		require.NoError(t, err, op.ID)
		require.Equal(t, 200, r.Status)
	}
	fw.ExpireSessions()
	_, err = e.Invoke(context.Background(), d, "system.info", nil)
	require.NoError(t, err)
	_, err = e.Invoke(context.Background(), d, "blocklist.remove", map[string]any{"ip": "192.0.2.1"})
	require.NoError(t, err)
	r, err := e.Invoke(context.Background(), d, "blocklist.get", map[string]any{"ip": "192.0.2.1"})
	require.NoError(t, err)
	require.Equal(t, false, r.Data.(map[string]any)["exists"])
	fw.SetFaults(Faults{Down: true})
	_, err = e.Invoke(context.Background(), d, "system.info", nil)
	require.Error(t, err)
	fw.SetFaults(Faults{FailureRate: 1})
	_, err = e.Invoke(context.Background(), d, "system.info", nil)
	require.Error(t, err)
	fw.SetFaults(Faults{Delay: time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err = e.Invoke(ctx, d, "system.info", nil)
	require.Error(t, err)
}
