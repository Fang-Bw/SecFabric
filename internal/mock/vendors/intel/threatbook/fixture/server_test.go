package fixture

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSignedDomainMutationsStartEmptyAndRejectBadSignatures(t *testing.T) {
	h := New("tdp", 91, "fake-control-key").(*server)
	require.Empty(t, h.blocked)
	mac := hmac.New(sha256.New, []byte("fake-control-key"))
	_, _ = mac.Write([]byte("fake-control-key1791374400"))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	for _, step := range []struct {
		operation, sign string
		status          int
		blocked         bool
	}{{"add", "invalid", 401, false}, {"add", sig, 200, true}, {"delete", sig, 200, false}} {
		q := url.Values{"api_key": {"fake-control-key"}, "auth_timestamp": {"1791374400"}, "sign": {step.sign}}
		r := httptest.NewRequest(http.MethodPost, "/api/v1/linkage_block/deny_list/operate?"+q.Encode(), strings.NewReader(`{"block_direction":"out","operate":"`+step.operation+`","ioc_list":["response.example.invalid"],"remark":"fixture"}`))
		r.Header.Set("Content-Type", "application/json;charset=UTF-8")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		require.Equal(t, step.status, w.Code)
		require.Equal(t, step.blocked, h.blocked["response.example.invalid"])
	}
}

func TestLookupEchoesRequestedIOCAndRejectsMissingResource(t *testing.T) {
	h := New("cloudapi-v3", 73, "fake-lookup-key")
	for _, resource := range []string{"192.0.2.73", "198.51.100.19,192.0.2.73", ""} {
		r := httptest.NewRequest(http.MethodGet, "/v3/scene/ip_reputation?apikey=fake-lookup-key&resource="+url.QueryEscape(resource), nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if resource == "" {
			require.Equal(t, 400, w.Code)
		} else {
			require.Equal(t, 200, w.Code)
			var response struct {
				Data map[string]map[string]any `json:"data"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
			require.Len(t, response.Data, len(strings.Split(resource, ",")))
			for _, ioc := range strings.Split(resource, ",") {
				require.Contains(t, response.Data, ioc)
				require.NotContains(t, response.Data[ioc], "resource")
				require.NotContains(t, response.Data[ioc], "kind")
			}
			require.NotContains(t, w.Body.String(), "203.0.113.66")
		}
	}
}

func TestR19CloudAndSandboxRequireResourceAtOfficialPaths(t *testing.T) {
	for _, tc := range []struct{ product, path string }{
		{"cloudapi-v3", "/v3/scene/ip_reputation"},
		{"cloudapi-v3", "/v3/domain/query"},
		{"claudsandbox-v3", "/v3/file/report"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			h := New(tc.product, 19, "fake-r19-key")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path+"?apikey=fake-r19-key", nil))
			require.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestHfishPagedInventoryStopsAndRequiresPageShape(t *testing.T) {
	h := New("hfish", 73, "fake-page-key")
	for _, page := range []string{"1", "2", "invalid"} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/attack/ip?api_key=fake-page-key&page="+page+"&limit=20", strings.NewReader(`{}`))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if page == "invalid" {
			require.Equal(t, 400, w.Code)
			continue
		}
		require.Equal(t, 200, w.Code)
		if page == "2" {
			require.Contains(t, w.Body.String(), `"attack_ip":[]`)
		}
	}
}

func TestHostNestedPageControlsEndInventory(t *testing.T) {
	h := New("tdp-host", 37, "fake-host-key")
	r := httptest.NewRequest(http.MethodPost, "/api/web/host/getFallHostSumList", strings.NewReader(`{"condition":{"fuzzy":{"keyword":""}},"page":{"cur_page":2,"page_size":20}}`))
	r.Header.Set("Content-Type", "application/json;charset=UTF-8")
	r.Header.Set("tdp-authentication", "fake-host-key")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, 200, w.Code)
	require.Contains(t, w.Body.String(), `"items":[]`)
	require.Contains(t, w.Body.String(), `"cur_page":2`)
}
