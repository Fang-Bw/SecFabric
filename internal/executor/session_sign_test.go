package executor

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionSignsExactRequestAndRefreshedAuthentication(t *testing.T) {
	logins, calls := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			logins++
			writeJSON(w, map[string]any{"code": 0, "token": "fake-session-" + strconv.Itoa(logins)})
			return
		}
		calls++
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		token := "fake-session-" + strconv.Itoa(logins)
		sum := sha256.Sum256([]byte(token + string(body)))
		if !assert.Equal(t, hex.EncodeToString(sum[:]), r.Header.Get("X-Sign")) {
			w.WriteHeader(403)
			writeJSON(w, map[string]any{"code": 403})
			return
		}
		assert.Equal(t, token, r.Header.Get("X-Session"))
		if calls == 1 {
			w.WriteHeader(401)
		}
		writeJSON(w, map[string]any{"code": 0})
	}))
	defer server.Close()
	a := sessionAuth()
	require.NoError(t, json.Unmarshal([]byte(`{"headers":{"X-Session":"${auth.token}"},"sign":{"vars":{"payload":"auth.token + request.bodyText"},"headers":{"X-Sign":"${sha256Hex(vars.payload)}"}}}`), &a.Session.Apply))
	p := testPackage(a)
	p.Operations[0].Request.Method = "POST"
	p.Operations[0].Request.Body = map[string]any{"value": "<&中文>"}
	e := engine()
	defer e.Close()
	_, err := e.Invoke(context.Background(), testDevice(p, server.URL), "test.read", nil)
	require.NoError(t, err)
	require.Equal(t, 2, logins)
	require.Equal(t, 2, calls)
}
