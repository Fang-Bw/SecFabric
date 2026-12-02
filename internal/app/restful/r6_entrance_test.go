package restful

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
)

func entranceLogin(t *testing.T, f *fixture, peer, forwarded, password string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"username":"admin","password":"`+password+`"}`))
	r.RemoteAddr = peer
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Forwarded-For", forwarded)
	w := httptest.NewRecorder()
	f.app.Handler.ServeHTTP(w, r)
	return w
}

func TestR6HTTPTrustedProxyAuditSessionAndLoginAvailability(t *testing.T) {
	f := newFixture(t, func(c *Config) { c.Security.TrustedProxies = []string{"10.0.0.0/8"} })
	for range 5 {
		w := entranceLogin(t, f, "10.0.0.1:42", "192.0.2.9, 10.1.1.1", "fake-wrong-password")
		require.Equal(t, 401, w.Code, w.Body.String())
	}
	denied := entranceLogin(t, f, "10.0.0.1:42", "192.0.2.9, 10.1.1.1", "fake-wrong-password")
	require.Equal(t, 429, denied.Code)
	require.NotEmpty(t, denied.Header().Get("Retry-After"))
	var before model.User
	require.NoError(t, f.app.Services.DB.First(&before).Error)
	require.EqualValues(t, 5, before.FailedAttempts)
	require.Nil(t, before.LockedUntil)
	success := entranceLogin(t, f, "10.0.0.1:42", "203.0.113.7, 10.1.1.1", bootstrapPassword)
	require.Equal(t, 200, success.Code, success.Body.String())
	var session model.Session
	require.NoError(t, f.app.Services.DB.First(&session).Error)
	require.Equal(t, "203.0.113.7", session.IP)
	var events []model.AuditLog
	require.NoError(t, f.app.Services.DB.Where("action = ?", "auth.login").Order("id ASC").Find(&events).Error)
	require.Len(t, events, 6, "rate limited attempts do not reach password verification")
	for _, event := range events[:5] {
		require.Equal(t, "192.0.2.9", event.IP)
	}
	require.Equal(t, "203.0.113.7", events[5].IP)
	require.Equal(t, success.Header().Get("X-Request-ID"), events[5].RequestID)
	require.Equal(t, "success", events[5].Result)
}

func TestR6HTTPMultipleIPsStillLockAccount(t *testing.T) {
	f := newFixture(t)
	var lockAttemptStarted time.Time
	for attempt := 0; attempt < 10; attempt++ {
		if attempt == 9 {
			lockAttemptStarted = time.Now()
		}
		peer := fmt.Sprintf("192.0.2.%d:42", 1+attempt/5)
		w := entranceLogin(t, f, peer, "203.0.113.99", "fake-wrong-password")
		require.Equal(t, 401, w.Code, w.Body.String())
		require.Contains(t, w.Body.String(), `"message":"Authentication failed"`)
	}
	lockAttemptFinished := time.Now()
	var user model.User
	require.NoError(t, f.app.Services.DB.First(&user).Error)
	require.EqualValues(t, 10, user.FailedAttempts)
	require.NotNil(t, user.LockedUntil)
	require.False(t, user.LockedUntil.Before(lockAttemptStarted.Add(15*time.Minute)))
	require.False(t, user.LockedUntil.After(lockAttemptFinished.Add(15*time.Minute)))
	denied := entranceLogin(t, f, "192.0.2.3:42", "203.0.113.99", bootstrapPassword)
	require.Equal(t, 401, denied.Code)
	require.Contains(t, denied.Body.String(), `"message":"Authentication failed"`)
	var event model.AuditLog
	require.NoError(t, f.app.Services.DB.Where("action = ?", "auth.lock").First(&event).Error)
	require.Equal(t, "192.0.2.2", event.IP, "untrusted forwarded source cannot change audit identity")
}
