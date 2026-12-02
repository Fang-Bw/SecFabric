package flocks

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertedSessionArrayBusinessResponses(t *testing.T) {
	_, publicKey := generateOneSIGTestKeyPair(t)
	for _, name := range []string{"360_fw_v5_5", "360_waf_v5_5", "onesig_v2_5_3_D20250710", "onesig_v2_5_3_D20260321"} {
		t.Run(name, func(t *testing.T) {
			p := convertedAuthPackage(t, name)
			var logins, operations int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if serveReviewAuthentication(w, r, p, publicKey, &logins) {
					return
				}
				operations++
				fmt.Fprint(w, `[{"name":"array-result"}]`)
			}))
			defer server.Close()
			device := sessionAuthDevice(p, server.URL)
			device.Config["username"] = "fake-user"
			engine := authExecutor(t)
			for i := 0; i < 2; i++ {
				result, err := engine.Invoke(context.Background(), device, p.Probe.Operation, p.Probe.Input)
				require.NoError(t, err)
				require.Equal(t, []any{map[string]any{"name": "array-result"}}, result.Data)
			}
			require.Equal(t, 1, logins)
			require.Equal(t, 2, operations)
		})
	}
}

func serveReviewAuthentication(w http.ResponseWriter, r *http.Request, p *pkgspec.Package, publicKey string, logins *int) bool {
	switch r.URL.Path {
	case "/v3/captcha":
		fmt.Fprint(w, `{"responseCode":0,"data":{}}`)
		return true
	case "/v3/pubkey":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"pubkey": publicKey}})
		return true
	}
	if r.Method != p.Connector.Auth.Session.Login.Method || r.URL.Path != p.Connector.Auth.Session.Login.Path {
		return false
	}
	*logins++
	switch {
	case strings.HasPrefix(p.Metadata.Name, "360-fw"):
		fmt.Fprint(w, `{"result":true,"authorization":"fake-review-token"}`)
	case strings.HasPrefix(p.Metadata.Name, "360-waf"):
		fmt.Fprint(w, `{"success":true,"result":[{"token":"fake-review-token","fromrootvsys":1,"role":"admin","vsysId":0}]}`)
	default:
		w.Header().Set("Set-Cookie", "SID=fake-review-token; Path=/")
		fmt.Fprint(w, `{"responseCode":0}`)
	}
	return true
}

func TestFWAuthorizationScalarRenderingAndRejection(t *testing.T) {
	p := convertedAuthPackage(t, "360_fw_v5_5")
	for _, test := range []struct {
		name, token, wire string
	}{
		{"boolean-true", `true`, "True"},
		{"string", `"fake-authorized-token"`, "fake-authorized-token"},
		{"number", `123`, "123"},
		{"boolean-false", `false`, ""},
		{"zero", `0`, ""},
		{"empty-string", `""`, ""},
		{"null", `null`, ""},
		{"object", `{"token":"fake-nested"}`, ""},
		{"list", `["fake-nested"]`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			operations := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/login" {
					fmt.Fprintf(w, `{"result":true,"authorization":%s}`, test.token)
					return
				}
				operations++
				assert.Equal(t, test.wire, r.Header.Get("Authorization"))
				fmt.Fprint(w, `{"accepted":true}`)
			}))
			defer server.Close()
			_, err := authExecutor(t).Invoke(context.Background(), sessionAuthDevice(p, server.URL), p.Probe.Operation, p.Probe.Input)
			if test.wire == "" {
				require.ErrorContains(t, err, "SF_UPSTREAM_AUTH")
				require.Zero(t, operations, "invalid authorization must be rejected before device operation")
				return
			}
			require.NoError(t, err)
			require.Equal(t, 1, operations)
		})
	}
}
