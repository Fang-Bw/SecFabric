package mock_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	epp "github.com/JimWen/secfabric/internal/mock/vendors/edr/qihoo/epp-v10-0-0-08331"
	topsec "github.com/JimWen/secfabric/internal/mock/vendors/edr/topsec/edr"
	cloudlock "github.com/JimWen/secfabric/internal/mock/vendors/hids/qianxin/cloudlock-v8-0-8"
	ids "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/nsfocus/ids-v5-6-r10-f02"
	venusads "github.com/JimWen/secfabric/internal/mock/vendors/ids-ips/venus/ads-v3-6"
	xsiem "github.com/JimWen/secfabric/internal/mock/vendors/siem/tophant/xsiem"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestB3ReadMocksAuthenticateAndExecuteNativeRequests(t *testing.T) {
	cases := []struct {
		name, path, method, operation string
		build                         func(int64, string) http.Handler
	}{
		{"edr/qihoo-epp-v10-0-0-08331", "/api/v2/terminal/list", "GET", "terminals.list", epp.New},
		{"edr/topsec-edr", "/api/v1/view/system_view", "GET", "system.info", topsec.New},
		{"hids/qianxin-cloudlock-v8-0-8", "/api/assetSrv/machineController/searchMachineList", "POST", "machines.list", cloudlock.New},
		{"ids-ips/nsfocus-ids-v5-6-r10-f02", "/ips/eventList/detail/false/dns/false", "GET", "events.html", ids.New},
		{"siem/tophant-xsiem", "/api/xsiem/connector2/page", "POST", "devices.list", xsiem.New},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := tc.build(41, "fake-b3-key")
			denied := httptest.NewRecorder()
			h.ServeHTTP(denied, httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`)))
			require.Equal(t, http.StatusUnauthorized, denied.Code)
			p, r := pkgspec.Load(filepath.Join("../../packages", tc.name))
			require.Empty(t, r.Errors, r.String())
			srv := httptest.NewServer(h)
			defer srv.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: tc.name, PackageRef: p, Config: map[string]any{"base_url": srv.URL, "tls_verify": false}, Secret: map[string]any{"api_key": "fake-b3-key", "sign_salt": "fake-b3-protocol-salt"}}
			if tc.name == "edr/topsec-edr" {
				d.Config["username"] = "demo"
				d.Secret = map[string]any{"password": "fake-b3-key", "aes_key": topsec.DemoAESKey, "aes_iv": topsec.DemoAESIV, "sign_salt": topsec.DemoSignSalt}
			}

			result, err := e.Invoke(context.Background(), d, tc.operation, nil)
			require.NoError(t, err)
			require.Equal(t, 200, result.Status)
			require.NotNil(t, result.Data)
			if tc.operation == "terminals.list" || tc.operation == "machines.list" || tc.operation == "devices.list" {
				require.Len(t, result.Items, 1)
			}
		})
	}
}

func TestB3VenusADSDoesNotPreloadTargetsAndRequiresSession(t *testing.T) {
	h := venusads.New(1, "fake-b3-password")
	denied := httptest.NewRecorder()
	h.ServeHTTP(denied, httptest.NewRequest("POST", "/v2.0/api/ip_bwlist/info", strings.NewReader(`{}`)))
	require.Equal(t, 401, denied.Code)
	login := httptest.NewRecorder()
	h.ServeHTTP(login, httptest.NewRequest("POST", "/v2.0/api/web_login/ddos", strings.NewReader(`{"username":"fixture-user","userpwd":"fake-b3-password","language":"zh-cn","customize_time_out":1800,"captchaId":"","verifyValue":""}`)))
	require.Equal(t, 200, login.Code)
	remove := httptest.NewRequest("DELETE", "/v2.0/api/ip_bwlist/info?listtype=100&iplist=192.0.2.92", nil)
	remove.Header.Set("Authorization", "Bearer fake-b3-venus")
	absent := httptest.NewRecorder()
	h.ServeHTTP(absent, remove)
	require.Contains(t, absent.Body.String(), "-391204")
	add := httptest.NewRequest("POST", "/v2.0/api/ip_bwlist/info", strings.NewReader(`{"listtype":"100","ipadd":["192.0.2.92"],"ipdirection":1,"ipstate":100,"remark":"secfabric:managed"}`))
	add.Header.Set("Authorization", "Bearer fake-b3-venus")
	created := httptest.NewRecorder()
	h.ServeHTTP(created, add)
	require.Contains(t, created.Body.String(), `"result":"0"`)
	removed := httptest.NewRecorder()
	h.ServeHTTP(removed, remove)
	require.Contains(t, removed.Body.String(), `"result":"0"`)
}
