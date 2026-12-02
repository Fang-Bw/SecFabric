package qingteng

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestNativePackageContracts(t *testing.T) {
	for name, count := range map[string]int{"qingteng-hids-v3-4": 38, "qingteng-hids-v5": 23} {
		t.Run(name, func(t *testing.T) {
			p, r := pkgspec.Load(filepath.Join("../../../../../packages/hids", name))
			require.Empty(t, r.Errors, r.String())
			require.GreaterOrEqual(t, len(p.Operations), count)
			require.Len(t, p.Interfaces, len(p.Operations))
			require.NotContains(t, p.Catalog.Tags, "需求清单")
			for _, i := range p.Interfaces {
				require.Equal(t, "confirmed", i.Status)
			}
			result := pkgtest.Run(context.Background(), p, "")
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%s: %s", c.Name, c.Message)
			}
		})
	}
}
func v5Device(t *testing.T) (*executor.Executor, executor.Device) {
	t.Helper()
	p, r := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v5")
	require.Empty(t, r.Errors, r.String())
	s := httptest.NewServer(NewV5(42, "fake-qingteng-token"))
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "tls_verify": true, "baseline_task_id": "task-neutral-01", "baseline_id": "baseline-neutral-01"}, Secret: map[string]any{"token": "fake-qingteng-token"}}
}
func TestV5DetectionAndBaselineUseFactualFilters(t *testing.T) {
	e, d := v5Device(t)
	ctx := context.Background()
	a, err := e.Invoke(ctx, d, "detections.list", map[string]any{"host_ip": "192.0.2.41"})
	require.NoError(t, err)
	require.Len(t, a.Items, 1)
	a, err = e.Invoke(ctx, d, "detections.list", map[string]any{"host_ip": "203.0.113.66"})
	require.NoError(t, err)
	require.Empty(t, a.Items)
	b, err := e.Invoke(ctx, d, "baseline.results", map[string]any{"agent_ids": []any{"agent-neutral-01"}})
	require.NoError(t, err)
	require.Len(t, b.Items, 1)
	b, err = e.Invoke(ctx, d, "baseline.results", map[string]any{"agent_ids": []any{"missing-agent"}})
	require.NoError(t, err)
	require.Empty(t, b.Items)
	ds, ok := d.PackageRef.Dataset("baseline-results")
	require.True(t, ok)
	plan, err := ds.Plan(ctx, filter.Node{Field: "x-qingteng.agent_id", Op: "eq", Value: "agent-neutral-01"}, filter.TimeRange{}, false)
	require.NoError(t, err)
	require.Len(t, plan.Pushed, 1)
	require.NotContains(t, ds.Map, "host_ip")
	require.NotContains(t, ds.Map, "host_name")
	require.Contains(t, ds.Map, "result")
}
func TestV5RejectsInvalidCredentialsAndUnprovenRoutes(t *testing.T) {
	e, d := v5Device(t)
	d.Secret["token"] = "fake-wrong-token"
	_, err := e.Invoke(context.Background(), d, "hosts.list", nil)
	require.Error(t, err)
	h := NewV5(42, "fake-qingteng-token")
	for _, path := range []string{"/external/api/assets/host/linux", "/oapi/com-qt-app-ids/service-ids/v1/isolate"} {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Authorization", "Bearer fake-qingteng-token")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		require.Equal(t, 404, rec.Code)
	}

}

func TestV34GovernedIsolationVerifiesAndRestoresSnapshot(t *testing.T) {
	p, r := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v3-4")
	require.Empty(t, r.Errors, r.String())
	s := httptest.NewServer(NewV34(42, "fake-qingteng-password"))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "username": "demo", "system_type": "linux", "tls_verify": true, "interface_verified": true}, Secret: map[string]any{"password": "fake-qingteng-password"}}
	ctx := context.Background()
	run := runner.New(e)
	for _, capability := range []string{"host.isolate", "host.release"} {
		input := map[string]any{"host": "192.0.2.41", "reason": "fake-lab-review"}
		if capability == "host.isolate" {
			input["mode"] = "network"
		}
		b, ok := runner.Binding(p, capability)
		require.True(t, ok)
		require.Empty(t, b.Irreversible)
		require.NotNil(t, b.Verify)
		require.NotEmpty(t, b.Rollback)
		state, err := run.Apply(ctx, d, capability, input, nil)
		require.NoError(t, err)
		require.True(t, state.Verified)
		require.NotNil(t, state.Before)
		restored, rollbackErr := run.Rollback(ctx, d, capability, state, nil)
		require.NoError(t, rollbackErr, "%s: %+v", capability, restored)
	}
	got, err := e.Invoke(ctx, d, "hosts.query", map[string]any{"ip": "192.0.2.41"})
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	require.NotContains(t, got.Items[0], "isolated")
	_, err = run.Apply(ctx, d, "host.isolate", map[string]any{"host": "203.0.113.66", "reason": "missing host", "mode": "network"}, nil)
	require.Error(t, err)
}

func TestV34RejectsTamperedSignatureAndAcceptsDocumentedRead(t *testing.T) {
	h := NewV34(42, "fake-qingteng-password")
	req := httptest.NewRequest("GET", "/external/api/assets/host/linux?ip=192.0.2.41", nil)
	req.Header.Set("Authorization", "Bearer fake-jwt-42")
	req.Header.Set("comId", "fake-company-42")
	req.Header.Set("timestamp", "1791331200")
	req.Header.Set("sign", "fake-invalid-signature")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, 401, rec.Code)
	req = httptest.NewRequest("GET", "/external/api/ms-srv/api/segmentation/list", nil)
	req.Header.Set("Authorization", "Bearer fake-jwt-42")
	req.Header.Set("comId", "fake-company-42")
	req.Header.Set("timestamp", "1791331200")
	hash := sha1.Sum([]byte("fake-company-42" + "1791331200" + "fake-sign-key-42"))
	req.Header.Set("sign", hex.EncodeToString(hash[:]))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, 200, rec.Code)
}

func TestV5PaginationPreservesZeroBasedWirePages(t *testing.T) {
	p, r := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v5")
	require.Empty(t, r.Errors, r.String())
	pages := []int{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := bodyObject(r)
		require.NoError(t, err)
		require.Equal(t, float64(50), body["size"])
		page := number(body["page"], -1)
		pages = append(pages, page)
		n := 50
		if page == 1 {
			n = 1
		}
		items := []any{}
		for i := 0; i < n; i++ {
			items = append(items, record{"id": fmt.Sprint(page*50 + i)})
		}
		send(w, 200, record{"data": items, "total": 51})
	}))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	got, err := e.Invoke(context.Background(), executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "tls_verify": true}, Secret: map[string]any{"token": "fake-token"}}, "hosts.list", nil)
	require.NoError(t, err)
	require.Len(t, got.Items, 51)
	require.Equal(t, []int{0, 1}, pages)
	require.False(t, got.Truncated)
}

func TestV5GetDetectionSupportsCodeAndRequiresIdentifier(t *testing.T) {
	e, d := v5Device(t)
	got, err := e.Invoke(context.Background(), d, "detection.get", map[string]any{"detection_code": "N-001"})
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	_, err = e.Invoke(context.Background(), d, "detection.get", map[string]any{})
	require.Error(t, err)
}

func TestV34RejectsIncompleteAssetLookupBeforeMutation(t *testing.T) {
	p, r := pkgspec.Load("../../../../../packages/hids/qingteng-hids-v3-4")
	require.Empty(t, r.Errors, r.String())
	original := NewV34(42, "fake-qingteng-password")
	writes := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/external/api/assets/host/linux" {
			send(w, 200, record{"total": 2, "rows": []any{record{"displayIp": "192.0.2.41", "agentId": "agent-neutral-01", "hostName": "lab-node-01"}}})
			return
		}
		if r.URL.Path == "/external/api/ms-srv/api/segmentation/create" {
			writes++
		}
		original.ServeHTTP(w, r)
	}))
	defer s.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": s.URL, "username": "demo", "system_type": "linux", "tls_verify": true, "interface_verified": true}, Secret: map[string]any{"password": "fake-qingteng-password"}}
	_, err := runner.New(e).Apply(context.Background(), d, "host.isolate", map[string]any{"host": "192.0.2.41", "mode": "network", "reason": "fake-review"}, nil)
	require.Error(t, err)
	require.Zero(t, writes)
}
