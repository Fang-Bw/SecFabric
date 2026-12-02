package mock_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
)

var r19HuaweiPackages = []string{"cloud/huawei-ccm-v3", "cloud/huawei-dns-v2", "waf/huaweicloud-waf"}

// SC-S19: expected canonical components below are independent, authored facts;
// only standard-library SHA256/HMAC computes the expected digest, never CEL or
// the simulator's normalizer. All keys, times, paths and payloads are synthetic.
func TestR19HuaweiCanonicalSignatures(t *testing.T) {
	at := time.Date(2026, 10, 18, 3, 4, 5, 0, time.UTC)
	cases := []struct{ name, path, query, body, uri, canonicalQuery string }{
		{"no trailing slash empty body", "/v3/zones", "", "", "/v3/zones/", ""},
		{"existing trailing slash", "/v3/zones/", "", "", "/v3/zones/", ""},
		{"encoded path segments", "/v3/%7ezone/a%2fb:!", "", "", "/v3/~zone/a%2Fb%3A%21/", ""},
		{"relative and redundant segments", "/v3//old/../zone/./", "", "", "/v3/zone/", ""},
		{"query unicode space plus slash empty", "/v3/zones", "z=~&a=a+b%2Bc&empty=&%E4%BA%91=%2f", "", "/v3/zones/", "%E4%BA%91=%2F&a=a%20b%2Bc&empty=&z=~"},
		{"body bytes", "/v3/zones", "a=1", `{"name":"synthetic"}`, "/v3/zones/", "a=1"},
	}
	for _, path := range r19HuaweiPackages {
		t.Run(path, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/" + path)
			require.Empty(t, validation.Errors)
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					e := expr.New(expr.Options{Now: func() time.Time { return at }})
					values := map[string]any{"config": map[string]any{}, "secret": map[string]any{"ak": "fake-r19-ak", "sk": "fake-r19-sk"}, "vars": map[string]any{}, "request": map[string]any{"method": "POST", "host": "example.invalid", "path": tc.path, "query": tc.query, "bodyText": tc.body}}
					for _, variable := range p.Connector.Auth.Sign.Vars {
						program, err := e.Compile(expr.Signature, variable.Expr)
						require.NoError(t, err)
						value, err := program.Eval(context.Background(), values)
						require.NoError(t, err)
						values["vars"].(map[string]any)[variable.Name] = value
					}
					value, err := e.Value(expr.Signature, p.Connector.Auth.Sign.Headers, false)
					require.NoError(t, err)
					raw, err := value.Eval(context.Background(), values)
					require.NoError(t, err)
					headers := raw.(map[string]any)
					names := "host;x-sdk-date"
					canonicalHeaders := "host:example.invalid\nx-sdk-date:20261018T030405Z\n"
					if path != "cloud/huawei-ccm-v3" {
						contentType := "application/json"
						if tc.body != "" && path == "cloud/huawei-dns-v2" {
							contentType += "; charset=utf-8"
						}
						if tc.body != "" && path == "waf/huaweicloud-waf" {
							contentType += ";charset=utf-8"
						}
						require.Equal(t, contentType, headers["Content-Type"])
						names = "content-type;" + names
						canonicalHeaders = "content-type:" + contentType + "\n" + canonicalHeaders
					}
					canonical := strings.Join([]string{"POST", tc.uri, tc.canonicalQuery, canonicalHeaders, names, r19SHA(tc.body)}, "\n")
					mac := hmac.New(sha256.New, []byte("fake-r19-sk"))
					_, _ = mac.Write([]byte("SDK-HMAC-SHA256\n20261018T030405Z\n" + r19SHA(canonical)))
					want := "SDK-HMAC-SHA256 Access=fake-r19-ak, SignedHeaders=" + names + ", Signature=" + hex.EncodeToString(mac.Sum(nil))
					require.Equal(t, want, headers["Authorization"], "official canonical request: %q", canonical)
					require.Equal(t, tc.path, values["request"].(map[string]any)["path"])
				})
			}
		})
	}
}

func r19SHA(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func TestR19HuaweiOfficialMocksAndOffline(t *testing.T) {
	for _, path := range r19HuaweiPackages {
		t.Run(path, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/" + path)
			require.Empty(t, validation.Errors)
			handler, err := mock.New(p.Catalog.Mock, mock.Options{Seed: 42, Credential: "fake-r19-sk"})
			require.NoError(t, err)
			server := httptest.NewServer(handler)
			defer server.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			ak := "fake-access-key"
			if strings.HasPrefix(path, "waf/") {
				ak = "fake-mock-ak"
			}
			d := executor.Device{ID: path, PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true, "zone_id": "zone-41", "project_id": "fake-project", "policy_id": "fake-policy"}, Secret: map[string]any{"ak": ak, "sk": "fake-r19-sk"}}
			for _, dataset := range p.Datasets {
				result, err := e.Invoke(context.Background(), d, dataset.Operation, nil)
				require.NoError(t, err, "official mock must accept SDK-HMAC-SHA256 for %s", dataset.ID)
				require.NotEmpty(t, result.Items)
			}
			for _, result := range pkgtest.Run(context.Background(), p, "").Cases {
				require.Equal(t, "PASS", result.Status, "%s: %s", result.Name, result.Message)
			}
		})
	}
}
