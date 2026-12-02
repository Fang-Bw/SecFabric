package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionCredentialsRedactedFromDataAndErrors(t *testing.T) {
	for _, mode := range []string{"data", "error", "relogin-data", "relogin-error"} {
		t.Run(mode, func(t *testing.T) { checkSessionRedaction(t, mode) })
	}
}

func TestStructuredResultRedactionPreservesShortSecretSubstrings(t *testing.T) {
	for _, tc := range []struct {
		name                string
		data, items         any
		wantData, wantItems any
		redacted            bool
	}{
		{"short-substring", map[string]any{"ip": "10.1.1.1", "name": "prefixabcde", "unicode": "prefix密码"}, []any{}, map[string]any{"ip": "10.1.1.1", "name": "prefixabcde", "unicode": "prefix密码"}, []any{}, false},
		{"exact-data", map[string]any{"password": "1", "nested": []any{"abcde", "密码"}}, []any{}, map[string]any{"password": "***", "nested": []any{"***", "***"}}, []any{}, true},
		{"long-substring", "beforeabcdefafter", []any{}, "before***after", []any{}, true},
		{"items-only", "safe", []any{"1", map[string]any{"value": "prefixabcdef"}}, "safe", []any{"***", map[string]any{"value": "prefix***"}}, true},
		{"empty-secret", "", []any{"safe", nil}, "", []any{"safe", nil}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkStructuredRedaction(t, tc.data, tc.items, tc.wantData, tc.wantItems, tc.redacted)
		})
	}
}

func checkStructuredRedaction(t *testing.T, data, items, wantData, wantItems any, redacted bool) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"data": data, "items": items})
	}))
	defer server.Close()
	p := testPackage(pkgspec.Auth{Type: "none"})
	p.Operations[0].Response = pkgspec.Response{Data: "resp.body.data", Items: "resp.body.items"}
	d := testDevice(p, server.URL)
	d.Secret = map[string]any{"one": "1", "five": "abcde", "six": "abcdef", "unicode": "密码", "empty": ""}
	e := engine()
	defer e.Close()
	result, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	require.Equal(t, wantData, result.Data)
	require.Equal(t, wantItems, result.Items)
	raw, err := json.Marshal(result)
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(raw, &fields))
	require.Equal(t, redacted, fields["redacted"])
}

func TestErrorRedactionStillMasksShortSubstrings(t *testing.T) {
	secrets := map[string]any{"password": "1", "nested": []any{"abcde"}}
	err := redactError(failure("SF_UPSTREAM_ERROR", "address 10.1.1.1", map[string]any{"message": "prefixabcdesuffix", "nested": []any{"1"}}), secrets)
	var safe *Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, "address ***0.***.***.***", safe.Message)
	require.Equal(t, map[string]any{"message": "prefix***suffix", "nested": []any{"***"}}, safe.Details)
}

func checkSessionRedaction(t *testing.T, mode string) {
	t.Helper()
	var logins atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			writeSessionCredentials(w, logins.Add(1))
			return
		}
		if (mode == "relogin-data" || mode == "relogin-error") && r.Header.Get("X-Session") == "session-old-credential" {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]any{"code": 401})
			return
		}
		if mode == "error" || mode == "relogin-error" {
			w.WriteHeader(http.StatusBadRequest)
		}
		writeJSON(w, map[string]any{"message": "echo session-old-credential session-new-credential session-nested-credential fake-password"})
	}))
	defer server.Close()
	p := testPackage(sessionAuth())
	p.Connector.Auth.Session.Login.Extract["nested"] = "resp.body.nested"
	p.Operations[0].Response.Error = map[string]string{"message": "resp.body.message"}
	e := engine()
	defer e.Close()
	d := testDevice(p, server.URL)
	for i := 0; i < 2; i++ {
		result, err := e.Invoke(context.Background(), d, "test.read", nil)
		// The second call uses the cached session. Only credentials used by
		// this invocation belong to its redaction set.
		want := expectedSessionEcho(mode, i)
		if mode == "error" || mode == "relogin-error" {
			var upstream *Error
			require.ErrorAs(t, err, &upstream)
			require.Equal(t, want, upstream.Details["message"])
			continue
		}
		require.NoError(t, err)
		require.Equal(t, map[string]any{"message": want}, result.Data)
	}
	require.Equal(t, "fake-password", d.Secret["password"])
}

func writeSessionCredentials(w http.ResponseWriter, login int32) {
	token := "session-old-credential"
	if login > 1 {
		token = "session-new-credential"
	}
	writeJSON(w, map[string]any{"code": 0, "token": token, "nested": map[string]any{"keys": []any{"session-nested-credential"}}})
}

func expectedSessionEcho(mode string, invocation int) string {
	if mode != "relogin-data" && mode != "relogin-error" {
		return "echo *** session-new-credential *** ***"
	}
	if invocation == 0 {
		return "echo *** *** *** ***"
	}
	return "echo session-old-credential *** *** ***"
}

func TestNormalizedHeaderSecretRemainsRedactedFromEchoAndError(t *testing.T) {
	checkNormalizedHeaderSecret(t, "X-Key", " \tfake-padded-secret\t ", "fake-padded-secret")
}

func TestNormalizedCookieSecretRemainsRedactedFromEchoAndError(t *testing.T) {
	checkNormalizedHeaderSecret(t, "Cookie", "first=fake-a;  second=fake-b; ", "first=fake-a; second=fake-b")
}

func checkNormalizedHeaderSecret(t *testing.T, header, secret, wire string) {
	t.Helper()
	for _, errorResponse := range []bool{false, true} {
		t.Run(fmt.Sprint(errorResponse), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, wire, r.Header.Get(header))
				if errorResponse {
					w.WriteHeader(http.StatusBadRequest)
				}
				writeJSON(w, map[string]any{"message": "echo " + r.Header.Get(header)})
			}))
			defer server.Close()
			p := testPackage(pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "header", Name: header, Value: "${secret.token}"}})
			p.Operations[0].Response.Error = map[string]string{"message": "resp.body.message"}
			d := testDevice(p, server.URL)
			d.Secret["token"] = secret
			e := engine()
			defer e.Close()
			result, err := e.Invoke(context.Background(), d, "test.read", nil)
			if errorResponse {
				var safe *Error
				require.ErrorAs(t, err, &safe)
				require.Equal(t, "echo ***", safe.Details["message"])
				return
			}
			require.NoError(t, err)
			require.Equal(t, map[string]any{"message": "echo ***"}, result.Data)
			require.True(t, result.Redacted)
		})
	}
}
