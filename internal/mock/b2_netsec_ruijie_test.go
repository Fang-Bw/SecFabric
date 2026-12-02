package mock_test

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ruijie "github.com/JimWen/secfabric/internal/mock/vendors/firewall/ruijie/behavior-firewall-v2-3-2-t0"
	"github.com/stretchr/testify/require"
)

func TestB2RuijieResponseCodePrecedence(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		success bool
	}{
		{"created", 201, `{"code":0}`, true},
		{"primary-wins", 200, `{"code":0,"status":1}`, true},
		{"non-code-status", 200, `{"code":0,"status":"enabled"}`, true},
		{"null-primary", 200, `{"code":null,"errcode":0}`, true},
		{"errcode", 200, `{"errcode":"0","errno":1}`, true},
		{"errno", 200, `{"errno":0,"status":1}`, true},
		{"status", 200, `{"status":0}`, true},
		{"empty-code", 200, `{"code":"","errcode":1}`, true},
		{"absent", 200, `{}`, true},
		{"business-failure", 200, `{"code":7,"errcode":0}`, false},
		{"fractional-failure", 200, `{"code":0.5}`, false},
		{"nonnumeric-fails-closed", 200, `{"code":"invalid"}`, false},
		{"alias-failure", 200, `{"code":null,"errno":9}`, false},
		{"http-failure", 500, `{"code":0}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, d := b2Device(t, "firewall/ruijie-behavior-firewall-v2-3-2-t0")
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			t.Cleanup(s.Close)
			d.Config["base_url"] = s.URL
			d.Config["app_id"] = "fake-b2-app-id"
			d.Secret["signing_secret"] = "fake-b2-test-secret"
			_, err := e.Invoke(context.Background(), d, "list.safe_policies", map[string]any{"payload": map[string]any{}})
			if tc.success {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestB2RuijieMockRejectsUnobservedOptions(t *testing.T) {
	for _, opt := range []string{"insertwhitepolicy", "editsecurityprotectpolicy", "deleteallurlwhitepolicy"} {
		t.Run(opt, func(t *testing.T) {
			body, stamp := `{"name":"fake-policy"}`, "1700000000"
			r := httptest.NewRequest(http.MethodPost, "/api.php/inter/Inter?opt="+opt, strings.NewReader(body))
			mac := hmac.New(md5.New, []byte("fake-b2-test-secret"))
			_, _ = mac.Write([]byte(body + stamp))
			r.Header.Set("HY_BZ_API_TIMESTAMP", stamp)
			r.Header.Set("HY_BZ_API_APP_ID", "fake-b2-app-id")
			r.Header.Set("HY_BZ_API_SIGNATURE", hex.EncodeToString(mac.Sum(nil)))
			w := httptest.NewRecorder()
			ruijie.New(1, "fake-b2-test-secret").ServeHTTP(w, r)
			require.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}
