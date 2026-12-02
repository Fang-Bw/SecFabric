package itop

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestNativeFormsAndContacts(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	srv := httptest.NewServer(New(21, "fake-cmdb-password"))
	defer srv.Close()
	for _, mode := range []string{"password", "token"} {
		t.Run(mode, func(t *testing.T) {
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: mode, PackageRef: p, Config: map[string]any{"base_url": srv.URL, "auth_mode": mode, "username": "demo"}, Secret: map[string]any{"password": "fake-cmdb-password", "token": "fake-cmdb-password"}}
			for _, input := range []map[string]any{{"ip": "192.0.2.10"}, {"hostname": "synthetic-server"}, {"ci_id": "101"}} {
				out, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", input, 0)
				require.NoError(t, err)
				require.Len(t, out.Items, 1)
				row := out.Items[0].(map[string]any)
				require.Empty(t, row["owner"])
				require.Empty(t, row["department"])
				require.Equal(t, "high", row["criticality"])
				contacts := row["contacts"].([]any)
				require.Len(t, contacts, 2)
				names := []any{}
				for _, c := range contacts {
					names = append(names, c.(map[string]any)["name"])
				}
				require.ElementsMatch(t, []any{"Synthetic Operator", "Synthetic Operations"}, names)
			}
			for _, ds := range p.Datasets {
				out, err := e.Invoke(context.Background(), d, ds.Operation, nil)
				require.NoError(t, err, ds.ID)
				require.NotEmpty(t, out.Items)
				for _, r := range out.Items {
					_, err = ds.Normalize(context.Background(), r)
					require.NoError(t, err)
				}
			}
		})
	}
}

func TestMockRejectsWrongVersionPaginationAndAuthentication(t *testing.T) {
	for _, tc := range []struct {
		name, version    string
		pagination, auth bool
		want             int
	}{
		{"native", "1.3", false, true, 200}, {"wrong version", "1.4", false, true, 400}, {"unsupported pagination", "1.3", true, true, 400}, {"missing auth", "1.3", false, false, 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := map[string]any{"operation": "core/get", "class": "Server", "key": "SELECT Server", "output_fields": "id,name,finalclass,org_id,organization_name,business_criticity,managementip,osfamily_name"}
			if tc.pagination {
				payload["limit"] = 100
				payload["page"] = 1
			}
			data, err := json.Marshal(payload)
			require.NoError(t, err)
			body := url.Values{"json_data": {string(data)}}
			if tc.auth {
				body.Set("auth_user", "demo")
				body.Set("auth_pwd", "fake-cmdb-password")
			}
			req := httptest.NewRequest("POST", "/webservices/rest.php?version="+tc.version, strings.NewReader(body.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			New(21, "fake-cmdb-password").ServeHTTP(w, req)
			require.Equal(t, tc.want, w.Code, w.Body.String())
		})
	}
}

func TestLookupWithoutContactsAndCombinedSelectors(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors)
	srv := httptest.NewServer(New(21, "fake-cmdb-password"))
	defer srv.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "no-contact", PackageRef: p, Config: map[string]any{"base_url": srv.URL, "username": "demo"}, Secret: map[string]any{"password": "fake-cmdb-password"}}
	out, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ip": "192.0.2.11"}, 0)
	require.NoError(t, err)
	require.Len(t, out.Items, 1)
	require.Empty(t, out.Items[0].(map[string]any)["contacts"])
	out, err = runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ip": "192.0.2.10", "hostname": "wrong-name"}, 0)
	require.NoError(t, err)
	require.Empty(t, out.Items)
}

func TestMockRejectsUnavailableOQLFieldWithoutPanic(t *testing.T) {
	payload := map[string]any{"operation": "core/get", "class": "lnkContactToFunctionalCI", "key": "SELECT lnkContactToFunctionalCI WHERE name = \"x\"", "output_fields": "id,functionalci_id,contact_id"}
	data, err := json.Marshal(payload)
	require.NoError(t, err)
	body := url.Values{"auth_user": {"demo"}, "auth_pwd": {"fake-cmdb-password"}, "json_data": {string(data)}}
	request := httptest.NewRequest("POST", "/webservices/rest.php?version=1.3", strings.NewReader(body.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	require.NotPanics(t, func() { New(21, "fake-cmdb-password").ServeHTTP(response, request) })
	require.Equal(t, 400, response.Code)
}
