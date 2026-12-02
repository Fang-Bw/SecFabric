package huorong

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

func loadPackage(t *testing.T) *pkgspec.Package {
	t.Helper()
	p, report := pkgspec.Load("../../../../../packages/edr/huorong-edr-v1-0")
	require.Empty(t, report.Errors, "%+v", report.Errors)
	return p
}

func TestPackageConfirmedMappingsAndOfflineCases(t *testing.T) {
	p := loadPackage(t)
	require.GreaterOrEqual(t, len(p.Datasets), 4, "host, high-risk inventory, groups, virus statistics")
	for _, entry := range p.Interfaces {
		require.Equal(t, "confirmed", entry.Status, entry.Operation)
	}
	report := pkgtest.Run(context.Background(), p, "")
	for _, c := range report.Cases {
		if c.Status == "FAIL" {
			t.Errorf("%s: %s", c.Name, c.Message)
		}
	}
	require.True(t, report.Success)
}

func TestRealExecutorHRESSPaginationAndSharedHosts(t *testing.T) {
	p := loadPackage(t)
	for i := range p.Operations {
		if p.Operations[i].Pagination != nil {
			p.Operations[i].Pagination.PageSize = 17
		}
	}
	server := httptest.NewServer(New(42, "fake-huorong-key"))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "huorong", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"secret_id": "demo", "secret_key": "fake-huorong-key"}}
	for _, op := range []string{"host.list", "host.vulnerabilities", "virus_event.count"} {
		result, err := e.Invoke(context.Background(), d, op, nil)
		require.NoError(t, err, op)
		require.Len(t, result.Items, 60, op)
		require.Equal(t, 4, result.Pages, op)
		if op == "host.list" {
			require.Equal(t, "10.20.0.10", result.Items[0].(map[string]any)["local_ip"])
		}
	}
	d.ID = "wrong-key"
	d.Secret["secret_key"] = "fake-wrong-key"
	_, err := e.Invoke(context.Background(), d, "group.list", nil)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "fake-wrong-key")
}

func TestHRESSRejectsUnsignedBodies(t *testing.T) {
	h := New(42, "fake-huorong-key")
	r := httptest.NewRequest(http.MethodPost, "/api/clnts/_list", strings.NewReader(`{"limit":2,"offset":0}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, 401, w.Code)
	require.JSONEq(t, `{"errno":1,"errmsg":"authentication failed"}`, w.Body.String())
}

func signedRequest(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/api/clnts/_list", strings.NewReader(body))
	expires := strconv.FormatInt(time.Now().Add(time.Minute).Unix(), 10)
	digest := md5.Sum([]byte(body))
	encoded := base64.StdEncoding.EncodeToString(digest[:])
	mac := hmac.New(sha1.New, []byte("fake-huorong-key"))
	_, err := mac.Write([]byte("demo\n" + expires + "\nPOST\n" + encoded + "\napi/clnts/_list"))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-MD5", encoded)
	req.Header.Set("Authorization", "HRESSdemo:"+expires+":"+url.QueryEscape(base64.StdEncoding.EncodeToString(mac.Sum(nil))))
	return req
}

func TestHRESSBindsBodyAndReturnsVendorPaginationErrors(t *testing.T) {
	handler := New(42, "fake-huorong-key")
	req := signedRequest(`{"limit":2,"offset":0}`)
	req.Body = io.NopCloser(strings.NewReader(`{"limit":3,"offset":0}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	require.Equal(t, 401, response.Code)
	req = signedRequest(`{"limit":0,"offset":0}`)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	require.Equal(t, 200, response.Code)
	require.JSONEq(t, `{"errno":2,"errmsg":"invalid pagination"}`, response.Body.String())
}

func TestDatasetNormalizationPreservesSharedHostFacts(t *testing.T) {
	p := loadPackage(t)
	upstream := httptest.NewServer(New(42, "fake-huorong-key"))
	defer upstream.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	device := executor.Device{ID: "dataset", PackageRef: p, Config: map[string]any{"base_url": upstream.URL, "tls_verify": true}, Secret: map[string]any{"secret_id": "demo", "secret_key": "fake-huorong-key"}}
	for _, dataset := range p.Datasets {
		result, err := e.Invoke(context.Background(), device, dataset.Operation, nil)
		require.NoError(t, err, dataset.ID)
		require.NotEmpty(t, result.Items, dataset.ID)
		row, err := dataset.Normalize(context.Background(), result.Items[0])
		require.NoError(t, err, dataset.ID)
		if dataset.Kind == "asset" || dataset.Kind == "metric" {
			require.Equal(t, "10.20.0.10", row["host_ip"])
			require.Equal(t, datasources.World(42)[0].Name, row["host_name"])
		}
	}
}
