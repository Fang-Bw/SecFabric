package change_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR26RejectedTicketPersistsFailedWithoutDrift(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	path := filepath.Join(filepath.Dir(filepath.Dir(testutil.PackagePath(t))), "itsm", "servicenow-itsm")
	p, report := pkgspec.Load(path)
	require.Empty(t, report.Errors, report.String())
	_, err := registry.New(f.DB, f.Auth, true).Import(f.Context, path)
	require.NoError(t, err)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1); w.WriteHeader(http.StatusBadRequest) }))
	defer server.Close()
	d, err := f.devices.Create(f.Context, device.WriteInput{Name: "Rejected ticket target", PackageName: p.Metadata.Name, PackageVersion: p.Metadata.Version, Config: map[string]any{"base_url": server.URL, "username": "demo", "table": "incident"}, Secrets: map[string]any{"password": "fake-ticket-password"}})
	require.NoError(t, err)
	created, err := f.s.Create(f.Context, change.Request{Capability: "ticket.create", Selector: query.Selector{DeviceIDs: []int64{d.ID}}, Input: map[string]any{"title": "Rejected ticket", "description": "Investigate endpoint", "priority": "p2", "type": "incident"}, Reason: "security investigation"})
	require.NoError(t, err)
	persisted, err := f.s.Get(f.Context, created.ID)
	require.NoError(t, err)
	require.Equal(t, "failed", persisted.Status)
	require.False(t, persisted.Drift)
	require.Len(t, persisted.Targets, 1)
	target := persisted.Targets[0]
	require.Equal(t, "failed", target.Status)
	require.Equal(t, "SF_UPSTREAM_HTTP", target.ErrorCode)
	require.False(t, target.Drift)
	require.False(t, target.Applied)
	require.Empty(t, target.RollbackSteps)
	require.EqualValues(t, 1, requests.Load())
}
