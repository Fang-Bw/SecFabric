package veops

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func signed(q url.Values, path string) url.Values {
	keys := []string{}
	for k := range q {
		if k != "_key" && k != "_secret" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	text := path + "fake-veops-secret"
	for _, k := range keys {
		text += q.Get(k)
	}
	sum := sha1.Sum([]byte(text))
	q.Set("_key", "fake-veops-key")
	q.Set("_secret", hex.EncodeToString(sum[:]))
	return q
}
func TestStrictNativeContract(t *testing.T) {
	path := "/api/v0.1/ci/s"
	for _, tc := range []struct {
		name, key, value string
		want             int
	}{
		{"valid", "", "", 200}, {"page zero", "page", "0", 400}, {"count zero", "count", "0", 400}, {"unknown query", "extra", "x", 400}, {"unstable order", "sort", "private_ip", 400}, {"bad query", "q", "_type:unknown", 400}, {"wrong key", "_key", "bad", 401}, {"bad signature", "_secret", "bad", 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := url.Values{"q": {"_type:server"}, "page": {"1"}, "count": {"100"}, "sort": {"_id"}}
			if tc.key != "" {
				q.Set(tc.key, tc.value)
			}
			q = signed(q, path)
			if strings.HasPrefix(tc.key, "_") {
				q.Set(tc.key, tc.value)
			}
			r := httptest.NewRequest("GET", path+"?"+q.Encode(), nil)
			w := httptest.NewRecorder()
			New(25, "fake-veops-secret").ServeHTTP(w, r)
			require.Equal(t, tc.want, w.Code)
		})
	}
	for _, tc := range []struct {
		method, path string
		want         int
	}{{"GET", "/api/ci/s", 404}, {"POST", path, 405}} {
		q := signed(url.Values{}, tc.path)
		w := httptest.NewRecorder()
		New(25, "fake-veops-secret").ServeHTTP(w, httptest.NewRequest(tc.method, tc.path+"?"+q.Encode(), nil))
		require.Equal(t, tc.want, w.Code)
	}
}
func TestRuntimePaginationNormalizationAndOwnership(t *testing.T) {
	p, r := pkgspec.Load(packagePath)
	require.Empty(t, r.Errors, r.String())
	native := New(25, "fake-veops-secret")
	pages := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v0.1/ci/s" {
			pages = append(pages, r.URL.Query().Get("page"))
		}
		native.ServeHTTP(w, r)
	}))
	defer srv.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	p.Connector.HTTP.RateLimit.RPS = 1000
	p.Connector.HTTP.RateLimit.Burst = 1000
	d := executor.Device{ID: "veops", PackageRef: p, Config: map[string]any{"base_url": srv.URL}, Secret: map[string]any{"api_key": "fake-veops-key", "api_secret": "fake-veops-secret"}}
	for i := range p.Operations {
		if p.Operations[i].Pagination != nil {
			p.Operations[i].Pagination.PageSize = 1
		}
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
	require.Contains(t, pages, "2")
	for _, in := range []map[string]any{{"ip": "192.0.2.10"}, {"hostname": "secfabric-lab-server"}, {"ci_id": "101"}, {"ip": "192.0.2.10", "hostname": "secfabric-lab-server", "ci_id": "101"}} {
		out, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", in, 0)
		require.NoError(t, err)
		require.Len(t, out.Items, 1)
		item := out.Items[0].(map[string]any)
		require.Equal(t, "secfabric-lab-host-owner", item["owner"])
		require.Equal(t, "secfabric-lab-project", item["business_name"])
		require.Equal(t, "secfabric-lab-bu", item["department"])
	}
	for _, in := range []map[string]any{{"ip": "192.0.2.10", "ci_id": "102"}, {"ci_id": "999"}} {
		out, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", in, 0)
		require.NoError(t, err)
		require.Empty(t, out.Items)
	}
	for _, limit := range []int{1, 2} {
		out, err := e.Invoke(context.Background(), d, "servers.list", nil, executor.WithLimit(limit))
		require.NoError(t, err)
		require.Len(t, out.Items, limit, strconv.Itoa(limit))
	}
}

func TestHostnameUnderscoreIsExactAcrossSparsePages(t *testing.T) {
	p, report := pkgspec.Load(packagePath)
	require.Empty(t, report.Errors, report.String())
	p.Connector.HTTP.RateLimit.RPS = 1000
	p.Connector.HTTP.RateLimit.Burst = 1000
	for i := range p.Operations {
		if p.Operations[i].Pagination != nil {
			p.Operations[i].Pagination.PageSize = 1
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		require.True(t, New(25, "fake-veops-secret").(*handler).authorized(r.URL.Path, q))
		n, err := strconv.Atoi(q.Get("page"))
		require.NoError(t, err)
		names := []string{"webX1", "web_1"}
		require.LessOrEqual(t, n, 2)
		respond(w, map[string]any{"result": []map[string]any{{"_id": 100 + n, "ci_type": "server", "server_name": names[n-1], "private_ip": "192.0.2.10"}}, "numfound": 2, "total": 1, "page": n})
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "sparse", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"api_key": "fake-veops-key", "api_secret": "fake-veops-secret"}}
	out, err := e.Invoke(context.Background(), d, "servers.list", map[string]any{"hostname": "web_1"}, executor.WithLimit(1))
	require.NoError(t, err)
	require.Len(t, out.Items, 1)
	require.Equal(t, "web_1", out.Items[0].(map[string]any)["server_name"])
	require.Equal(t, 2, out.Pages)
}

func TestTruncatedLookupNeverClaimsUniqueAncestry(t *testing.T) {
	for _, duplicate := range []bool{false, true} {
		t.Run(strconv.FormatBool(duplicate), func(t *testing.T) {
			p, r := pkgspec.Load(packagePath)
			require.Empty(t, r.Errors, r.String())
			p.Connector.HTTP.RateLimit.RPS = 1000
			p.Connector.HTTP.RateLimit.Burst = 1000
			h := New(25, "fake-veops-secret").(*handler)
			if duplicate {
				h.rows = append(h.rows, map[string]any{"_id": 105, "ci_type": "server", "server_name": "duplicate", "private_ip": "192.0.2.10"})
			}
			srv := httptest.NewServer(h)
			defer srv.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: "limited", PackageRef: p, Config: map[string]any{"base_url": srv.URL}, Secret: map[string]any{"api_key": "fake-veops-key", "api_secret": "fake-veops-secret"}}
			out, err := runner.New(e).Execute(context.Background(), d, "asset.lookup", map[string]any{"ip": "192.0.2.10"}, 1)
			require.NoError(t, err)
			require.True(t, out.Truncated)
			require.Len(t, out.Items, 1)
			item := out.Items[0].(map[string]any)
			require.Empty(t, item["department"])
			require.Empty(t, item["business_name"])
			want := "incomplete-ancestor-search"
			if duplicate {
				want = "incomplete-host-search"
			}
			require.Equal(t, want, item["raw"].(map[string]any)["relationship_status"])
		})
	}
}
