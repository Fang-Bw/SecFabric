package auth

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
)

func TestOversizedLoginUsesAccountIndependentFailure(t *testing.T) {
	cases := []struct {
		name, username, status string
		locked                 bool
	}{
		{"known", "admin", "active", false},
		{"unknown", "fake-unknown-user", "active", false},
		{"locked", "admin", "active", true},
		{"disabled", "admin", "disabled", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) { checkOversizedLoginFailure(t, testCase.username, testCase.status, testCase.locked) })
	}
}

func checkOversizedLoginFailure(t *testing.T, username, status string, locked bool) {
	t.Helper()
	f := setup(t)
	f.bootstrap(t)
	var lockedUntil *time.Time
	if locked {
		value := f.now.Add(time.Minute)
		lockedUntil = &value
	}
	require.NoError(t, f.db.Model(&model.User{}).Where("username = ?", "admin").Updates(map[string]any{"failed_attempts": 3, "status": status, "locked_until": lockedUntil}).Error)
	var before model.User
	require.NoError(t, f.db.First(&before).Error)
	password := "fake-oversized-password-" + strings.Repeat("x", 1025)
	request := WithRequestInfo(context.Background(), RequestInfo{IP: "192.0.2.10", RequestID: "fake-oversized-request"})
	result, err := f.s.Login(request, username, password)
	assertCode(t, err, "SF_UNAUTHENTICATED")
	require.EqualError(t, err, "Authentication failed")
	require.Empty(t, result.SessionToken)
	var after model.User
	require.NoError(t, f.db.First(&after).Error)
	require.Equal(t, before, after, "impossible password lengths must not mutate account-specific counters or state")
	var sessions int64
	require.NoError(t, f.db.Model(&model.Session{}).Count(&sessions).Error)
	require.Zero(t, sessions)
	var events []model.AuditLog
	require.NoError(t, f.db.Where("action = ?", "auth.login").Find(&events).Error)
	require.Len(t, events, 1)
	event := events[0]
	require.Equal(t, "system", event.ActorKind)
	require.Zero(t, event.ActorID)
	require.Empty(t, event.ActorName)
	require.Empty(t, event.ResourceID)
	require.Equal(t, "failure", event.Result)
	require.Equal(t, "192.0.2.10", event.IP)
	require.Equal(t, "fake-oversized-request", event.RequestID)
	encoded, err := json.Marshal(event)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), password)
	require.NotContains(t, string(encoded), username)
}

func TestOversizedLoginDoesNotReadAccountState(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	// A genuine failed account query would return SF_INTERNAL. The malformed
	// credential path must still be able to append its anonymous failure event.
	require.NoError(t, f.db.Exec("ALTER TABLE sf_user RENAME TO fake_unavailable_user").Error)
	for _, username := range []string{"admin", "fake-unknown-user"} {
		_, err := f.s.Login(context.Background(), username, strings.Repeat("x", 1024*1024))
		assertCode(t, err, "SF_UNAUTHENTICATED")
	}
	var failures int64
	require.NoError(t, f.db.Model(&model.AuditLog{}).Where("action = ? AND result = ?", "auth.login", "failure").Count(&failures).Error)
	require.EqualValues(t, 2, failures)
}

func TestOversizedLoginAuditFailureRemainsSafeInfrastructureError(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	require.NoError(t, f.db.Exec("CREATE TRIGGER fail_audit BEFORE INSERT ON sf_audit_log BEGIN SELECT RAISE(ABORT, 'fake-private-audit-error'); END").Error)
	_, err := f.s.Login(context.Background(), "admin", strings.Repeat("x", 1025))
	assertCode(t, err, "SF_INTERNAL")
	require.NotContains(t, err.Error(), "fake-private-audit-error")
	var user model.User
	require.NoError(t, f.db.First(&user).Error)
	require.Zero(t, user.FailedAttempts)
}

func TestLoginAcceptsPasswordAtLengthLimit(t *testing.T) {
	f := setup(t)
	password := strings.Repeat("x", 1024)
	_, err := f.s.Bootstrap(context.Background(), password, nil)
	require.NoError(t, err)
	login, err := f.s.Login(context.Background(), "admin", password)
	require.NoError(t, err)
	require.NotEmpty(t, login.SessionToken)
}
