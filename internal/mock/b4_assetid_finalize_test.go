package mock_test

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestB4AssetIDDemoSpecifications(t *testing.T) {
	checked := 0
	for _, definition := range mock.List() {
		if _, included := b4AssetIDPackages[definition.ID]; !included {
			continue
		}
		p, report := pkgspec.Load(filepath.Join("../../packages", definition.ID))
		require.Empty(t, report.Errors, report.String())
		checked++
		t.Run(definition.ID, func(t *testing.T) {
			require.NotNil(t, definition.Demo)
			spec := definition.Demo
			require.NotEmpty(t, spec.Name(p))
			require.Equal(t, "b4-assetid-demo", spec.Labels["site"])
			readable := definition.ID != "edr/dptech-eds" && definition.ID != "gateway/das-gateway-v3"
			require.Equal(t, readable, spec.Probe)
			handler, err := mock.New(definition.ID, mock.Options{Credential: "fake-b4-fresh-demo-secret"})
			require.NoError(t, err)
			server := httptest.NewServer(handler)
			defer server.Close()
			config, secrets := spec.Credentials(p, server.URL, "fake-b4-fresh-demo-secret")
			require.Equal(t, "fake-b4-fresh-demo-secret", secrets["credential"])
			require.NotEqual(t, true, config["interface_verified"])
			if !readable {
				return
			}
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: definition.ID, PackageRef: p, Config: config, Secret: secrets}
			_, err = e.Invoke(context.Background(), d, p.Probe.Operation, p.Probe.Input)
			require.NoError(t, err)
		})
	}
	require.Equal(t, 18, checked, "all batch registrations must have a valid package")
}

func TestB4SASCompleteInventory(t *testing.T) {
	p, report := pkgspec.Load("../../packages/vuln/aliyun-sas-vulnerability-management")
	require.Empty(t, report.Errors, report.String())
	require.GreaterOrEqual(t, len(p.Operations), 12)
	require.GreaterOrEqual(t, len(p.Interfaces), 12)
	for _, op := range p.Operations {
		require.Equal(t, "form", pkgspec.Merge(p.Connector, op).Request.Encoding)
		require.Contains(t, op.SourceRef, "octobus@fe5f59b:services/aliyun__sas-vulnerability-management#")
	}
	historical, historicalReport := pkgspec.FromFiles(packagehistory.Files(t, "vuln/aliyun-sas-vulnerability-management"))
	require.Empty(t, historicalReport.Errors, historicalReport.String())
	require.Empty(t, historical.Bindings, "repair/whitelist writes require separate governance evidence")
}

func TestB4DBAuditFormEnabled(t *testing.T) {
	p, report := pkgspec.Load("../../packages/siem/das-dbaudit")
	require.Empty(t, report.Errors, report.String())
	op, ok := p.Operation("createipfilter")
	require.True(t, ok)
	require.Equal(t, "form", op.Request.Encoding)
	for _, entry := range p.Interfaces {
		if entry.Operation == op.ID {
			require.Equal(t, "raw", entry.Class)
		}
	}
	historical, historicalReport := pkgspec.FromFiles(packagehistory.Files(t, "siem/das-dbaudit"))
	require.Empty(t, historicalReport.Errors, historicalReport.String())
	require.Empty(t, historical.Bindings)
}

// The fixed HMAC value was calculated with Python's standard library from the
// native scalar parameters; the server checks actual form bytes independently.
func TestB4SASFormSignatureGolden(t *testing.T) {
	p, report := pkgspec.Load("../../packages/vuln/aliyun-sas-vulnerability-management")
	require.Empty(t, report.Errors, report.String())
	observed := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		observed++
		require.Equal(t, "POST", r.Method)
		require.Equal(t, "/", r.URL.Path)
		require.Empty(t, r.URL.RawQuery)
		require.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
		require.NoError(t, r.ParseForm())
		require.Equal(t, "主机 a+b/*~", r.PostForm.Get("AliasName"))
		require.Equal(t, "host-41,host-42", r.PostForm.Get("Uuids"))
		require.Equal(t, "cve", r.PostForm.Get("Type"))
		require.Equal(t, "/0nYwHwqiNX7jKU8UwaQVM9sTwQ=", r.PostForm.Get("Signature"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"RequestId":"fixture-sas","TotalCount":0,"VulRecords":[]}`)
	}))
	defer server.Close()
	e := executor.New(executor.Options{Expressions: expr.New(expr.Options{UUID: func() string { return "00000001-0000-4000-8000-000000000000" }})})
	defer e.Close()
	d := executor.Device{ID: "sas-golden", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"credential": "fake-b4-credential", "access_key": "fake-b4-access-key"}}
	ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 8, 4, 0, 0, 0, time.UTC))
	_, err := e.Invoke(ctx, d, "describevullist", map[string]any{"AliasName": "主机 a+b/*~", "Type": "cve", "Uuids": "host-41,host-42", "CurrentPage": 1, "PageSize": 20})
	require.NoError(t, err)
	require.Equal(t, 1, observed)
	_, err = e.Invoke(ctx, d, "describevullist", map[string]any{"Action": "ModifyOperateVul"})
	require.Error(t, err)
	require.Equal(t, 1, observed, "system parameters must not be caller-controlled")
}

func TestB4DBAuditEncodedBody(t *testing.T) {
	p, report := pkgspec.Load("../../packages/siem/das-dbaudit")
	require.Empty(t, report.Errors, report.String())
	observed := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		observed = true
		require.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
		require.NoError(t, r.ParseForm())
		require.Empty(t, r.URL.RawQuery)
		data := map[string]any{}
		require.NoError(t, json.Unmarshal([]byte(r.PostForm.Get("data")), &data))
		require.Equal(t, map[string]any{"Name": "fixture + & filter", "IpFilterList": "192.0.2.41", "InstanceId": ""}, data)
		require.Equal(t, "1b41028ad1f115d7e41913f2bd4c8d07", r.PostForm.Get("accessSign"))
		_, _ = io.WriteString(w, `{"success":true,"code":200,"data":{}}`)
	}))
	defer server.Close()
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: "dbaudit-form", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"credential": "fake-b4-credential", "access_key": "fake-b4-access-key"}}
	ctx := expr.WithNow(context.Background(), time.Date(2026, 10, 8, 4, 0, 0, 0, time.UTC))
	_, err := e.Invoke(ctx, d, "createipfilter", map[string]any{"Name": "fixture + & filter", "IpFilterList": "192.0.2.41"})
	require.NoError(t, err)
	require.True(t, observed)
	require.NotContains(t, strings.ToLower(p.Probe.Operation), "create")
}

func TestB4SASMockRejectsFormTampering(t *testing.T) {
	handler, err := mock.New("vuln/aliyun-sas-vulnerability-management", mock.Options{Credential: "fake-b4-credential"})
	require.NoError(t, err)
	// Same independently computed vector as the wire test, serialized separately.
	original := url.Values{"Action": {"DescribeVulList"}, "AccessKeyId": {"fake-b4-access-key"}, "Format": {"JSON"}, "SignatureMethod": {"HMAC-SHA1"}, "SignatureNonce": {"00000001000040008000000000000000"}, "SignatureVersion": {"1.0"}, "Timestamp": {"2026-10-08T04:00:00Z"}, "Version": {"2018-12-03"}, "AliasName": {"主机 a+b/*~"}, "Type": {"cve"}, "Uuids": {"host-41,host-42"}, "CurrentPage": {"1"}, "PageSize": {"20"}, "Signature": {"/0nYwHwqiNX7jKU8UwaQVM9sTwQ="}}
	for _, field := range []string{"", "AliasName", "Uuids", "Action", "AccessKeyId", "Timestamp", "SignatureNonce", "Signature"} {
		t.Run(field, func(t *testing.T) {
			form, err := url.ParseQuery(original.Encode())
			require.NoError(t, err)
			if field != "" {
				form.Set(field, "tampered")
			}
			req := httptest.NewRequest(http.MethodPost, "http://mock/", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, req)
			if field == "" {
				require.Equal(t, 200, response.Code)
			} else {
				require.Equal(t, 401, response.Code)
			}
		})
	}
}

func TestB4SASPaginationResignsEveryPage(t *testing.T) {
	p, report := pkgspec.Load("../../packages/vuln/aliyun-sas-vulnerability-management")
	require.Empty(t, report.Errors, report.String())
	handler, err := mock.New(p.Catalog.Mock, mock.Options{Credential: "fake-b4-credential"})
	require.NoError(t, err)
	pages, nonces := []string{}, []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		pages = append(pages, r.PostForm.Get("CurrentPage"))
		nonces = append(nonces, r.PostForm.Get("SignatureNonce"))
		r.Body = io.NopCloser(strings.NewReader(r.PostForm.Encode()))
		verified := httptest.NewRecorder()
		handler.ServeHTTP(verified, r)
		require.Equal(t, 200, verified.Code, "each page must authenticate against its own fields")
		count := 20
		if r.PostForm.Get("CurrentPage") == "2" {
			count = 1
		}
		records := make([]map[string]any, count)
		for i := range records {
			records[i] = map[string]any{"PrimaryId": i + 1, "Name": "fixture-vulnerability", "Necessity": "asap"}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"TotalCount": 21, "VulRecords": records})
	}))
	defer server.Close()
	sequence := 0
	e := executor.New(executor.Options{Expressions: expr.New(expr.Options{UUID: func() string { sequence++; return fmt.Sprintf("%08d-0000-4000-8000-000000000000", sequence) }})})
	defer e.Close()
	d := executor.Device{ID: "sas-pages", PackageRef: p, Config: map[string]any{"base_url": server.URL}, Secret: map[string]any{"credential": "fake-b4-credential", "access_key": "fake-b4-access-key"}}
	result, err := e.Invoke(context.Background(), d, "describevullist", map[string]any{"Type": "cve"})
	require.NoError(t, err)
	require.Len(t, result.Items, 21)
	require.Equal(t, []string{"1", "2"}, pages)
	require.Len(t, nonces, 2)
	require.NotEqual(t, nonces[0], nonces[1])
}
