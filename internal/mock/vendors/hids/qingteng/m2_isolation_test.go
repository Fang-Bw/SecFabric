package qingteng

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestM2IsolationInventoryAndReleaseRestoration(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v3-4")
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewServer(NewV34(42, "fake-m2-password"))
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	d := executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "username": "demo", "system_type": "linux", "tls_verify": true, "interface_verified": true}, Secret: map[string]any{"password": "fake-m2-password"}}
	ctx := context.Background()
	all, err := e.Invoke(ctx, d, "isolation.list", nil)
	require.NoError(t, err)
	require.Len(t, all.Items, 2)
	r := runner.New(e)
	input := map[string]any{"host": "192.0.2.41", "reason": "fake M2 restore", "mode": "network"}
	before, err := r.Execute(ctx, d, "host.isolation.read", map[string]any{"host": input["host"]}, 0)
	require.NoError(t, err)
	require.Empty(t, before.Items)
	_, err = r.Plan(ctx, d, "host.isolate", input)
	require.NoError(t, err)
	added, err := r.Apply(ctx, d, "host.isolate", input, nil)
	require.NoError(t, err)
	require.True(t, added.Verified)
	delete(input, "mode")
	_, err = r.Plan(ctx, d, "host.release", input)
	require.NoError(t, err)
	removed, err := r.Apply(ctx, d, "host.release", input, nil)
	require.NoError(t, err)
	require.True(t, removed.Verified)
	m2IsolationMutationRan(t, p, removed.Steps)
	restored, err := r.Rollback(ctx, d, "host.release", removed, nil)
	require.NoError(t, err)
	m2IsolationMutationRan(t, p, restored.RollbackSteps)
	after, err := r.Execute(ctx, d, "host.isolation.read", map[string]any{"host": input["host"]}, 0)
	require.NoError(t, err)
	require.Len(t, after.Items, 1)
	_, err = r.Apply(ctx, d, "host.release", input, nil)
	require.NoError(t, err)
	all, err = e.Invoke(ctx, d, "isolation.list", nil)
	require.NoError(t, err)
	require.Len(t, all.Items, 2, "unrelated inventory survives the lifecycle")
}

func m2IsolationMutationRan(t *testing.T, p *pkgspec.Package, steps []runner.StepRecord) {
	t.Helper()
	for _, step := range steps {
		op, ok := p.Operation(step.Operation)
		if ok && op.Kind == "mutation" && step.Status == "succeeded" {
			return
		}
	}
	t.Fatalf("no mutation executed: %+v", steps)
}

func TestM2IsolationPagesKeepStableOrder(t *testing.T) {
	rows := map[string]record{
		"agent-neutral-03": {"displayIp": "192.0.2.43"},
		"agent-neutral-02": {"displayIp": "192.0.2.42"},
	}
	for i := 0; i < 32; i++ {
		for page, want := range []string{"192.0.2.42", "192.0.2.43"} {
			path := "/external/api/ms-srv/api/segmentation/list?page=" + strconv.Itoa(page) + "&size=1"
			w := httptest.NewRecorder()
			require.True(t, serveWanxiangRead(w, httptest.NewRequest("GET", path, nil), rows))
			var body struct {
				Rows  []record `json:"rows"`
				Total int      `json:"total"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			require.Equal(t, 2, body.Total)
			require.Len(t, body.Rows, 1)
			require.Equal(t, want, body.Rows[0]["displayIp"], "pages must not duplicate or omit inventory entries")
		}
	}
}
