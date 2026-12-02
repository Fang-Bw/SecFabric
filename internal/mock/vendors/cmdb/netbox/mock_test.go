package netbox

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestNetBoxRuntimeLookupAndNAT(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/cmdb/netbox-v4")
	require.Empty(t, report.Errors, report.String())
	for _, token := range []string{"fake-netbox-v1", "nbt_fake.fake-netbox-v2"} {
		t.Run(token, func(t *testing.T) {
			server := httptest.NewServer(New(21, token))
			defer server.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: "netbox-fixture", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"token": token}}
			health, err := runner.New(e).Execute(context.Background(), d, "device.health", map[string]any{}, 0)
			require.NoError(t, err)
			require.Equal(t, "4.5.0", health.Data.(map[string]any)["version"])
			for _, input := range []map[string]any{{"ip": "192.0.2.10"}, {"hostname": "edge-alpha"}, {"ci_id": "dcim.device:101"}} {
				found, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", input, 0)
				require.NoError(t, err)
				require.NotEmpty(t, found.Items)
				item := found.Items[0].(map[string]any)
				require.Equal(t, "dcim.device:101", item["ci_id"])
				require.Equal(t, "Example Operations", item["owner_group"])
				require.Equal(t, "Alex Example", item["owner"])
				require.Contains(t, item["ips"], "192.0.2.10")
				contacts := item["contacts"].([]any)
				require.NotEmpty(t, contacts)
				require.Equal(t, "alex@example.invalid", contacts[0].(map[string]any)["email"])
			}
			found, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ip": "192.0.2.10"}, 0)
			require.NoError(t, err)
			require.Len(t, found.Items, 2, "same address in two VRFs must keep device and VM")
			require.Equal(t, "virtualization.virtualmachine:201", found.Items[1].(map[string]any)["ci_id"])
			for _, input := range []map[string]any{{"ip": "192.0.2.99"}, {"hostname": "missing"}, {"ci_id": "dcim.device:999"}} {
				found, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", input, 0)
				require.NoError(t, err)
				require.Empty(t, found.Items)
			}
			_, err = runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{}, 0)
			require.Error(t, err)
			for _, ds := range p.Datasets {
				result, err := e.Invoke(context.Background(), d, ds.Operation, map[string]any{})
				require.NoError(t, err)
				require.NotEmpty(t, result.Items)
				for _, raw := range result.Items {
					_, err := ds.Normalize(context.Background(), raw)
					require.NoError(t, err)
				}
				if ds.ID == "ips" {
					row, err := ds.Normalize(context.Background(), result.Items[0])
					require.NoError(t, err)
					require.Equal(t, "198.51.100.10", row["nat_ip"])
					require.Contains(t, row["raw"].(map[string]any), "nat_inside")
					require.Contains(t, row["raw"].(map[string]any), "nat_outside")
				}
			}
		})
	}
}

func TestNetBoxMockRejectsProtocolDrift(t *testing.T) {
	for _, tc := range []struct {
		path, method, auth string
		status             int
	}{
		{"/api/status/", "GET", "", 403},
		{"/api/status/", "GET", "Bearer fake-key", 403},
		{"/api/status/", "POST", "Token fake-key", 405},
		{"/api/status", "GET", "Token fake-key", 404},
		{"/api/ipam/ip-addresses/?limit=100&offset=0&ordering=id&brief=true", "GET", "Token fake-key", 400},
		{"/api/dcim/devices/?limit=100&offset=-1&ordering=id", "GET", "Token fake-key", 400},
		{"/api/dcim/devices/?limit=1001&offset=0&ordering=id", "GET", "Token fake-key", 400},
		{"/api/dcim/devices/?limit=100&offset=0&ordering=id&invented=1", "GET", "Token fake-key", 400},
	} {
		t.Run(tc.path+tc.auth, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, nil)
			r.Header.Set("Authorization", tc.auth)
			w := httptest.NewRecorder()
			New(1, "fake-key").ServeHTTP(w, r)
			require.Equal(t, tc.status, w.Code, w.Body.String())
		})
	}
}

func TestNetBoxExecutorConsumesOffsetPages(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/cmdb/netbox-v4")
	require.Empty(t, report.Errors, report.String())
	for i := range p.Operations {
		if p.Operations[i].Pagination != nil {
			p.Operations[i].Pagination.PageSize = 1
		}
	}
	var offsets []string
	upstream := New(1, "fake-key")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		offsets = append(offsets, r.URL.Query().Get("offset"))
		upstream.ServeHTTP(w, r)
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "pages", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"token": "fake-key"}}
	result, err := e.Invoke(context.Background(), d, "ips.list", map[string]any{})
	require.NoError(t, err)
	require.Len(t, result.Items, 3)
	require.Equal(t, []string{"0", "1", "2"}, offsets)
}

func TestNetBoxLookupIntersectsSelectorsAndDeduplicatesAddresses(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/cmdb/netbox-v4")
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(New(1, "fake-key"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "intersection", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"token": "fake-key"}}
	result, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ip": "192.0.2.10", "ci_id": "dcim.device:101"}, 0)
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	require.Equal(t, []any{"192.0.2.10"}, result.Items[0].(map[string]any)["ips"])
	result, err = runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ip": "192.0.2.10", "ci_id": "dcim.device:999"}, 0)
	require.NoError(t, err)
	require.Empty(t, result.Items)
}

func TestNetBoxNullableReferencesAndAmbiguousNAT(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/cmdb/netbox-v4")
	require.Empty(t, report.Errors, report.String())
	host, _ := p.Dataset("devices")
	row, err := host.Normalize(context.Background(), map[string]any{"id": 1, "name": "unnumbered", "primary_ip4": nil, "primary_ip6": nil, "tenant": nil, "site": nil, "platform": nil})
	require.NoError(t, err)
	require.Nil(t, row["host_ip"])
	require.Nil(t, row["owner_group"])
	ip, _ := p.Dataset("ips")
	raw := map[string]any{"id": 1, "address": "192.0.2.20/24", "nat_inside": nil, "nat_outside": []any{map[string]any{"address": "198.51.100.20/32"}, map[string]any{"address": "198.51.100.21/32"}}, "tenant": nil}
	row, err = ip.Normalize(context.Background(), raw)
	require.NoError(t, err)
	require.Nil(t, row["nat_ip"])
	require.Len(t, row["raw"].(map[string]any)["nat_outside"], 2)
	raw["nat_inside"] = map[string]any{"address": "10.0.0.20/24"}
	row, err = ip.Normalize(context.Background(), raw)
	require.NoError(t, err)
	require.Equal(t, "10.0.0.20", row["nat_ip"])
}

func TestNetBoxLookupWithoutOwnershipAndUnassignedIP(t *testing.T) {
	p, report := pkgspec.Load("../../../../../packages/cmdb/netbox-v4")
	require.Empty(t, report.Errors, report.String())
	fixture := New(1, "fake-key").(*simulator)
	device := fixture.rows["/api/dcim/devices/"][0]
	device["tenant"] = nil
	device["primary_ip4"] = nil
	device["primary_ip6"] = nil
	fixture.rows["/api/tenancy/tenants/"] = nil
	fixture.rows["/api/tenancy/contact-assignments/"] = nil
	fixture.rows["/api/tenancy/contacts/"] = nil
	server := httptest.NewServer(fixture)
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "no-owner", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"token": "fake-key"}}
	result, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ci_id": "dcim.device:101"}, 0)
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	item := result.Items[0].(map[string]any)
	require.Empty(t, item["owner"])
	require.Empty(t, item["owner_group"])
	require.Empty(t, item["contacts"])
	require.Empty(t, item["ips"])
	result, err = runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ip": "198.51.100.10"}, 0)
	require.NoError(t, err)
	require.Empty(t, result.Items)
}
