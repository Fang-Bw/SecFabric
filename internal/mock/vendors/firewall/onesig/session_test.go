package onesig

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOneSIGHealthSessionAuthentication(t *testing.T) {
	handler := New(42, "fake-session-password")
	call := func(method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		for _, cookie := range cookies {
			request.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	require.Equal(t, 200, call("GET", "/v3/captcha", "").Code)
	require.Equal(t, 401, call("GET", "/v3/basic/version", "").Code)
	require.Equal(t, 401, call("POST", "/v3/login", `{"username":"demo","password":"fake-wrong-password"}`).Code)
	login := call("POST", "/v3/login", `{"username":"demo","password":"fake-session-password"}`)
	require.Equal(t, 200, login.Code)
	cookies := login.Result().Cookies()
	require.NotEmpty(t, cookies)
	require.NotContains(t, login.Header().Get("Set-Cookie"), "fake-session-password")
	require.Equal(t, 200, call("GET", "/v3/basic/version", "", cookies...).Code)
	// Session cookies must never authorize the signed write API.
	require.Equal(t, 401, call("POST", "/v3/blacklist/inbound", `{}`, cookies...).Code)
	require.Equal(t, 200, call("POST", "/v3/logout", `{}`, cookies...).Code)
	require.Equal(t, 401, call("GET", "/v3/basic/version", "", cookies...).Code)
}

func TestOneSIGHealthEncryptedLogin(t *testing.T) {
	handler := New(42, "fake-encrypted-password")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/v3/pubkey", nil))
	require.Equal(t, 200, response.Code)
	var envelope struct{ Data struct{ Pubkey string } }
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &envelope))
	block, _ := pem.Decode([]byte(envelope.Data.Pubkey))
	require.NotNil(t, block)
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	require.NoError(t, err)
	for _, password := range []string{"fake-wrong-password", "fake-encrypted-password"} {
		encrypted, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, key.(*rsa.PublicKey), []byte(password), nil)
		require.NoError(t, err)
		body, err := json.Marshal(map[string]string{"username": "demo", "password": base64.StdEncoding.EncodeToString(encrypted)})
		require.NoError(t, err)
		response = httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest("POST", "/v3/login", strings.NewReader(string(body))))
		expected := 401
		if password == "fake-encrypted-password" {
			expected = 200
		}
		require.Equal(t, expected, response.Code)
	}
}
