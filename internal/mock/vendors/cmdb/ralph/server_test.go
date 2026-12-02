package ralph

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func deviceForTest(t *testing.T, handler http.Handler) (*executor.Executor, executor.Device) {
	t.Helper()
	p, report := pkgspec.Load("../../../../../packages/cmdb/ralph-v3")
	require.Empty(t, report.Errors, report.String())
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: "ralph-fixture", PackageRef: p, Config: map[string]any{"base_url": s.URL}, Secret: map[string]any{"token": "fake-ralph-token"}}
}

func TestRalphOwnershipSelectorsAndDatasets(t *testing.T) {
	e, d := deviceForTest(t, New(25, "fake-ralph-token"))
	for _, tc := range []struct {
		name  string
		input map[string]any
		count int
	}{
		{"IP", map[string]any{"ip": "192.0.2.10"}, 3},
		{"hostname", map[string]any{"hostname": "edge-alpha"}, 1},
		{"CI", map[string]any{"ci_id": "cloudhost:103"}, 1},
		{"intersection", map[string]any{"ip": "192.0.2.10", "hostname": "edge-alpha", "ci_id": "datacenterasset:101"}, 1},
		{"conflict", map[string]any{"ip": "192.0.2.99", "ci_id": "datacenterasset:101"}, 0},
		{"unknownCI", map[string]any{"ci_id": "invalid:not-numeric"}, 0},
		{"unassignedIP", map[string]any{"ip": "192.0.2.99"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", tc.input, 0)
			require.NoError(t, err)
			require.Len(t, r.Items, tc.count)
			for _, raw := range r.Items {
				item := raw.(map[string]any)
				require.Equal(t, "synthetic-tech", item["owner"])
				require.Equal(t, "Synthetic Operations", item["owner_group"])
				require.Equal(t, "Synthetic Inventory", item["business_name"])
				require.Equal(t, "31", item["business_id"])
				require.Equal(t, "test", item["environment"])
				require.Contains(t, item["ips"], "192.0.2.10")
				require.Len(t, item["contacts"], 2)
				require.NotContains(t, item, "department")
				require.NotContains(t, item, "criticality")
			}
		})
	}
	for _, ds := range d.PackageRef.Datasets {
		r, err := e.Invoke(context.Background(), d, ds.Operation, map[string]any{})
		require.NoError(t, err)
		require.NotEmpty(t, r.Items)
		for _, raw := range r.Items {
			_, err = ds.Normalize(context.Background(), raw)
			require.NoError(t, err)
		}
	}
	health, err := runner.New(e).Execute(context.Background(), d, "device.health", map[string]any{}, 0)
	require.NoError(t, err)
	require.Equal(t, "", health.Data.(map[string]any)["version"])
	_, err = runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{}, 0)
	require.Error(t, err)
}

func TestRalphStrictProtocol(t *testing.T) {
	for _, tc := range []struct {
		path, method, auth string
		status             int
	}{
		{"/api/services/?limit=100&offset=0&ordering=id", "GET", "", 401},
		{"/api/services/?limit=100&offset=0&ordering=id", "GET", "Bearer fake-ralph-token", 401},
		{"/api/services/?limit=100&offset=0&ordering=id", "POST", "Token fake-ralph-token", 405},
		{"/api/service-environments/?limit=100&offset=0&ordering=id", "GET", "Token fake-ralph-token", 404},
		{"/api/services-environments/?limit=100&offset=0&ordering=id", "GET", "Token fake-ralph-token", 200},
		{"/api/services-environments?limit=100&offset=0&ordering=id", "GET", "Token fake-ralph-token", 404},
		{"/api/services/?limit=100&offset=-1&ordering=id", "GET", "Token fake-ralph-token", 400},
		{"/api/services/?limit=x&offset=0&ordering=id", "GET", "Token fake-ralph-token", 400},
		{"/api/services/?limit=100&offset=0&ordering=id&unknown=true", "GET", "Token fake-ralph-token", 400},
		{"/api/services/?limit=100&offset=0&ordering=id&offset=1", "GET", "Token fake-ralph-token", 400},
	} {
		t.Run(tc.path+tc.method+tc.auth, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Authorization", tc.auth)
			req.Header.Set("Accept", "application/json; version=v1")
			w := httptest.NewRecorder()
			New(25, "fake-ralph-token").ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code)
		})
	}
}

func TestRalphOffsetPagination(t *testing.T) {
	var offsets []string
	handler := New(25, "fake-ralph-token")
	e, d := deviceForTest(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		offsets = append(offsets, r.URL.Query().Get("offset"))
		handler.ServeHTTP(w, r)
	}))
	for i := range d.PackageRef.Operations {
		d.PackageRef.Operations[i].Pagination.PageSize = 1
	}
	r, err := e.Invoke(context.Background(), d, "ips.list", map[string]any{})
	require.NoError(t, err)
	require.Len(t, r.Items, 2)
	require.Equal(t, []string{"0", "1"}, offsets)
}

func TestRalphCloudProviderCredentialsExcluded(t *testing.T) {
	upstream := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"count": 1, "results": []any{map[string]any{"id": 103, "hostname": "cloud-alpha", "ipaddresses": []string{"192.0.2.10"}, "custom_fields": map[string]any{"extension": "preserved"}, "cloudprovider": map[string]any{"client_config": "fake-provider-secret-do-not-expose"}}}})
	})
	e, d := deviceForTest(t, upstream)
	result, err := e.Invoke(context.Background(), d, "cloud.list", map[string]any{})
	require.NoError(t, err)
	encoded, err := json.Marshal(result)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "fake-provider-secret-do-not-expose")
	ds, _ := d.PackageRef.Dataset("cloud")
	row, err := ds.Normalize(context.Background(), result.Items[0])
	require.NoError(t, err)
	require.Contains(t, row["raw"].(map[string]any), "custom_fields")
}

func TestRalphNaiveTimestampsRemainUnknown(t *testing.T) {
	_, d := deviceForTest(t, New(25, "fake-ralph-token"))
	for _, id := range []string{"dc", "vm", "cloud", "services", "ips"} {
		ds, _ := d.PackageRef.Dataset(id)
		raw := map[string]any{"id": int64(1), "name": "Synthetic", "address": "192.0.2.10", "created": "2026-10-28T10:11:12.123456", "modified": "2026-10-28T10:12:13.123456"}
		row, err := ds.Normalize(context.Background(), raw)
		require.NoError(t, err, id)
		require.Nil(t, row["first_seen"])
		require.Nil(t, row["updated_time"])
		require.Equal(t, raw, row["raw"])
	}
}

func TestRalphCloudOwnersSurviveSparseFieldBehavior(t *testing.T) {
	e, d := deviceForTest(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		owner := map[string]any{"id": 41, "username": "synthetic-tech"}
		// The deployed API applies sparse fields to nested lists, too.
		if r.URL.Query().Get("fields") != "" {
			delete(owner, "username")
		}
		reply(w, 200, map[string]any{"count": 1, "results": []any{map[string]any{"id": 103, "hostname": "cloud-alpha", "technical_owners": []any{owner}}}})
	}))
	result, err := e.Invoke(context.Background(), d, "cloud.list", map[string]any{})
	require.NoError(t, err)
	ds, _ := d.PackageRef.Dataset("cloud")
	row, err := ds.Normalize(context.Background(), result.Items[0])
	require.NoError(t, err)
	require.Equal(t, "synthetic-tech", row["owner"])
}

func TestRalphBusinessOwnerFallbackAndMissingTeam(t *testing.T) {
	fixture := New(25, "fake-ralph-token").(*simulator)
	for _, key := range []string{"dc", "vm", "cloud", "services"} {
		fixture.rows[key][0]["technical_owners"] = nil
	}
	fixture.rows["services"][0]["support_team"] = nil
	e, d := deviceForTest(t, fixture)
	result, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ip": "192.0.2.10"}, 0)
	require.NoError(t, err)
	require.Len(t, result.Items, 3)
	for _, raw := range result.Items {
		item := raw.(map[string]any)
		require.Equal(t, "synthetic-business", item["owner"])
		require.Empty(t, item["owner_group"])
		require.Len(t, item["contacts"], 1)
	}
}

func TestRalphLookupPaginatedRelationsAndTruncation(t *testing.T) {
	for _, maxPages := range []int{50, 1} {
		t.Run(strconv.Itoa(maxPages), func(t *testing.T) {
			fixture := New(25, "fake-ralph-token").(*simulator)
			fixture.rows["environments"] = append([]map[string]any{{"id": 20, "service": map[string]any{"id": 30}}}, fixture.rows["environments"]...)
			fixture.rows["services"] = append([]map[string]any{{"id": 30, "name": "Unrelated", "support_team": map[string]any{"name": "Wrong Team"}}}, fixture.rows["services"]...)
			e, d := deviceForTest(t, fixture)
			for i := range d.PackageRef.Operations {
				d.PackageRef.Operations[i].Pagination.PageSize = 1
				d.PackageRef.Operations[i].Pagination.MaxPages = maxPages
			}
			result, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ci_id": "datacenterasset:101"}, 0)
			require.NoError(t, err)
			require.Len(t, result.Items, 1)
			item := result.Items[0].(map[string]any)
			require.Equal(t, maxPages == 1, result.Truncated)
			if maxPages == 1 {
				require.Empty(t, item["owner_group"])
			} else {
				require.Equal(t, "Synthetic Operations", item["owner_group"])
			}
		})
	}
}
