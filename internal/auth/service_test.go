package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/audit"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const fakePassword = "fake-test-password-123"

type fixture struct {
	s   *Service
	db  *gorm.DB
	now time.Time
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db, err := dal.Open(dal.Config{DSN: filepath.Join(t.TempDir(), "test.db")})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	f := &fixture{db: db, now: time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)}
	f.s = New(db, Config{}, func() time.Time { return f.now })
	return f
}
func (f *fixture) bootstrap(t *testing.T) {
	t.Helper()
	created, err := f.s.Bootstrap(context.Background(), fakePassword, nil)
	require.NoError(t, err)
	require.True(t, created)
}
func (f *fixture) login(t *testing.T) (context.Context, LoginResult) {
	t.Helper()
	result, err := f.s.Login(context.Background(), "admin", fakePassword)
	require.NoError(t, err)
	p, err := f.s.AuthenticateSession(context.Background(), result.SessionToken)
	require.NoError(t, err)
	return rbac.WithPrincipal(context.Background(), p), result
}
func TestBootstrapIdempotenceAndOneTimeOutput(t *testing.T) {
	f := setup(t)
	var emitted []string
	created, err := f.s.Bootstrap(context.Background(), "", func(p string) { emitted = append(emitted, p) })
	require.NoError(t, err)
	require.True(t, created)
	require.Len(t, emitted, 1)
	require.GreaterOrEqual(t, len(emitted[0]), 32)
	var user model.User
	require.NoError(t, f.db.First(&user).Error)
	require.True(t, user.MustChangePassword)
	require.True(t, CheckPassword(user.PasswordHash, emitted[0]))
	require.NotEqual(t, user.PasswordHash, emitted[0])
	created, err = f.s.Bootstrap(context.Background(), "", func(p string) { emitted = append(emitted, p) })
	require.NoError(t, err)
	require.False(t, created)
	require.Len(t, emitted, 1)
	var roles int64
	require.NoError(t, f.db.Model(&model.Role{}).Count(&roles).Error)
	require.EqualValues(t, 5, roles)
	var binding model.RoleBinding
	require.NoError(t, f.db.First(&binding).Error)
	require.Equal(t, user.ID, binding.UserID)
	var events []model.AuditLog
	require.NoError(t, f.db.Find(&events).Error)
	data, _ := json.Marshal(events)
	require.NotContains(t, string(data), emitted[0])
	require.NotContains(t, string(data), user.PasswordHash)
}
func TestBootstrapNonEmptyDoesNotCreateAdmin(t *testing.T) {
	f := setup(t)
	require.NoError(t, f.db.Create(&model.User{Username: "existing", PasswordHash: "fake-unused"}).Error)
	created, err := f.s.Bootstrap(context.Background(), fakePassword, nil)
	require.NoError(t, err)
	require.False(t, created)
	var n int64
	require.NoError(t, f.db.Model(&model.User{}).Count(&n).Error)
	require.EqualValues(t, 1, n)
}
func TestLoginLockCountersUnlockAndGenericErrors(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	_, unknown := f.s.Login(context.Background(), "missing", fakePassword)
	require.Error(t, unknown)
	for i := 1; i <= 10; i++ {
		_, err := f.s.Login(context.Background(), "admin", "fake-wrong")
		require.EqualError(t, err, unknown.Error())
	}
	var user model.User
	require.NoError(t, f.db.First(&user).Error)
	require.EqualValues(t, 10, user.FailedAttempts)
	require.Equal(t, f.now.Add(15*time.Minute), *user.LockedUntil)
	_, err := f.s.Login(context.Background(), "admin", fakePassword)
	require.EqualError(t, err, unknown.Error())
	f.now = f.now.Add(15 * time.Minute)
	ctx, _ := f.login(t)
	me, err := f.s.Current(ctx)
	require.NoError(t, err)
	require.True(t, me.User.MustChangePassword)
	require.Len(t, me.Permissions, 21)
	require.True(t, me.Scope.All)
	user = model.User{}
	require.NoError(t, f.db.First(&user).Error)
	require.Zero(t, user.FailedAttempts)
	require.Nil(t, user.LockedUntil)
	var locked int64
	require.NoError(t, f.db.Model(&model.AuditLog{}).Where("action = ?", "auth.lock").Count(&locked).Error)
	require.EqualValues(t, 1, locked)
	result, err := audit.New(f.db).Verify(context.Background())
	require.NoError(t, err)
	require.True(t, result.OK)
}
func TestSessionHashExpiryRevocationAndPasswordChange(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	ctx, first := f.login(t)
	_, second := f.login(t)
	raw, err := json.Marshal(first)
	require.NoError(t, err)
	require.NotContains(t, string(raw), first.SessionToken)
	digest := sha256.Sum256([]byte(first.SessionToken))
	var saved model.Session
	require.NoError(t, f.db.First(&saved, first.SessionID).Error)
	require.Equal(t, hex.EncodeToString(digest[:]), saved.TokenHash)
	require.Len(t, first.SessionToken, 43)
	require.Error(t, f.s.ChangePassword(ctx, "fake-wrong", "fake-new-password"))
	require.NoError(t, f.s.ChangePassword(ctx, fakePassword, "fake-new-password"))
	p, err := f.s.AuthenticateSession(context.Background(), first.SessionToken)
	require.NoError(t, err)
	require.False(t, p.MustChangePassword)
	_, err = f.s.AuthenticateSession(context.Background(), second.SessionToken)
	require.Error(t, err)
	sessions, err := f.s.Sessions(ctx)
	require.NoError(t, err)
	require.Len(t, sessions, 2)
	data, _ := json.Marshal(sessions)
	require.NotContains(t, string(data), saved.TokenHash)
	require.NotContains(t, string(data), "tokenHash")
	require.NoError(t, f.s.RevokeSession(ctx, first.SessionID))
	_, err = f.s.AuthenticateSession(context.Background(), first.SessionToken)
	require.Error(t, err)
}
func TestSessionIdleBoundary(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	_, login := f.login(t)
	f.now = f.now.Add(2 * time.Hour)
	_, err := f.s.AuthenticateSession(context.Background(), login.SessionToken)
	require.Error(t, err)
}
func TestSessionAbsoluteBoundaryDespiteActivity(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	_, login := f.login(t)
	for i := 0; i < 11; i++ {
		f.now = f.now.Add(time.Hour)
		_, err := f.s.AuthenticateSession(context.Background(), login.SessionToken)
		require.NoError(t, err)
	}
	f.now = f.now.Add(time.Hour)
	_, err := f.s.AuthenticateSession(context.Background(), login.SessionToken)
	require.Error(t, err)
}
func TestConcurrentLoginFailuresDoNotLoseCounters(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := f.s.Login(context.Background(), "admin", "fake-wrong")
			require.Error(t, err)
		}()
	}
	wg.Wait()
	var user model.User
	require.NoError(t, f.db.First(&user).Error)
	require.EqualValues(t, 10, user.FailedAttempts)
	require.NotNil(t, user.LockedUntil)
}
func TestAuditFailureRollsBackBootstrapAndLogin(t *testing.T) {
	f := setup(t)
	require.NoError(t, f.db.Exec("CREATE TRIGGER fail_audit BEFORE INSERT ON sf_audit_log BEGIN SELECT RAISE(ABORT, 'fake-audit-failure'); END").Error)
	_, err := f.s.Bootstrap(context.Background(), fakePassword, nil)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "fake-audit-failure")
	var count int64
	require.NoError(t, f.db.Model(&model.User{}).Count(&count).Error)
	require.Zero(t, count)
	require.NoError(t, f.db.Exec("DROP TRIGGER fail_audit").Error)
	f.bootstrap(t)
	require.NoError(t, f.db.Exec("CREATE TRIGGER fail_audit BEFORE INSERT ON sf_audit_log BEGIN SELECT RAISE(ABORT, 'fake-audit-failure'); END").Error)
	_, err = f.s.Login(context.Background(), "admin", "fake-wrong")
	require.Error(t, err)
	var user model.User
	require.NoError(t, f.db.First(&user).Error)
	require.Zero(t, user.FailedAttempts)
}
