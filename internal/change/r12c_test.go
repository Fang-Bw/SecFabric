package change_test

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func vendorDevice(t *testing.T, f *fixture, path string) (int64, *mock.Server) {
	t.Helper()
	dir := filepath.Join("../../packages", path)
	p, report := pkgspec.Load(dir)
	require.Empty(t, report.Errors)
	_, err := registry.New(f.DB, f.Auth, true).Import(f.Context, dir)
	require.NoError(t, err)
	h, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-r12c-password"})
	require.NoError(t, err)
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	config := map[string]any{"base_url": s.URL, "tls_verify": true, "lang": "zh-CN", "username": "demo", "block_group_id": "17", "block_group_uuid": "story-deny", "block_group_enforced": true, "interface_verified": true, "policy_enforced": true, "project_id": "fake-project", "policy_id": "fake-policy"}
	secrets := map[string]any{"password": "fake-r12c-password", "username": "demo", "app_id": "fake-mock-api-id", "app_secret": "fake-r12c-password", "api_key": "fake-mock-api-key", "api_secret": "fake-r12c-password", "api_token": "fake-r12c-password", "api_id": "fake-mock-api-id", "secret_id": "demo", "secret_key": "fake-r12c-password", "ak": "fake-mock-ak", "sk": "fake-r12c-password"}
	// Device validation accepts only the settings declared by this package.
	props, _ := p.Connector.Credentials["properties"].(map[string]any)
	for key := range config {
		field, _ := props[key].(map[string]any)
		if field == nil || field["x-sf-secret"] == true {
			delete(config, key)
		}
	}
	for key := range secrets {
		field, _ := props[key].(map[string]any)
		if field == nil || field["x-sf-secret"] != true {
			delete(secrets, key)
		}
	}
	d, err := f.devices.Create(f.Context, device.WriteInput{Name: p.Metadata.Name, PackageName: p.Metadata.Name, PackageVersion: p.Metadata.Version, Config: config, Secrets: secrets})
	require.NoError(t, err)
	return d.ID, h
}

func TestR12cIrreversibleApprovalAndTTL(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	id, _ := vendorDevice(t, f, "edr/huorong-edr-v1-0")
	r := change.Request{Capability: "host.isolate", Selector: query.Selector{DeviceIDs: []int64{id}}, Input: map[string]any{"host": "10.20.0.10", "mode": "network"}, Reason: "isolate incident host", AllowInternal: true, DryRun: true}
	preview, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Nil(t, preview.ExpireAt)
	require.Empty(t, preview.TTL)
	require.NotEmpty(t, preview.Plan[0].Irreversible)
	r.TTL = "1h"
	_, err = f.s.Create(f.Context, r)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_GUARD_TTL", safe.Code)
	r.TTL, r.DryRun = "", false
	created, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Equal(t, "pending_approval", created.Status)
	require.Equal(t, "L2", created.Risk)
	created, err = f.s.Decide(other(t, f, nil), created.ID, "approve", "reviewed irreversible submission")
	require.NoError(t, err)
	require.Equal(t, "succeeded", created.Status)
	require.False(t, created.Targets[0].Verified)
	_, err = f.s.Rollback(f.Context, created.ID, "attempt unsupported inverse", false)
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_ROLLBACK_UNAVAILABLE", safe.Code)
	f.now = f.now.AddDate(0, 0, 2)
	require.NoError(t, f.s.RunOnce(context.Background()))
	created, err = f.s.Get(f.Context, created.ID)
	require.NoError(t, err)
	require.Equal(t, "succeeded", created.Status)
}

func TestR12cMultiVendorApprovalPartialFailureAndDrift(t *testing.T) {
	f := setup(t, testutil.Setup(t))
	ids := []int64{f.id}
	servers := []*mock.Server{}
	for _, path := range []string{"waf/chaitin-safeline-v1-0-0", "firewall/sangfor-af-v8-0-85", "waf/huaweicloud-waf", "firewall/threatbook-onesig-v2-5-3-20260321", "firewall/qianxin-secgate3600-v3-6-6-0"} {
		id, h := vendorDevice(t, f, path)
		ids = append(ids, id)
		servers = append(servers, h)
	}
	settings := change.DefaultSettings()
	settings.BatchThreshold = 2
	require.NoError(t, f.s.UpdateSettings(f.Context, settings))
	r := change.Request{Capability: "network.block_ip", Selector: query.Selector{DeviceIDs: ids}, Input: map[string]any{"ip": "203.0.113.66"}, Reason: "C2 incident across vendor boundary", TTL: "1h", DryRun: true}
	preview, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Len(t, preview.Plan, 6)
	for _, p := range preview.Plan {
		require.Equal(t, "L2", p.Risk)
		require.NotEmpty(t, p.Steps)
		require.Equal(t, "planned", p.Status)
	}
	r.DryRun = false
	created, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Equal(t, "pending_approval", created.Status)
	approver := other(t, f, nil)
	created, err = f.s.Decide(approver, created.ID, "approve", "independent review of all six bindings")
	require.NoError(t, err)
	require.Equal(t, "succeeded", created.Status, "%+v", created.Targets)
	for _, target := range created.Targets {
		require.True(t, target.Verified)
	}
	rolled, err := f.s.Rollback(f.Context, created.ID, "restore pre-incident state", false)
	require.NoError(t, err)
	require.Equal(t, "rolled_back", rolled.Status)
	// A second address is absent initially, exercising real mutations on every
	// vendor. Faults are toggled after approval planning, not baked into fixtures.
	r.Input = map[string]any{"ip": "192.0.2.226"}
	created, err = f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.NoError(t, servers[4].SetFault("error"))
	created, err = f.s.Decide(approver, created.ID, "approve", "approve with one device becoming unavailable")
	require.NoError(t, err)
	require.Equal(t, "partially_failed", created.Status, "%+v", created.Targets)
	require.NoError(t, servers[0].SetFault("error"))
	rolled, err = f.s.Rollback(f.Context, created.ID, "restore reachable devices", false)
	require.NoError(t, err)
	require.Equal(t, "rollback_failed", rolled.Status)
	require.True(t, rolled.Drift)
	for _, h := range servers {
		require.NoError(t, h.SetFault("none"))
	}
	rolled, err = f.s.Rollback(f.Context, created.ID, "retry after device recovery", true)
	require.NoError(t, err)
	require.Equal(t, "rolled_back", rolled.Status)
	require.False(t, rolled.Drift)
}
