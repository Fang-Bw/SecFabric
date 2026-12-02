package mock_test

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestB2FinalReviewTopsecJSONIntegerWireAndSignature(t *testing.T) {
	for _, tc := range []struct{ operation, path, command string }{
		{"built_rules.show", "/SE/builtRule/showList/", `{"security_policy":"scope-a","rule_type":"built","page":"10000000","rows":"10000000"}`},
		{"built_rules.search", "/SE/builtRule/searchList/", `{"security_policy":"scope-a","rule_type":"built","attack_type":"all","conditionQuery":"","page":"10000000","rows":"10000000"}`},
	} {
		t.Run(tc.operation, func(t *testing.T) {
			var input map[string]any
			require.NoError(t, json.Unmarshal([]byte(`{"securityPolicy":"scope-a","page":10000000,"rows":10000000}`), &input))
			require.IsType(t, float64(0), input["page"])
			var query url.Values
			e, d := b2TopsecDevice(t, b2TopsecIDs[4], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.path, r.URL.Path)
				query = r.URL.Query()
				_, _ = io.WriteString(w, `{"result":true,"rows":[],"total":0}`)
			}))
			_, err := e.Invoke(context.Background(), d, tc.operation, input)
			require.NoError(t, err)
			assert.Equal(t, "10000000", query.Get("page"))
			assert.Equal(t, "10000000", query.Get("rows"))
			// The expected ordered command is literal and independent of package CEL.
			digest := md5.Sum([]byte("fake-session-secretfake-token" + tc.path + tc.command))
			assert.Equal(t, hex.EncodeToString(digest[:]), query.Get("codeRun"))
		})
	}
}

func TestB2FinalReviewFWUnknownLogoutPreservesSession(t *testing.T) {
	for _, id := range b2TopsecIDs[:3] {
		t.Run(id, func(t *testing.T) {
			otherVariant := "/home/restLogout/"
			if id == b2TopsecIDs[2] {
				otherVariant = "/home/index/logout/"
			}
			for _, path := range []string{"/not-a-native-route/logout/", otherVariant, "/home/index/logout/extra", "/home/restLogout/extra"} {
				t.Run(path, func(t *testing.T) { b2FinalReviewUnknownLogout(t, id, path) })
			}
		})
	}
}

func b2FinalReviewUnknownLogout(t *testing.T, id, path string) {
	t.Helper()
	h, err := mock.New(id, mock.Options{Credential: "fake-topsec-pass"})
	require.NoError(t, err)
	query := url.Values{"userMark": {"demo"}, "token": {"fake-topsec-pass-token-0"}}
	// Sign the attempted path, including unknown paths, so authentication cannot
	// hide a route-validation failure for the 3.7.6 variant.
	digest := md5.Sum([]byte("fake-topsec-pass-sessionfake-topsec-pass-token-0" + path + "{}"))
	query.Set("codeRun", hex.EncodeToString(digest[:]))
	request := httptest.NewRequest(http.MethodGet, path+"?"+query.Encode(), nil)
	request.Header.Set("Cookie", "SESSID=fake-topsec-pass-sid")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	assert.GreaterOrEqual(t, response.Code, 400, "unknown logout path must be rejected")
	e, d := b2TopsecDevice(t, id, h)
	d.Secret["session_token"] = "fake-topsec-pass-token-0"
	d.Secret["session_secret"] = "fake-topsec-pass-session"
	d.Secret["cookie"] = "SESSID=fake-topsec-pass-sid"
	d.Secret["user_mark"] = "demo"
	_, err = e.Invoke(context.Background(), d, "blacklist.add", map[string]any{"ip": "192.0.2.51"})
	require.NoError(t, err, "rejected path must preserve the active session and unused token")
	d.Secret["session_token"] = "fake-topsec-pass-token-1"
	_, err = e.Invoke(context.Background(), d, "logout", nil)
	require.NoError(t, err, "the exact native logout path must remain usable")
	d.Secret["session_token"] = "fake-topsec-pass-token-2"
	_, err = e.Invoke(context.Background(), d, "blacklist.add", map[string]any{"ip": "192.0.2.52"})
	require.Error(t, err, "successful native logout must deactivate the session")
}

func TestB2FinalReviewCapabilitiesExposeSinglePages(t *testing.T) {
	for _, tc := range []struct {
		id, capability, field, pageInput, sizeInput, pageWire, sizeWire string
		total, defaultSize                                              int
	}{
		{b2Venus, "x-venus.sites.read", "list", "page", "page_size", "page", "pageSize", 2, 1},
		{"waf/aliyun-waf3", "x-aliyun.waf.resources.read", "Resources", "PageNumber", "PageSize", "PageNumber", "PageSize", 21, 20},
		{"firewall/aliyun-cloud-firewall", "x-aliyun.cloudfw.assets.read", "Assets", "CurrentPage", "PageSize", "CurrentPage", "PageSize", 21, 20},
		{"firewall/aliyun-simple-application-server-firewall", "x-aliyun.swas.rules.read", "FirewallRules", "PageNumber", "PageSize", "PageNumber", "PageSize", 21, 20},
	} {
		t.Run(tc.id, func(t *testing.T) {
			calls := 0
			e, d := b2VRDevice(t, tc.id, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				page, pageErr := strconv.Atoi(r.URL.Query().Get(tc.pageWire))
				size, sizeErr := strconv.Atoi(r.URL.Query().Get(tc.sizeWire))
				if pageErr != nil || sizeErr != nil || page < 1 || size < 1 {
					t.Error("native page and size must be positive decimal integers")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				items := []any{}
				for i := (page - 1) * size; i < min(page*size, tc.total); i++ {
					items = append(items, map[string]any{"id": fmt.Sprintf("item-%d", i)})
				}
				w.Header().Set("Content-Type", "application/json")
				body := map[string]any{"RequestId": "fake-request", "TotalCount": tc.total, tc.field: items}
				if tc.id == b2Venus {
					body = map[string]any{"code": 0, "data": map[string]any{"list": items, "total": tc.total}}
				}
				_ = json.NewEncoder(w).Encode(body)
			}))
			if tc.id != b2Venus {
				d.Config = map[string]any{"base_url": d.Config["base_url"], "tls_verify": false, "region_id": "cn-hangzhou", "instance_id": "fake-b2-instance", "access_key_id": "fake-b2-access-id"}
				d.Secret = map[string]any{"access_key_secret": "fake-b2-secret"}
			}
			read := runner.New(e)
			var collected []any
			for page := 1; page <= 2; page++ {
				t.Run(fmt.Sprintf("page-%d", page), func(t *testing.T) {
					input := map[string]any{}
					if page == 2 {
						input[tc.pageInput] = float64(page)
					}
					before := calls
					result, err := read.Execute(context.Background(), d, tc.capability, input, 0)
					require.NoError(t, err)
					require.Equal(t, before+1, calls, "each capability call retrieves exactly one native page")
					data := result.Data.(map[string]any)
					require.EqualValues(t, page, data["page"])
					require.EqualValues(t, tc.defaultSize, data["pageSize"])
					require.EqualValues(t, tc.total, data["total"])
					items, ok := data["items"].([]any)
					require.True(t, ok)
					require.Len(t, items, min(tc.defaultSize, tc.total-(page-1)*tc.defaultSize))
					collected = append(collected, items...)
				})
			}
			for i, item := range collected {
				require.Equal(t, fmt.Sprintf("item-%d", i), item.(map[string]any)["id"])
			}
			assert.Len(t, collected, tc.total, "manual page traversal must retrieve every native row")
			t.Run("explicit-size", func(t *testing.T) {
				result, err := read.Execute(context.Background(), d, tc.capability, map[string]any{tc.pageInput: float64(2), tc.sizeInput: float64(1)}, 0)
				require.NoError(t, err)
				data, err := json.Marshal(result.Data)
				require.NoError(t, err)
				require.JSONEq(t, fmt.Sprintf(`{"page":2,"pageSize":1,"total":%d,"items":[{"id":"item-1"}]}`, tc.total), string(data))
			})
			t.Run("invalid-boundaries", func(t *testing.T) {
				before := calls
				for _, input := range []map[string]any{{tc.pageInput: 0}, {tc.sizeInput: 0}, {tc.sizeInput: 101}} {
					_, err := read.Execute(context.Background(), d, tc.capability, input, 0)
					require.ErrorContains(t, err, "SF_INPUT_INVALID")
				}
				require.Equal(t, before, calls)
			})
		})
	}
}

func TestB2FinalReviewRiversecSitesHasNoInventedRowLimit(t *testing.T) {
	sites := make([]any, 1001)
	for i := range sites {
		sites[i] = map[string]any{"id": fmt.Sprintf("site-%d", i)}
	}
	e, d := b2VRDevice(t, b2River, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"err_no": 0, "sites": sites})
	}))
	native, err := e.Invoke(context.Background(), d, "sites.list", nil)
	require.NoError(t, err)
	require.Len(t, native.Data.(map[string]any)["sites"], 1001)
	result, err := runner.New(e).Execute(context.Background(), d, "x-riversec.sites.read", nil, 0)
	require.NoError(t, err, "a valid native list must not fail an invented capability row limit")
	require.Equal(t, native.Data.(map[string]any)["sites"], result.Data.(map[string]any)["sites"])
}
