package auth

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
)

func assertCode(t *testing.T, err error, code string) {
	t.Helper()
	var safe *Error
	require.ErrorAs(t, err, &safe)
	require.Equal(t, code, safe.Code)
}
func TestConcurrentBootstrapAndTrustedCreateAdmin(t *testing.T) {
	f := setup(t)
	var wg sync.WaitGroup
	created := make(chan bool, 4)
	errors := make(chan error, 4)
	var mu sync.Mutex
	outputs := []string{}
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := f.s.Bootstrap(context.Background(), "", func(password string) { mu.Lock(); defer mu.Unlock(); outputs = append(outputs, password) })
			created <- ok
			errors <- err
		}()
	}
	wg.Wait()
	close(created)
	close(errors)
	for err := range errors {
		require.NoError(t, err)
	}
	count := 0
	for ok := range created {
		if ok {
			count++
		}
	}
	require.Equal(t, 1, count)
	require.Len(t, outputs, 1)
	user, password, err := f.s.CreateAdmin(context.Background(), "cli-admin", "")
	require.NoError(t, err)
	require.True(t, user.MustChangePassword)
	require.Len(t, password, 43)
	login, err := f.s.Login(context.Background(), "cli-admin", password)
	require.NoError(t, err)
	principal, err := f.s.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	require.Len(t, principal.Permissions, 21)
	_, _, err = f.s.CreateAdmin(context.Background(), "cli-admin", "")
	assertCode(t, err, "SF_CONFLICT")
}
func TestSessionMetadataLogoutAndCrossUserIsolation(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	request := WithRequestInfo(context.Background(), RequestInfo{IP: "192.0.2.8", UserAgent: "fake-browser", RequestID: "fake-request"})
	login, err := f.s.Login(request, "admin", fakePassword)
	require.NoError(t, err)
	p, err := f.s.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(request, p)
	require.NoError(t, f.s.ChangePassword(ctx, fakePassword, "fake-changed"))
	sessions, err := f.s.Sessions(ctx)
	require.NoError(t, err)
	require.Len(t, sessions, 1)
	require.Equal(t, "192.0.2.8", sessions[0].IP)
	require.Equal(t, "fake-browser", sessions[0].UserAgent)
	require.True(t, sessions[0].Current)
	_, _, err = f.s.CreateAdmin(context.Background(), "second", fakePassword)
	require.NoError(t, err)
	other, err := f.s.Login(context.Background(), "second", fakePassword)
	require.NoError(t, err)
	assertCode(t, f.s.RevokeSession(ctx, other.SessionID), "SF_NOT_FOUND")
	require.NoError(t, f.s.Logout(ctx))
	_, err = f.s.AuthenticateSession(context.Background(), login.SessionToken)
	assertCode(t, err, "SF_UNAUTHENTICATED")
	_, err = f.s.Current(ctx)
	assertCode(t, err, "SF_UNAUTHENTICATED")
	var events []model.AuditLog
	require.NoError(t, f.db.Find(&events).Error)
	data, err := json.Marshal(events)
	require.NoError(t, err)
	require.NotContains(t, string(data), fakePassword)
	require.NotContains(t, string(data), login.SessionToken)
	require.Contains(t, string(data), "auth.logout")
	require.Contains(t, string(data), "fake-request")
}
func TestConfigDefaultsAndExplicitLockIdleAbsoluteDurations(t *testing.T) {
	f := setup(t)
	f.s = New(f.db, Config{SessionIdleTimeout: time.Minute, SessionAbsoluteTimeout: 3 * time.Minute, LoginMaxFailures: 2, LoginLockDuration: 2 * time.Minute}, func() time.Time { return f.now })
	f.bootstrap(t)
	for i := 0; i < 2; i++ {
		_, err := f.s.Login(context.Background(), "admin", "fake-wrong")
		assertCode(t, err, "SF_UNAUTHENTICATED")
	}
	f.now = f.now.Add(time.Minute)
	_, err := f.s.Login(context.Background(), "admin", fakePassword)
	assertCode(t, err, "SF_UNAUTHENTICATED")
	f.now = f.now.Add(time.Minute)
	_, login := f.login(t)
	require.Equal(t, f.now.Add(3*time.Minute), login.ExpiresAt)
	f.now = f.now.Add(time.Minute)
	_, err = f.s.AuthenticateSession(context.Background(), login.SessionToken)
	assertCode(t, err, "SF_UNAUTHENTICATED")
}
func TestCredentialOperationsRollBackWhenAuditFails(t *testing.T) {
	f := setup(t)
	ctx := f.ready(t)
	token, err := f.s.CreateToken(ctx, CreateTokenInput{Name: "kept", Scopes: []string{rbac.DeviceRead}})
	require.NoError(t, err)
	require.NoError(t, f.db.Exec("CREATE TRIGGER fail_audit BEFORE INSERT ON sf_audit_log BEGIN SELECT RAISE(ABORT, 'fake-audit-private'); END").Error)
	created, err := f.s.CreateToken(ctx, CreateTokenInput{Name: "rollback"})
	assertCode(t, err, "SF_INTERNAL")
	require.Empty(t, created.Secret)
	assertCode(t, f.s.RevokeToken(ctx, token.Token.ID, false), "SF_INTERNAL")
	_, err = f.s.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	assertCode(t, f.s.ChangePassword(ctx, "fake-changed-password", "fake-new-passphrase"), "SF_INTERNAL")
	var user model.User
	require.NoError(t, f.db.First(&user).Error)
	require.True(t, CheckPassword(user.PasswordHash, "fake-changed-password"))
	assertCode(t, f.s.Logout(ctx), "SF_INTERNAL")
	_, err = f.s.Current(ctx)
	require.NoError(t, err)
	p, _ := rbac.PrincipalFromContext(ctx)
	assertCode(t, f.s.RevokeSession(ctx, p.SessionID), "SF_INTERNAL")
	_, err = f.s.Current(ctx)
	require.NoError(t, err)
}
func TestAuthenticationBackendFailureIsNotInvalidCredential(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	_, login := f.login(t)
	pool, err := f.db.DB()
	require.NoError(t, err)
	require.NoError(t, pool.Close())
	_, err = f.s.AuthenticateSession(context.Background(), login.SessionToken)
	assertCode(t, err, "SF_INTERNAL")
	require.NotContains(t, err.Error(), "closed")
	_, err = f.s.Login(context.Background(), "admin", fakePassword)
	assertCode(t, err, "SF_INTERNAL")
}
func TestTokenPasswordChangeRevokesCallingTokenAndAllSessions(t *testing.T) {
	f := setup(t)
	ctx := f.ready(t)
	token, err := f.s.CreateToken(ctx, CreateTokenInput{Name: "password-flow"})
	require.NoError(t, err)
	p, err := f.s.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	require.NoError(t, f.s.ChangePassword(rbac.WithPrincipal(context.Background(), p), "fake-changed-password", "fake-new-password"))
	_, err = f.s.AuthenticateToken(context.Background(), token.Secret)
	assertCode(t, err, "SF_UNAUTHENTICATED")
	_, err = f.s.Current(ctx)
	assertCode(t, err, "SF_UNAUTHENTICATED")
}
