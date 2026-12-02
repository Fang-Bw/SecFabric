package servicenow

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestNativeContractAndAttribution(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	server := httptest.NewServer(New(21, "fake-cmdb-password"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "cmdb", PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo", "auth_mode": "basic"}, Secret: map[string]any{"password": "fake-cmdb-password"}}
	for _, input := range []map[string]any{{"ip": "192.0.2.10"}, {"hostname": "synthetic-server"}, {"ci_id": strings.Repeat("a", 32)}} {
		out, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", input, 0)
		require.NoError(t, err)
		require.Len(t, out.Items, 1)
		row := out.Items[0].(map[string]any)
		require.Equal(t, "Synthetic Owner", row["owner"])
		require.Equal(t, "Synthetic Operations", row["owner_group"])
		require.Equal(t, "Synthetic Engineering", row["department"])
		require.Equal(t, "Synthetic Payments", row["business_name"])
	}
	for _, ds := range p.Datasets {
		out, err := e.Invoke(context.Background(), d, ds.Operation, nil)
		require.NoError(t, err, ds.ID)
		require.NotEmpty(t, out.Items)
		for _, item := range out.Items {
			_, err = ds.Normalize(context.Background(), item)
			require.NoError(t, err, ds.ID)
		}
	}
	for i := range p.Operations {
		p.Operations[i].Pagination.PageSize = 1
	}
	out, err := e.Invoke(context.Background(), d, "servers.list", nil)
	require.NoError(t, err)
	require.Len(t, out.Items, 3)
	require.Equal(t, 3, out.Pages, "the final Link header ends pagination without an empty probe page")
}

func TestOAuthModesAndSessionReuse(t *testing.T) {
	for _, grant := range []string{"password", "client_credentials"} {
		t.Run(grant, func(t *testing.T) {
			p, report := pkgspec.Load(packagePath)
			require.Empty(t, report.Errors)
			calls := 0
			native := New(21, "fake-cmdb-password")
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/oauth_token.do" {
					calls++
				}
				native.ServeHTTP(w, r)
			}))
			defer srv.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: grant, PackageRef: p, Config: map[string]any{"base_url": srv.URL, "auth_mode": "oauth", "client_id": "fake-client", "grant_type": grant, "username": "demo"}, Secret: map[string]any{"password": "fake-cmdb-password", "client_secret": "fake-cmdb-password"}}
			for i := 0; i < 2; i++ {
				_, err := e.Invoke(context.Background(), d, "servers.list", nil)
				require.NoError(t, err)
			}
			require.Equal(t, 1, calls)
		})
	}
}

func TestMockRejectsProtocolDrift(t *testing.T) {
	good := url.Values{"sysparm_query": {"ORDERBYsys_id"}, "sysparm_limit": {"100"}, "sysparm_offset": {"0"}, "sysparm_display_value": {"all"}, "sysparm_exclude_reference_link": {"true"}, "sysparm_fields": {"sys_id,sys_class_name,name,ip_address,fqdn,owned_by,support_group,department,location,sys_updated_on"}}
	for _, tc := range []struct {
		name, path, key, value string
		auth                   bool
		want                   int
	}{
		{"auth", "/api/now/v2/table/cmdb_ci_server", "", "", false, 401},
		{"wrong version", "/api/now/table/cmdb_ci_server", "", "", true, 404},
		{"unstable order", "/api/now/v2/table/cmdb_ci_server", "sysparm_query", "", true, 400},
		{"offset", "/api/now/v2/table/cmdb_ci_server", "sysparm_offset", "-1", true, 400},
		{"page size", "/api/now/v2/table/cmdb_ci_server", "sysparm_limit", "501", true, 400},
		{"reference IDs only", "/api/now/v2/table/cmdb_ci_server", "sysparm_display_value", "false", true, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := url.Values{}
			for k, v := range good {
				q[k] = v
			}
			if tc.key != "" {
				q.Set(tc.key, tc.value)
			}
			r := httptest.NewRequest("GET", tc.path+"?"+q.Encode(), nil)
			if tc.auth {
				r.SetBasicAuth("demo", "fake-cmdb-password")
			}
			w := httptest.NewRecorder()
			New(21, "fake-cmdb-password").ServeHTTP(w, r)
			require.Equal(t, tc.want, w.Code, fmt.Sprint(w.Body))
		})
	}
}

func TestLookupWithoutServiceRelationship(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors)
	srv := httptest.NewServer(New(21, "fake-cmdb-password"))
	defer srv.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "no-service", PackageRef: p, Config: map[string]any{"base_url": srv.URL, "username": "demo"}, Secret: map[string]any{"password": "fake-cmdb-password"}}
	out, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ip": "192.0.2.12"}, 0)
	require.NoError(t, err)
	require.Len(t, out.Items, 1)
	require.Empty(t, out.Items[0].(map[string]any)["business_name"])
}

func TestTableV2EmptyQueryContract(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/now/v2/table/cmdb_ci_server" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":[]}`))
	}))
	defer srv.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "v2-empty", PackageRef: p, Config: map[string]any{"base_url": srv.URL, "username": "demo"}, Secret: map[string]any{"password": "fake-cmdb-password"}}
	out, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ip": "192.0.2.99"}, 0)
	require.NoError(t, err)
	require.Empty(t, out.Items)
}

func TestLinkContinuesThroughSparseAndEmptyACLFilteredPages(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	for _, operation := range p.Operations {
		t.Run(operation.ID, func(t *testing.T) {
			offsets := []string{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				offset := r.URL.Query().Get("sysparm_offset")
				offsets = append(offsets, offset)
				w.Header().Set("Content-Type", "application/json")
				rows := []any{}
				switch offset {
				case "0":
					w.Header().Set("Link", `</api/now/v2/table/next?sysparm_offset=100>;rel="next"`)
					rows = append(rows, map[string]any{"sys_id": field(strings.Repeat("a", 32))})
				case "100":
					w.Header().Set("Link", `</api/now/v2/table/next?sysparm_offset=200>;rel="next"`)
				case "200":
					rows = append(rows, map[string]any{"sys_id": field(strings.Repeat("b", 32))})
				default:
					http.Error(w, "unexpected offset", http.StatusBadRequest)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"result": rows})
			}))
			defer server.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: operation.ID, PackageRef: p, Config: map[string]any{"base_url": server.URL, "username": "demo"}, Secret: map[string]any{"password": "fake-cmdb-password"}}
			input := map[string]any{}
			if operation.ID == "relationships.list" {
				input["ids"] = strings.Repeat("a", 32)
			}
			out, err := e.Invoke(context.Background(), d, operation.ID, input)
			require.NoError(t, err)
			require.Len(t, out.Items, 2, "a short ACL-filtered page is not the final page while Link advertises next")
			require.Equal(t, []string{"0", "100", "200"}, offsets)
			require.Equal(t, 3, out.Pages)
			require.False(t, out.Truncated)
		})
	}
}
