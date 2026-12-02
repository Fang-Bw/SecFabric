package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
)

func entranceIdentity(t *testing.T) (*auth.Service, context.Context, string) {
	t.Helper()
	db, err := dal.Open(dal.Config{DataDir: t.TempDir()})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	service := auth.New(db, auth.Config{}, nil)
	_, err = service.Bootstrap(context.Background(), "fake-entrance-password", nil)
	require.NoError(t, err)
	session, err := service.Login(context.Background(), "admin", "fake-entrance-password")
	require.NoError(t, err)
	principal, err := service.AuthenticateSession(context.Background(), session.SessionToken)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), principal)
	require.NoError(t, service.ChangePassword(ctx, "fake-entrance-password", "fake-entrance-changed"))
	return service, ctx, session.SessionToken
}

func TestR6OAPIRejectsSessionAuthentication(t *testing.T) {
	service, _, session := entranceIdentity(t)
	guard := New(service)
	r := httptest.NewRequest("GET", "/oapi/v1/devices", nil)
	r.AddCookie(&http.Cookie{Name: "sf_session", Value: session})
	_, err := guard.authenticate(r, "/oapi/v1/devices")
	require.EqualError(t, err, auth.Unauthenticated().Error())
	r.URL.Path = "/api/v1/devices"
	principal, err := guard.authenticate(r, "/api/v1/devices")
	require.NoError(t, err)
	require.Equal(t, rbac.KindSession, principal.Kind)
}

func TestR6OAPITokenLimitIsGlobalAndRetryAfterAccurate(t *testing.T) {
	service, ctx, session := entranceIdentity(t)
	token, err := service.CreateToken(ctx, auth.CreateTokenInput{Name: "fake-first", Scopes: []string{rbac.DeviceRead, rbac.AuditRead}})
	require.NoError(t, err)
	other, err := service.CreateToken(ctx, auth.CreateTokenInput{Name: "fake-second", Scopes: []string{rbac.DeviceRead}})
	require.NoError(t, err)
	guard, err := NewConfigured(service, nil, 2)
	require.NoError(t, err)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	guard.oapi.now = func() time.Time { return now }
	var seen *rbac.Principal
	request := func(path, credential string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		if credential != "" {
			r.Header.Set("Authorization", "Bearer "+credential)
		}
		// A bearer token remains authoritative when a browser also carries a cookie.
		r.AddCookie(&http.Cookie{Name: "sf_session", Value: session})
		w := httptest.NewRecorder()
		guard.Base(guard.ForRoute("GET", path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seen, _ = rbac.PrincipalFromContext(r.Context())
			w.WriteHeader(204)
		}))).ServeHTTP(w, r)
		return w
	}
	require.Equal(t, 401, request("/oapi/v1/devices", "").Code)
	require.Equal(t, 204, request("/oapi/v1/devices", token.Secret).Code)
	require.Equal(t, rbac.KindToken, seen.Kind)
	require.Equal(t, 204, request("/oapi/v1/audit", token.Secret).Code)
	denied := request("/oapi/v1/devices", token.Secret)
	require.Equal(t, 429, denied.Code)
	require.Equal(t, "30", denied.Header().Get("Retry-After"))
	require.Contains(t, denied.Body.String(), `"code":"SF_RATE_LIMITED"`)
	require.Equal(t, 204, request("/oapi/v1/devices", other.Secret).Code, "tokens have independent limits")
	require.Equal(t, 204, request("/api/v1/devices", token.Secret).Code, "OAPI throttle does not consume console requests")
	require.Equal(t, 204, request("/oapi/v1/openapi.json", "").Code, "public schema needs no credential or token quota")
	now = now.Add(29*time.Second + 100*time.Millisecond)
	require.Equal(t, "1", request("/oapi/v1/audit", token.Secret).Header().Get("Retry-After"))
	now = now.Add(900 * time.Millisecond)
	require.Equal(t, 204, request("/oapi/v1/audit", token.Secret).Code, "rejections cannot reserve future quota")
	require.Equal(t, 403, request("/oapi/v1/audit", other.Secret).Code, "scope checks remain active")
}

func TestR6OAPIDefaultRateAndInvalidConfiguration(t *testing.T) {
	require.Equal(t, 600, New(nil).oapi.burst)
	for _, value := range []int{0, -1, 1000001} {
		_, err := NewConfigured(nil, nil, value)
		require.Error(t, err)
	}
	_, err := NewConfigured(nil, []string{"invalid"}, 600)
	require.Error(t, err)
}
