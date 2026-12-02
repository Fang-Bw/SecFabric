package flocks

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestOneSIGCaptchaUsesUpstreamFalsyFlags(t *testing.T) {
	_, publicKey := generateOneSIGTestKeyPair(t)
	for _, version := range []string{"20260321", "20250710"} {
		t.Run(version, func(t *testing.T) {
			p := convertedAuthPackage(t, "onesig_v2_5_3_D"+version)
			cases := []struct {
				name, body string
				allowed    bool
			}{
				{"missing-data", `{"responseCode":0}`, true},
				{"missing-flags", `{"responseCode":0,"data":{}}`, true},
				{"null-flags", `{"responseCode":0,"data":{"enableCaptcha":null,"enableTotp":null}}`, true},
				{"zero-flags", `{"responseCode":0,"data":{"enableCaptcha":0,"enableTotp":0.0}}`, true},
				{"false-flags", `{"responseCode":0,"data":{"enableCaptcha":false,"enableTotp":false}}`, true},
				{"empty-values", `{"responseCode":0,"data":{"enableCaptcha":"","enableTotp":[]}}`, true},
				{"empty-map", `{"responseCode":0,"data":{"enableCaptcha":{}}}`, true},
				{"non-map-envelope", `[]`, true},
				{"captcha-required", `{"responseCode":0,"data":{"enableCaptcha":true}}`, false},
				{"checksum-required", `{"responseCode":0,"data":{"enableTotp":true}}`, false},
				{"numeric-checksum-required", `{"responseCode":0,"data":{"enableTotp":1}}`, false},
				{"nonempty-string-is-truthy", `{"responseCode":0,"data":{"enableCaptcha":"false"}}`, false},
				{"malformed-null-data", `{"responseCode":0,"data":null}`, false},
				{"malformed-list-data", `{"responseCode":0,"data":[]}`, false},
			}
			for _, test := range cases {
				t.Run(test.name, func(t *testing.T) {
					checkOneSIGCaptcha(t, p, publicKey, test.body, test.allowed)
				})
			}
		})
	}
}

func checkOneSIGCaptcha(t *testing.T, p *pkgspec.Package, publicKey, body string, allowed bool) {
	t.Helper()
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v3/captcha":
			fmt.Fprint(w, body)
		case "/v3/pubkey":
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"pubkey": publicKey}})
		case "/v3/login":
			w.Header().Set("Set-Cookie", "SID=fake-captcha-session; Path=/")
			fmt.Fprint(w, `{"responseCode":0}`)
		case "/v3/account":
			fmt.Fprint(w, `{"responseCode":0,"data":{}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	device := executor.Device{ID: t.Name(), PackageRef: p,
		Config: map[string]any{"base_url": server.URL, "api_prefix": "", "username": "fake-user", "oaep_hash": "sha256", "tls_verify": true},
		Secret: map[string]any{"password": "fake-captcha-password"}}
	operation := authOperation(t, p, "GET", "/v3/account")
	_, err := authExecutor(t).Invoke(context.Background(), device, operation, nil)
	if !allowed {
		require.ErrorContains(t, err, "SF_UPSTREAM_AUTH")
		require.Equal(t, []string{"/v3/captcha"}, calls, "interactive or malformed challenge responses must stop before login")
		return
	}
	require.NoError(t, err)
	require.Contains(t, calls, "/v3/login")
	require.Equal(t, "/v3/account", calls[len(calls)-1])
}
