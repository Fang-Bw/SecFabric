package executor

import (
	"context"
	"encoding/base64"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestR21ReviewBasicSessionWireRedaction(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"echo": r.Header.Get("Authorization")})
	}))
	defer s.Close()
	a := sessionAuth()
	a.Session.SkipIf = "config.auth_mode == 'basic'"
	a.Session.Apply.Cookies = nil
	a.Session.Apply.Headers = map[string]any{"Authorization": "${'Basic ' + base64Encode(config.username + ':' + secret.password)}"}
	a.Session.ReloginWhen = "false"
	d := testDevice(testPackage(a), s.URL)
	d.Config["auth_mode"] = "basic"
	e := engine()
	defer e.Close()
	r, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	wire := base64.StdEncoding.EncodeToString([]byte("fake-user:fake-password"))
	require.NotContains(t, r.Data.(map[string]any)["echo"], wire, "reversible Basic credential must not escape result redaction")
}
func TestR21ReviewBasicLegacyWireRedaction(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"echo": r.Header.Get("Authorization")})
	}))
	defer s.Close()
	a := pkgspec.Auth{Type: "basic", Basic: pkgspec.BasicAuth{Username: "${config.username}", Password: "${secret.password}"}}
	d := testDevice(testPackage(a), s.URL)
	e := engine()
	defer e.Close()
	r, err := e.Invoke(context.Background(), d, "test.read", nil)
	require.NoError(t, err)
	wire := base64.StdEncoding.EncodeToString([]byte("fake-user:fake-password"))
	require.NotContains(t, r.Data.(map[string]any)["echo"], wire)
}
