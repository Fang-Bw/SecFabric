package mockvendor

import (
	"context"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"testing"
)

func TestOwnedDecisionRollbackPreservesExisting(t *testing.T) {
	p, report := pkgspec.Load("../../../../../../packages/intel/crowdsec-security-engine")
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewServer(New(11, "fake-b1-password"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "crowdsec-b1", PackageRef: p, Config: map[string]any{"base_url": s.URL, "machine_id": "fake-b1-machine"}, Secret: map[string]any{"password": "fake-b1-password", "api_key": "fake-b1-password"}}
	r := runner.New(e)
	ctx := context.Background()
	input := map[string]any{"ip": "192.0.2.91", "reason": "B1 lifecycle", "ttl": "1h"}
	read := func() int {
		result, err := r.Execute(ctx, d, "blocklist.read", map[string]any{"target": "192.0.2.91"}, 0)
		require.NoError(t, err)
		return len(result.Items)
	}
	require.Zero(t, read(), "no story IOC may be preseeded")
	applied, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	require.Equal(t, 1, read())
	repeated, err := r.Apply(ctx, d, "network.block_ip", input, nil)
	require.NoError(t, err)
	_, err = r.Rollback(ctx, d, "network.block_ip", repeated, nil)
	require.NoError(t, err)
	require.Equal(t, 1, read())
	_, err = r.Rollback(ctx, d, "network.block_ip", applied, nil)
	require.NoError(t, err)
	require.Zero(t, read())
}
func TestRejectUnauthenticatedAndUnknownRequests(t *testing.T) {
	h := New(11, "fake-b1-password")
	for _, tc := range []struct {
		path   string
		status int
	}{{"/v1/alerts", 401}, {"/unknown", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		require.Equal(t, tc.status, w.Code)
	}
}
