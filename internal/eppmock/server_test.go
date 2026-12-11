package eppmock

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestEPPMockTokenSignEncryptionAndEndpoints(t *testing.T) {
	now := time.Date(2026, 10, 2, 10, 0, 0, 0, time.UTC)
	srv := New(Config{
		AppName:   "test-app",
		AppKey:    "fake-key-01",
		AppSecret: "fake-secret-for-unit-test-1234567890",
		IV:        "a1q86422V5",
		TokenTTL:  30 * time.Minute,
		Now:       func() time.Time { return now },
	})

	callGet := func(target string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}
	callPost := func(target string, form url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// 1. 错误签名应被拒绝。
	badRec := callGet("/openapi/statistics/gettoken?app_key=fake-key-01&app_name=test-app&nonce=abc&stime=100&sign=wrong")
	var badBody map[string]any
	require.NoError(t, json.NewDecoder(badRec.Body).Decode(&badBody))
	require.Equal(t, float64(1), badBody["errno"])

	// 2. 正确 MD5 签名签发 accessToken。
	nonce := "6260b6db435fdb0f583b61c94a9ea76f"
	stime := "1759399200"
	sum := md5.Sum([]byte("fake-key-01" + nonce + "fake-secret-for-unit-test-1234567890" + stime))
	sign := hex.EncodeToString(sum[:])

	tokRec := callGet("/openapi/statistics/gettoken?app_key=fake-key-01&app_name=test-app&nonce=" + nonce + "&stime=" + stime + "&sign=" + sign)
	var tokBody struct {
		Errno int `json:"errno"`
		Data  struct {
			AccessToken string `json:"accessToken"`
			ExpiresIn   int    `json:"expiresIn"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(tokRec.Body).Decode(&tokBody))
	require.Equal(t, 0, tokBody.Errno)
	require.NotEmpty(t, tokBody.Data.AccessToken)
	require.Equal(t, 1800, tokBody.Data.ExpiresIn)

	// 3. 调用业务 POST 接口返回 Base64("tviR" + AES-256-CBC) 密文。
	pcRec := callPost("/openapi/statistics/pcinfolist", url.Values{"token": {tokBody.Data.AccessToken}, "page_index": {"0"}, "page_size": {"2"}})
	var pcBody struct {
		Errno int    `json:"errno"`
		Data  string `json:"data"`
	}
	require.NoError(t, json.NewDecoder(pcRec.Body).Decode(&pcBody))
	require.Equal(t, 0, pcBody.Errno)
	require.True(t, strings.HasPrefix(pcBody.Data, "dHYlR"), "ciphertext envelope must carry 4-byte tviR prefix")

	// 4. 模拟令牌过期后返回标准 token expired 错误。
	srv.ExpireAllTokens()
	expRec := callPost("/openapi/statistics/upgradelogclient", url.Values{"token": {tokBody.Data.AccessToken}})
	var expBody map[string]any
	require.NoError(t, json.NewDecoder(expRec.Body).Decode(&expBody))
	require.Equal(t, float64(1), expBody["errno"])
	require.Contains(t, expBody["errmsg"], "token expired")
}
