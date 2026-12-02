package mock_test

import (
	"bytes"
	"context"
	"encoding/xml"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

const b2HuaweiPackage = "firewall/huawei-usg6000e"
const b2HuaweiPath = "/restconf/data/huawei-address-set:address-set/addr-group=public,Test%20Book"

func b2HuaweiInput(v4, v6 []string) map[string]any {
	return map[string]any{"device_name": "public", "book_name": "Test Book", "desc": "B2 & <tag> \"quote\" 'single'", "ipv4_list": v4, "ipv6_list": v6}
}
func b2HuaweiLoad(t *testing.T) *pkgspec.Package {
	t.Helper()
	p, report := pkgspec.Load(filepath.Join("../../packages", b2HuaweiPackage))
	require.Empty(t, report.Errors, report.String())
	return p
}
func b2HuaweiExecutor(t *testing.T, handler http.Handler) (*executor.Executor, executor.Device) {
	t.Helper()
	p := b2HuaweiLoad(t)
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	policy, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.1/32"}})
	require.NoError(t, err)
	engine := executor.New(executor.Options{Egress: policy})
	t.Cleanup(engine.Close)
	return engine, executor.Device{ID: t.Name(), PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": false}, Secret: map[string]any{"username": "demo", "password": "fake-b2-huawei-password"}}
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestB2HuaweiFixedShapesWire(t *testing.T) {
	cases := []struct {
		name     string
		v4, v6   []string
		elements string
	}{
		{"empty", []string{}, []string{}, ""},
		{"ipv4", []string{"192.0.2.41"}, []string{}, "<elements><elem-id>1</elem-id><address-ipv4>192.0.2.41/32</address-ipv4></elements>"},
		{"ipv6", []string{}, []string{"2001:db8::41"}, "<elements><elem-id>1</elem-id><address-ipv6>2001:db8::41/64</address-ipv6></elements>"},
		{"dual", []string{"192.0.2.41"}, []string{"2001:db8::41"}, "<elements><elem-id>1</elem-id><address-ipv4>192.0.2.41/32</address-ipv4></elements><elements><elem-id>2</elem-id><address-ipv6>2001:db8::41/64</address-ipv6></elements>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body, path string
			var calls atomic.Int32
			h, err := mock.New(b2HuaweiPackage, mock.Options{Credential: "fake-b2-huawei-password"})
			require.NoError(t, err)
			e, d := b2HuaweiExecutor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				raw, _ := io.ReadAll(r.Body)
				body = string(raw)
				path = r.RequestURI
				r.Body = io.NopCloser(bytes.NewReader(raw))
				require.Equal(t, "PUT", r.Method)
				require.Equal(t, "application/yang-data+xml", r.Header.Get("Content-Type"))
				require.Equal(t, "application/yang-data+xml", r.Header.Get("Accept"))
				user, pass, ok := r.BasicAuth()
				require.True(t, ok)
				require.Equal(t, "demo", user)
				require.Equal(t, "fake-b2-huawei-password", pass)
				h.ServeHTTP(w, r)
			}))
			input := b2HuaweiInput(tc.v4, tc.v6)
			out, err := e.Invoke(context.Background(), d, "address_group.replace."+tc.name, input)
			require.NoError(t, err)
			require.Equal(t, 200, out.Status)
			require.Equal(t, int32(1), calls.Load())
			require.Equal(t, b2HuaweiPath, path)
			var escaped bytes.Buffer
			require.NoError(t, xml.EscapeText(&escaped, []byte(input["desc"].(string))))
			require.Equal(t, "<addr-group><desc>"+escaped.String()+"</desc>"+tc.elements+"</addr-group>", body)
			require.Contains(t, out.Data, "<updated>true</updated>")
		})
	}
}
func TestB2HuaweiValidationBeforeNetwork(t *testing.T) {
	var calls atomic.Int32
	e, d := b2HuaweiExecutor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(200) }))
	for _, op := range []string{"empty", "ipv4", "ipv6", "dual"} {
		for _, v4 := range [][]string{{"192.0.2.1", "192.0.2.2"}, {"999.1.1.1"}, {"192.0.2.1/32"}} {
			_, err := e.Invoke(context.Background(), d, "address_group.replace."+op, b2HuaweiInput(v4, []string{}))
			require.Error(t, err)
		}
		_, err := e.Invoke(context.Background(), d, "address_group.replace."+op, b2HuaweiInput([]string{}, []string{"2001:db8::1", "2001:db8::2"}))
		require.Error(t, err)
	}
	for _, key := range []string{"device_name", "book_name"} {
		input := b2HuaweiInput([]string{"192.0.2.1"}, []string{})
		input[key] = "bad/name"
		_, err := e.Invoke(context.Background(), d, "address_group.replace.ipv4", input)
		require.Error(t, err)
	}
	input := b2HuaweiInput([]string{"192.0.2.1"}, []string{})
	input["xml"] = "<injected/>"
	_, err := e.Invoke(context.Background(), d, "address_group.replace.ipv4", input)
	require.Error(t, err)
	_, err = e.Invoke(context.Background(), d, "address_group.replace.ipv6", b2HuaweiInput([]string{}, []string{"not-ipv6"}))
	require.Error(t, err)
	require.Zero(t, calls.Load())
}
func TestB2HuaweiHTTPFailures(t *testing.T) {
	for _, status := range []int{401, 403, 422, 500} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			var calls atomic.Int32
			e, d := b2HuaweiExecutor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.Header().Set("Content-Type", "application/yang-data+xml")
				w.WriteHeader(status)
				_, _ = io.WriteString(w, "<error>synthetic failure</error>")
			}))
			_, err := e.Invoke(context.Background(), d, "address_group.replace.empty", b2HuaweiInput([]string{}, []string{}))
			require.Error(t, err)
			require.NotContains(t, err.Error(), "fake-b2-huawei-password")
			require.Equal(t, int32(1), calls.Load())
		})
	}
	h, err := mock.New(b2HuaweiPackage, mock.Options{Credential: "fake-b2-huawei-password"})
	require.NoError(t, err)
	e, d := b2HuaweiExecutor(t, h)
	d.Secret["password"] = "fake-wrong-password"
	_, err = e.Invoke(context.Background(), d, "address_group.replace.empty", b2HuaweiInput([]string{}, []string{}))
	require.ErrorContains(t, err, "SF_UPSTREAM_FORBIDDEN")
}
func TestB2HuaweiPackageSafetyAndOffline(t *testing.T) {
	p := b2HuaweiLoad(t)
	packagehistory.RequireCurrent(t, p.Metadata.Name, p.Metadata.Version, p.Digest, "1.0.2")
	require.GreaterOrEqual(t, len(p.Operations), 4)
	require.GreaterOrEqual(t, len(p.Interfaces), 4)
	historical, historicalReport := pkgspec.FromFiles(packagehistory.Files(t, "firewall/huawei-usg6000e"))
	require.Empty(t, historicalReport.Errors, historicalReport.String())
	require.Empty(t, historical.Bindings)
	require.Empty(t, historical.Datasets)
	for _, previous := range historical.Operations {
		op, ok := p.Operation(previous.ID)
		require.True(t, ok, "historical mutation %s missing", previous.ID)
		require.Equal(t, "mutation", op.Kind)
		require.Equal(t, "L2", op.Risk)
		require.False(t, op.Idempotent)
		require.Equal(t, "xml", op.Request.Encoding)
		require.Equal(t, "octobus@fe5f59b:services/huawei__fw-usg6000e#UpdateAddressGroup", op.SourceRef)
	}
	// Raw classification described this release; later evidence may map it.
	for _, entry := range historical.Interfaces {
		require.Equal(t, "raw", entry.Class)
	}
	op, ok := p.Operation(p.Probe.Operation)
	require.True(t, ok)
	require.Equal(t, "mutation", op.Kind)
	require.Empty(t, p.Probe.Input)
	found := false
	for _, definition := range mock.List() {
		if definition.ID == b2HuaweiPackage {
			found = true
			require.Nil(t, definition.Demo)
			require.Empty(t, definition.Capabilities)
		}
	}
	require.True(t, found)
	report := pkgtest.Run(context.Background(), p, "")
	for _, c := range report.Cases {
		require.Equal(t, "PASS", c.Status, c.Name+": "+c.Message)
	}
	require.True(t, report.Success)
}
func TestB2HuaweiHealthProbeRejectsMutationWithoutNetwork(t *testing.T) {
	var calls atomic.Int32
	e, d := b2HuaweiExecutor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(200) }))
	metadata := testutil.Setup(t)
	reg := registry.New(metadata.DB, metadata.Auth, true)
	_, err := reg.Import(metadata.Context, filepath.Join("../../packages", b2HuaweiPackage))
	require.NoError(t, err)
	keys, err := secret.New(bytes.Repeat([]byte{5}, 32))
	require.NoError(t, err)
	service := device.New(metadata.DB, metadata.Auth, reg, keys, e)
	result, err := service.Probe(metadata.Context, device.ProbeInput{PackageName: d.PackageRef.Metadata.Name, PackageVersion: d.PackageRef.Metadata.Version, Config: d.Config, Secrets: d.Secret})
	require.NoError(t, err)
	require.False(t, result.Success)
	require.NotNil(t, result.Error)
	require.Equal(t, "SF_MUTATION_REQUIRES_CHANGE", result.Error.Code)
	require.Zero(t, calls.Load())
	require.False(t, strings.Contains(result.Error.Message, "fake-b2-huawei-password"))
}

func TestB2HuaweiDefaultDescriptionAndEmptyResponse(t *testing.T) {
	var bodies []string
	e, d := b2HuaweiExecutor(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		bodies = append(bodies, string(raw))
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, description := range []any{nil, " \t\n ", "  保留 & <值>  "} {
		input := b2HuaweiInput([]string{}, []string{})
		if description == nil {
			delete(input, "desc")
		} else {
			input["desc"] = description
		}
		out, err := e.Invoke(context.Background(), d, "address_group.replace.empty", input)
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, out.Status)
	}
	require.Equal(t, []string{"<addr-group><desc>API Block_IP</desc></addr-group>", "<addr-group><desc>API Block_IP</desc></addr-group>", "<addr-group><desc>保留 &amp; &lt;值&gt;</desc></addr-group>"}, bodies)
}
