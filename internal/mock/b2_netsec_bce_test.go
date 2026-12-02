package mock_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/mock"
	"github.com/stretchr/testify/require"
)

func TestB2BCEStandardGoldenSignature(t *testing.T) {
	// Literal expected digests computed independently with Python hashlib/hmac.
	for _, tc := range []struct {
		name, signature string
		status          int
	}{
		{"hex-text-key", "bf5b236a4a1b05e2213b930ec55bcee1bc6ae132a18b5a4c77937a6522146fa9", 200},
		{"raw-key-rejected", "c80dd28065be232cdc51ac45180cfd71847914b8d79096a9811772716865571a", 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, err := mock.New("waf/baiduwaf-waf-web-template", mock.Options{Credential: "fake-b2-bce-secret"})
			require.NoError(t, err)
			r := httptest.NewRequest("POST", "http://b2.test/v1/waf/webTemplate/list", strings.NewReader(`{"pageNo":1,"pageSize":10}`))
			r.Header.Set("Content-Type", "application/json;charset=utf-8")
			r.Header.Set("x-bce-date", "2026-10-08T00:00:00Z")
			r.Header.Set("Authorization", "bce-auth-v1/fake-b2-access-id/2026-10-08T00:00:00Z/1800/content-type;host;x-bce-date/"+tc.signature)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			require.Equal(t, tc.status, w.Code)
		})
	}
}

func TestB2BCEExecutorUsesHexTextDerivedKey(t *testing.T) {
	e, d := b2Device(t, "waf/baiduwaf-waf-web-template")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		date := r.Header.Get("x-bce-date")
		prefix := "bce-auth-v1/fake-id/" + date + "/1800"
		mac := func(key, text string) string {
			h := hmac.New(sha256.New, []byte(key))
			_, _ = h.Write([]byte(text))
			return hex.EncodeToString(h.Sum(nil))
		}
		esc := func(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
		canonical := r.Method + "\n" + r.URL.EscapedPath() + "\n" + strings.ReplaceAll(r.URL.RawQuery, "+", "%20") + "\ncontent-type:" + esc(r.Header.Get("Content-Type")) + "\nhost:" + esc(r.Host) + "\nx-bce-date:" + esc(date)
		want := prefix + "/content-type;host;x-bce-date/" + mac(mac("fake-b2-test-secret", prefix), canonical)
		if r.Header.Get("Authorization") != want {
			http.Error(w, "invalid standard BCE signature", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"success":true,"result":{"result":[],"totalCount":0}}`)
	}))
	defer srv.Close()
	d.Config["base_url"] = srv.URL
	_, err := e.Invoke(context.Background(), d, d.PackageRef.Probe.Operation, d.PackageRef.Probe.Input)
	require.NoError(t, err)
}
