package b5protocol_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	accessone "github.com/JimWen/secfabric/internal/mock/vendors/cloud/ctyun/accessone-v2"
	ccm "github.com/JimWen/secfabric/internal/mock/vendors/cloud/huawei/ccm-v3"
	dns "github.com/JimWen/secfabric/internal/mock/vendors/cloud/huawei/dns-v2"
	ssl "github.com/JimWen/secfabric/internal/mock/vendors/cloud/tencent/ssl-v2019-12-05"
	apisix "github.com/JimWen/secfabric/internal/mock/vendors/gateway/apache/apisix-v3-17"
	api7 "github.com/JimWen/secfabric/internal/mock/vendors/gateway/api7/enterprise-v3-10-2"
	hermes "github.com/JimWen/secfabric/internal/mock/vendors/gateway/hermes/gateway-v1"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type vendorCase struct {
	path string
	new  func(int64, string) http.Handler
}
type smokeCase struct {
	Config, Secret, Input map[string]any
	Operation, Dataset    string
}

func TestRealExecutorAgainstIndependentVendorMocks(t *testing.T) {
	for _, tc := range []vendorCase{
		{"gateway/apache-apisix-v3-17", apisix.New}, {"gateway/api7-enterprise-v3-10-2", api7.New},
		{"gateway/hermes-gateway-v1", hermes.New}, {"cloud/huawei-ccm-v3", ccm.New},
		{"cloud/huawei-dns-v2", dns.New}, {"cloud/tencent-ssl-v2019-12-05", ssl.New},
		{"cloud/ctyun-accessone-v2", accessone.New},
	} {
		t.Run(tc.path, func(t *testing.T) { checkVendor(t, tc) })
	}
}
func loadPackage(t *testing.T, path string) (*pkgspec.Package, smokeCase) {
	t.Helper()
	path = filepath.Join("../../../../../packages", path)
	p, report := pkgspec.Load(path)
	if len(report.Errors) > 0 {
		t.Fatalf("package invalid: %+v", report)
	}
	raw, err := os.ReadFile(filepath.Join(path, "tests/smoke.json"))
	if err != nil {
		t.Fatal(err)
	}
	var smoke smokeCase
	if err = json.Unmarshal(raw, &smoke); err != nil {
		t.Fatal(err)
	}
	for k, v := range smoke.Secret {
		if v == "$credential" {
			smoke.Secret[k] = "fake-gateway-secret"
		}
	}
	return p, smoke
}
func checkVendor(t *testing.T, tc vendorCase) {
	t.Helper()
	p, smoke := loadPackage(t, tc.path)
	server := httptest.NewServer(tc.new(42, "fake-gateway-secret"))
	defer server.Close()
	smoke.Config["base_url"] = server.URL
	e := executor.New(executor.Options{})
	defer e.Close()
	d := executor.Device{ID: tc.path, Config: smoke.Config, Secret: smoke.Secret, PackageRef: p}
	result, err := e.Invoke(context.Background(), d, smoke.Operation, smoke.Input)
	if err != nil {
		t.Fatalf("signed/authenticated read failed: %v", err)
	}
	if result.Status != 200 {
		t.Fatalf("unexpected status: %d", result.Status)
	}
	if smoke.Dataset != "" && len(result.Items) == 0 {
		t.Fatal("configuration read unexpectedly empty")
	}
	checkProtocolOperations(t, e, d)
	if strings.HasPrefix(tc.path, "cloud/") {
		checkTamperedSignature(t, e, d, smoke, tc.new)
	}
	for k := range smoke.Secret {
		smoke.Secret[k] = "fake-wrong-credential"
	}
	d.ID += "-denied"
	if _, err = e.Invoke(context.Background(), d, smoke.Operation, smoke.Input); err == nil {
		t.Fatal("wrong credentials accepted")
	}
}
func checkProtocolOperations(t *testing.T, e *executor.Executor, d executor.Device) {
	t.Helper()
	for _, c := range d.PackageRef.Cases {
		if c.Operation == "" || d.PackageRef.IsHidden(c.Operation) || !strings.HasSuffix(c.Name, " protocol") {
			continue
		}
		t.Run(c.Operation, func(t *testing.T) {
			if _, err := e.Invoke(context.Background(), d, c.Operation, c.Input); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func checkTamperedSignature(t *testing.T, e *executor.Executor, d executor.Device, smoke smokeCase, newServer func(int64, string) http.Handler) {
	t.Helper()
	handler := newServer(42, "fake-gateway-secret")
	tampered := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			r.Body = io.NopCloser(bytes.NewBufferString(`{"Limit":777,"Offset":0}`))
		} else {
			r.URL.RawQuery += "&changed=1"
		}
		handler.ServeHTTP(w, r)
	}))
	defer tampered.Close()
	d.Config = maps.Clone(d.Config)
	d.Config["base_url"] = tampered.URL
	d.ID += "-tamper"
	if _, err := e.Invoke(context.Background(), d, smoke.Operation, smoke.Input); err == nil {
		t.Fatal("signature accepted altered wire bytes")
	}
}
