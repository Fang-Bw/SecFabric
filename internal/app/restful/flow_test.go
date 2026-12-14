package restful

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
)

const bootstrapPassword = "test-only-bootstrap-password"
const changedPassword = "test-only-changed-password"

type fixture struct {
	t      *testing.T
	app    *Application
	server *httptest.Server
	client *http.Client
}

func newFixture(t *testing.T, configure ...func(*Config)) *fixture {
	t.Helper()
	db, err := dal.Open(dal.Config{DataDir: t.TempDir()})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = pool.Close() })
	_, err = auth.New(db, auth.Config{}, nil).Bootstrap(context.Background(), bootstrapPassword, nil)
	require.NoError(t, err)
	c := DefaultConfig()
	c.DataDir = t.TempDir()
	c.Security.CookieSecure = false
	for _, modify := range configure {
		modify(&c)
	}
	app, err := New(c, db)
	require.NoError(t, err)
	t.Cleanup(app.Close)
	server := httptest.NewServer(app.Handler)
	t.Cleanup(server.Close)
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	return &fixture{t, app, server, &http.Client{Jar: jar}}
}
func (f *fixture) request(method, path, body string, status int, headers ...string) (map[string]any, *http.Response) {
	f.t.Helper()
	req, err := http.NewRequest(method, f.server.URL+path, strings.NewReader(body))
	require.NoError(f.t, err)
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := f.client.Do(req)
	require.NoError(f.t, err)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(f.t, err)
	require.Equal(f.t, status, resp.StatusCode, "%s %s: %s", method, path, raw)
	require.NotEmpty(f.t, resp.Header.Get("X-Request-ID"))
	require.Equal(f.t, "nosniff", resp.Header.Get("X-Content-Type-Options"))
	var result map[string]any
	require.NoError(f.t, json.Unmarshal(raw, &result), string(raw))
	if status >= 400 {
		require.Equal(f.t, resp.Header.Get("X-Request-ID"), result["requestId"])
		require.IsType(f.t, map[string]any{}, result["details"])
	}
	return result, resp
}
func (f *fixture) loginAndChange() {
	f.request("POST", "/api/v1/auth/login", `{"username":"admin","password":"`+bootstrapPassword+`"}`, 200)
	f.request("POST", "/api/v1/auth/change-password", `{"currentPassword":"`+bootstrapPassword+`","newPassword":"`+changedPassword+`"}`, 200)
}
func idPath(v any) string { return fmt.Sprintf("%.0f", v) }
func TestGeneratedRoutesAllDeclareAuthorization(t *testing.T) {
	f := newFixture(t)
	require.Len(t, f.app.Server.Routes(), 120)
	for _, route := range f.app.Server.Routes() {
		_, ok := rbac.RoutePolicyFor(route.Method, route.Path)
		require.True(t, ok, "%s %s", route.Method, route.Path)
	}
	_, ok := rbac.RoutePolicyFor("GET", "/api/v1/undeclared")
	require.False(t, ok)
}
func TestHTTPIdentityAdministrationFlow(t *testing.T) {
	f := newFixture(t)
	denied, _ := f.request("GET", "/api/v1/users", "", 401)
	require.Equal(t, "SF_UNAUTHENTICATED", denied["code"])
	login, resp := f.request("POST", "/api/v1/auth/login", `{"username":"admin","password":"`+bootstrapPassword+`"}`, 200)
	require.NotContains(t, login, "sessionToken")
	require.Len(t, resp.Cookies(), 1)
	cookie := resp.Cookies()[0]
	require.Equal(t, "sf_session", cookie.Name)
	require.True(t, cookie.HttpOnly)
	require.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
	require.Equal(t, "/", cookie.Path)
	me, _ := f.request("GET", "/api/v1/auth/me", "", 200)
	require.True(t, me["user"].(map[string]any)["mustChangePassword"].(bool))
	forced, _ := f.request("GET", "/api/v1/users", "", 403)
	require.Equal(t, "SF_PASSWORD_CHANGE_REQUIRED", forced["code"])
	f.request("POST", "/api/v1/auth/change-password", `{"currentPassword":"`+bootstrapPassword+`","newPassword":"`+changedPassword+`"}`, 200)
	f.request("GET", "/api/v1/auth/sessions", "", 200)
	roles, _ := f.request("GET", "/api/v1/roles", "", 200)
	require.Len(t, roles["items"], 5)
	permissions, _ := f.request("GET", "/api/v1/permissions", "", 200)
	require.Len(t, permissions["items"], 21)
	created, _ := f.request("POST", "/api/v1/users", `{"username":"test-reader","displayName":"Reader"}`, 200)
	userID := idPath(created["user"].(map[string]any)["id"])
	require.NotEmpty(t, created["temporaryPassword"])
	f.request("GET", "/api/v1/users/"+userID, "", 200)
	updated, _ := f.request("PATCH", "/api/v1/users/"+userID, `{"displayName":"Updated","email":"test@example.invalid"}`, 200)
	require.Equal(t, "Updated", updated["displayName"])
	page, _ := f.request("GET", "/api/v1/users?page=1&pageSize=1&keyword=Updated", "", 200)
	require.Equal(t, float64(1), page["total"])
	role, _ := f.request("POST", "/api/v1/roles", `{"name":"custom-reader","permissions":["device:read"]}`, 200)
	roleID := idPath(role["id"])
	f.request("PATCH", "/api/v1/roles/"+roleID, `{"displayName":"Reader role","permissions":["device:read","audit:read"]}`, 200)
	binding, _ := f.request("POST", "/api/v1/users/"+userID+"/bindings", `{"roleId":`+roleID+`,"scope":{"labels":{"zone":["boundary"]}}}`, 200)
	bindings, _ := f.request("GET", "/api/v1/users/"+userID+"/bindings", "", 200)
	require.Len(t, bindings["items"], 1)
	f.request("DELETE", "/api/v1/bindings/"+idPath(binding["id"]), "", 200)
	f.request("DELETE", "/api/v1/roles/"+roleID, "", 200)
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"test-token","scopes":["device:read"],"selector":{"labels":{"zone":["boundary"]}}}`, 200)
	secret := token["secret"].(string)
	require.True(t, strings.HasPrefix(secret, "sfp_"))
	tokenID := idPath(token["token"].(map[string]any)["id"])
	own, _ := f.request("GET", "/api/v1/auth/tokens", "", 200)
	encoded, _ := json.Marshal(own)
	require.NotContains(t, string(encoded), secret)
	f.request("GET", "/api/v1/tokens", "", 200)
	tokenMe, _ := f.request("GET", "/api/v1/auth/me", "", 200, "Authorization", "Bearer "+secret)
	require.Equal(t, []any{"device:read"}, tokenMe["permissions"])
	forbidden, _ := f.request("GET", "/api/v1/users", "", 403, "Authorization", "Bearer "+secret)
	require.Equal(t, "SF_FORBIDDEN", forbidden["code"])
	f.request("DELETE", "/api/v1/tokens/"+tokenID, "", 200)
	f.request("GET", "/api/v1/auth/me", "", 401, "Authorization", "Bearer "+secret)
	f.request("POST", "/api/v1/users/"+userID+"/reset-password", "", 200)
	f.request("DELETE", "/api/v1/users/"+userID, "", 200)
	audit, _ := f.request("GET", "/api/v1/audit?page=1&pageSize=200&action=user.create&resourceId="+userID, "", 200)
	require.Equal(t, float64(1), audit["total"])
	verification, _ := f.request("GET", "/api/v1/audit/verify", "", 200)
	require.Equal(t, true, verification["ok"])
	_, resp = f.request("POST", "/api/v1/auth/logout", "{}", 200)
	require.Equal(t, -1, resp.Cookies()[0].MaxAge)
	f.request("GET", "/api/v1/auth/me", "", 401)
}
func TestHTTPStrictBoundariesAndSafeErrors(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	badBodies := []string{`{"username":"secret.fake","password":"do-not-echo",`, `{"username":"x","Username":"y","password":"do-not-echo"}`, `{"username":"x","username":"y","password":"do-not-echo"}`, `{"username":"x","password":"do-not-echo","extra":true}`, `null`, `{} {}`}
	for _, body := range badBodies {
		result, _ := f.request("POST", "/api/v1/users", body, 400)
		b, _ := json.Marshal(result)
		require.NotContains(t, string(b), "do-not-echo")
	}
	for _, raw := range []string{`{"labels":{"zone":["x"]},"LABELS":null}`, `{"labels":{"zone":["x"]},"labels":null}`, `{"labels":{"zone":["x"],"zone":[]}}`, `{"unknown":[]}`, `{"labels":{"zone":null}}`} {
		f.request("POST", "/api/v1/users/1/bindings", `{"roleId":1,"scope":`+raw+`}`, 400)
		f.request("POST", "/api/v1/auth/tokens", `{"name":"test","scopes":[],"selector":`+raw+`}`, 400)
	}
	for _, path := range []string{"/api/v1/users?page=abc", "/api/v1/users?page=0", "/api/v1/users?page=-1", "/api/v1/users?page=1&page=2", "/api/v1/users?pageSize=201", "/api/v1/users?bogus=x", "/api/v1/audit?from=bad", "/api/v1/audit?actorId=bad", "/api/v1/users/no-id"} {
		f.request("GET", path, "", 400)
	}
	f.request("GET", "/api/v1/auth/me", "", 401, "Authorization", "Bearer bad")
	f.request("GET", "/api/v1/auth/me", "", 401, "Authorization", "Basic bad")
	media, _ := f.request("POST", "/api/v1/auth/logout", "{}", 415, "Content-Type", "text/plain")
	require.Equal(t, "SF_UNSUPPORTED_MEDIA_TYPE", media["code"])
	_, resp := f.request("GET", "/api/v1/auth/me", "", 200, "X-Request-ID", "test-request-123")
	require.Equal(t, "test-request-123", resp.Header.Get("X-Request-ID"))
	f.request("GET", "/api/v1/missing", "", 404)
	f.request("PUT", "/api/v1/auth/me", "{}", 405)
	f.request("POST", "/api/v1/users", string(bytes.Repeat([]byte("a"), 65537)), 413)
}

func TestHTTPPathIDsCannotBeOverwritten(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	for _, key := range []string{"ID", "id"} {
		f.request("PATCH", "/api/v1/users/1", `{"`+key+`":2,"displayName":"must-not-change"}`, 400)
	}
	for _, key := range []string{"UserID", "userId"} {
		f.request("POST", "/api/v1/users/1/bindings", `{"`+key+`":2,"roleId":1}`, 400)
	}
	me, _ := f.request("GET", "/api/v1/auth/me", "", 200)
	require.NotEqual(t, "must-not-change", me["user"].(map[string]any)["displayName"])
}
func TestHTTPRateLimitsClientAndChangePasswordAccount(t *testing.T) {
	f := newFixture(t)
	for i := 0; i < 11; i++ {
		status := 400
		if i == 10 {
			status = 429
		}
		body, resp := f.request("POST", "/api/v1/auth/login", "{}", status, "X-Forwarded-For", fmt.Sprintf("192.0.2.%d", i))
		if status == 429 {
			require.Equal(t, "SF_RATE_LIMITED", body["code"])
			require.NotEmpty(t, resp.Header.Get("Retry-After"))
		}
	}
	f = newFixture(t)
	_, resp := f.request("POST", "/api/v1/auth/login", `{"username":"admin","password":"`+bootstrapPassword+`"}`, 200)
	for i := 0; i < 6; i++ {
		req := httptest.NewRequest("POST", "/api/v1/auth/change-password", strings.NewReader("{}"))
		req.RemoteAddr = fmt.Sprintf("192.0.2.%d:1234", i)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(resp.Cookies()[0])
		rec := httptest.NewRecorder()
		f.app.Handler.ServeHTTP(rec, req)
		status := 400
		if i == 5 {
			status = 429
		}
		require.Equal(t, status, rec.Code, rec.Body.String())
	}
}
func TestHTTPHealthSessionRevocationAndSecureCookie(t *testing.T) {
	f := newFixture(t)
	f.request("GET", "/healthz", "", 200)
	f.request("GET", "/readyz", "", 200)
	f.loginAndChange()
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"own-revoke","scopes":[]}`, 200)
	f.request("DELETE", "/api/v1/auth/tokens/"+idPath(token["token"].(map[string]any)["id"]), "", 200)
	sessions, _ := f.request("GET", "/api/v1/auth/sessions", "", 200)
	session := sessions["items"].([]any)[0].(map[string]any)
	f.request("DELETE", "/api/v1/auth/sessions/"+idPath(session["id"]), "", 200)
	f.request("GET", "/api/v1/auth/me", "", 401)
	db, err := dal.Open(dal.Config{DataDir: t.TempDir()})
	require.NoError(t, err)
	pool, _ := db.DB()
	defer pool.Close()
	_, err = auth.New(db, auth.Config{}, nil).Bootstrap(context.Background(), bootstrapPassword, nil)
	require.NoError(t, err)
	c := DefaultConfig()
	c.DataDir = t.TempDir()
	app, err := New(c, db)
	require.NoError(t, err)
	r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"username":"admin","password":"`+bootstrapPassword+`"}`))
	r.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.Handler.ServeHTTP(rec, r)
	require.Equal(t, 200, rec.Code)
	require.True(t, rec.Result().Cookies()[0].Secure)
	require.NoError(t, pool.Close())
	rec = httptest.NewRecorder()
	app.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/readyz", nil))
	require.Equal(t, 503, rec.Code)
	require.Contains(t, rec.Body.String(), "SF_UNAVAILABLE")
	require.NotContains(t, rec.Body.String(), "sql")
}
