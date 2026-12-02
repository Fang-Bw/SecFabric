package blueking

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMockRejectsWrongAPIGatewayContract(t *testing.T) {
	h := New(21, "fake-blueking-secret")
	validBody := `{"bk_biz_id":2,"fields":["bk_host_id"],"page":{"start":0,"limit":500,"sort":"bk_host_id"},"host_property_filter":{"condition":"AND","rules":[{"field":"bk_host_id","operator":"equal","value":101}]}}`
	auth := `{"bk_app_code":"fake-blueking-app","bk_app_secret":"fake-blueking-secret","bk_username":"demo-reader"}`
	for _, tc := range []struct {
		name, method, path, body, header string
		status                           int
	}{
		{"valid", "POST", "/api/v3/hosts/app/2/list_hosts", validBody, auth, 200},
		{"empty rules", "POST", "/api/v3/hosts/app/2/list_hosts", strings.Replace(validBody, `"rules":[{"field":"bk_host_id","operator":"equal","value":101}]`, `"rules":[]`, 1), auth, 400},
		{"missing auth", "POST", "/api/v3/hosts/app/2/list_hosts", validBody, "", 401},
		{"wrong secret", "POST", "/api/v3/hosts/app/2/list_hosts", validBody, strings.Replace(auth, "fake-blueking-secret", "fake-wrong", 1), 401},
		{"wrong application", "POST", "/api/v3/hosts/app/2/list_hosts", validBody, strings.Replace(auth, "fake-blueking-app", "wrong", 1), 401},
		{"wrong user", "POST", "/api/v3/hosts/app/2/list_hosts", validBody, strings.Replace(auth, "demo-reader", "other", 1), 401},
		{"ESB path", "POST", "/api/c/compapi/v2/cc/list_biz_hosts/", validBody, auth, 404},
		{"wrong verb", "GET", "/api/v3/hosts/app/2/list_hosts", validBody, auth, 405},
		{"query pagination", "POST", "/api/v3/hosts/app/2/list_hosts?start=0&limit=500", validBody, auth, 400},
		{"host page limit", "POST", "/api/v3/hosts/app/2/list_hosts", strings.Replace(validBody, `"limit":500`, `"limit":501`, 1), auth, 400},
		{"wrong scope", "POST", "/api/v3/hosts/app/2/list_hosts", strings.Replace(validBody, `"bk_biz_id":2`, `"bk_biz_id":3`, 1), auth, 400},
		{"legacy auth body", "POST", "/api/v3/hosts/app/2/list_hosts", strings.Replace(validBody, `"bk_biz_id":2`, `"bk_biz_id":2,"bk_app_secret":"fake"`, 1), auth, 400},
		{"bad property", "POST", "/api/v3/hosts/app/2/list_hosts", strings.Replace(validBody, `"rules":[{"field":"bk_host_id","operator":"equal","value":101}]`, `"rules":[{"field":"invented","operator":"equal","value":"x"}]`, 1), auth, 400},
		{"bad operator", "POST", "/api/v3/hosts/app/2/list_hosts", strings.Replace(validBody, `"rules":[{"field":"bk_host_id","operator":"equal","value":101}]`, `"rules":[{"field":"bk_host_id","operator":"regex","value":101}]`, 1), auth, 400},
		{"business page limit", "POST", "/api/v3/biz/search/0", `{"fields":["bk_biz_id"],"page":{"start":0,"limit":201,"sort":"bk_biz_id"}}`, auth, 400},
		{"negative offset", "POST", "/api/v3/host/topo/relation/read", `{"bk_biz_id":2,"page":{"start":-1,"limit":200}}`, auth, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			r.Header.Set("X-Bkapi-Authorization", tc.header)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			require.Equal(t, tc.status, w.Code, w.Body.String())
			require.NotContains(t, w.Body.String(), "fake-blueking-secret")
		})
	}
}
