package dataquery_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/demo/datasources"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestFederationScopePartialAndAudit(t *testing.T) {
	f := testutil.Setup(t)
	exec := executor.New(executor.Options{})
	defer exec.Close()
	keys, err := secret.Load(t.TempDir(), nil)
	require.NoError(t, err)
	reg := registry.New(f.DB, f.Auth, true)
	devices := device.New(f.DB, f.Auth, reg, keys, exec)
	ids := []int64{}
	calls := [3]atomic.Int64{}
	for i, name := range []string{"hids", "edr", "ndr"} {
		imported, err := reg.ImportSystem(context.Background(), filepath.Join("../../packages/demo", "demo-"+name))
		require.NoError(t, err)
		handler := datasources.New(datasources.Options{Name: name, Seed: 42, Credential: "fake-data-query-key", Fault: i == 2})
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls[i].Add(1)
			handler.ServeHTTP(w, r)
		}))
		defer server.Close()
		d, err := devices.Create(f.Context, device.WriteInput{Name: name, PackageName: "demo-" + name, PackageVersion: imported.Package.Version, Labels: map[string]string{"site": name}, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secrets: map[string]any{"credential": "fake-data-query-key"}})
		require.NoError(t, err)
		ids = append(ids, d.ID)
	}
	svc := dataquery.New(f.DB, f.Auth, devices, exec, dataquery.Options{})
	req := dataquery.Request{Kind: "event", DataTypes: []string{"process_start"}, Filter: filter.Node{Field: "pname", Op: "eq", Value: "curl"}}
	res, err := svc.Search(f.Context, req)
	require.NoError(t, err)
	require.Greater(t, res.Basis.Matched, 0)
	require.Len(t, res.Sources, 2)
	require.NotEmpty(t, res.Sources[0].Pushed)
	require.Empty(t, res.Sources[1].Pushed)
	require.False(t, res.Partial)
	var initialAudit model.AuditLog
	require.NoError(t, f.DB.Where("action = ?", "data.search").Last(&initialAudit).Error)
	var initialDetail map[string]any
	require.NoError(t, json.Unmarshal([]byte(initialAudit.Detail), &initialDetail))
	require.EqualValues(t, 2, initialDetail["devices"], "audit counts only devices providing the requested dataset")
	// Both sources reuse the search matcher; a subsequent search gets its own pattern.
	for _, tc := range []struct{ op, pattern, expected string }{
		{"regexp", "^curl$", "curl"}, {"regexp", "^nginx$", "nginx"}, {"not_regexp", "^curl$", ""},
	} {
		regexRequest := req
		regexRequest.Filter = filter.Node{Field: "pname", Op: tc.op, Value: tc.pattern}
		result, err := svc.Search(f.Context, regexRequest)
		require.NoError(t, err)
		require.False(t, result.Partial)
		require.Len(t, result.Sources, 2)
		require.NotEmpty(t, result.Rows)
		for _, row := range result.Rows {
			if tc.op == "not_regexp" {
				require.NotEqual(t, "curl", row["pname"])
			} else {
				require.Equal(t, tc.expected, row["pname"])
			}
		}
	}
	req.DataTypes = []string{"network_connection"}
	res, err = svc.Search(f.Context, req)
	require.NoError(t, err)
	require.True(t, res.Partial)
	require.Equal(t, "error", res.Sources[1].Status)
	token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: "scope", Scopes: []string{rbac.DataSearch}, Selector: `{"labels":{"site":["hids"]}}`})
	require.NoError(t, err)
	p, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), p)
	beforeEDR, beforeNDR := calls[1].Load(), calls[2].Load()
	req.DataTypes = []string{"process_start"}
	res, err = svc.Search(ctx, req)
	require.NoError(t, err)
	require.Len(t, res.Sources, 1)
	require.Equal(t, beforeEDR, calls[1].Load(), "out-of-scope EDR must not be called")
	require.Equal(t, beforeNDR, calls[2].Load(), "out-of-scope NDR must not be called")
	req.Selector = query.Selector{DeviceIDs: []int64{ids[1]}}
	_, err = svc.Search(ctx, req)
	var safe *auth.Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, 403, safe.Status)
	require.Equal(t, beforeEDR, calls[1].Load(), "explicit unauthorized device must not be called")
	req.Selector = query.Selector{}
	req.Mode = "collected"
	_, err = svc.Search(ctx, req)
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "SF_MODE_UNAVAILABLE", safe.Code)
	var audits []model.AuditLog
	require.NoError(t, f.DB.Where("action = ?", "data.search").Find(&audits).Error)
	require.NotEmpty(t, audits)
	for _, a := range audits {
		require.NotContains(t, a.Detail, "curl")
		require.NotContains(t, a.Detail, "fake-data-query-key")
	}
	req.Mode = "api"
	tiny := dataquery.New(f.DB, f.Auth, devices, exec, dataquery.Options{MaxRowsPerDevice: 5, MaxRowsPerSearch: 7})
	res, err = tiny.Search(f.Context, req)
	require.NoError(t, err)
	require.True(t, res.Basis.Truncated)
	require.LessOrEqual(t, res.Basis.Fetched, 7)
	// A disabled package unrelated to the requested kind is not a data source.
	require.NoError(t, f.DB.Model(&model.PackageRecord{}).Where("name = ?", "demo-edr").Update("status", "disabled").Error)
	res, err = svc.Search(f.Context, dataquery.Request{Kind: "vulnerability"})
	require.NoError(t, err)
	require.Empty(t, res.Sources)
	require.False(t, res.Partial)
}
func TestHistoryAndSavedQueries(t *testing.T)         { exerciseHistory(t, testutil.Setup(t)) }
func TestPostgresHistoryAndSavedQueries(t *testing.T) { exerciseHistory(t, testutil.Postgres(t)) }
func exerciseHistory(t *testing.T, f testutil.Metadata) {
	t.Helper()
	s := dataquery.New(f.DB, f.Auth, nil, nil, dataquery.Options{})
	r := dataquery.Request{Kind: "event", Time: filter.TimeSpec{Earliest: "-1h", Latest: "now"}}
	saved, err := s.Save(f.Context, 0, "Process events", true, r)
	require.NoError(t, err)
	require.Positive(t, saved.ID)
	items, err := s.Saved(f.Context)
	require.NoError(t, err)
	require.Len(t, items, 1)
	_, err = s.Save(f.Context, saved.ID, "Updated", false, r)
	require.NoError(t, err)
	require.NoError(t, s.DeleteSaved(f.Context, saved.ID))
	for i := 0; i < 55; i++ {
		_, err = s.Search(f.Context, r)
		require.NoError(t, err)
	}
	history, err := s.History(f.Context)
	require.NoError(t, err)
	require.Len(t, history, 50)
	b, _ := json.Marshal(history)
	require.Contains(t, string(b), "earliest")
}
