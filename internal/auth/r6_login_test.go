package auth

import (
	"context"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
)

func TestR6DefaultAccountLockNeedsTenFailures(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	// Password verification behavior is already covered with real Argon2 elsewhere.
	// This checks the lock state transition deterministically without ten hashes.
	f.s.verifyPassword = func(string, string) bool { return false }
	for attempt := 1; attempt <= 10; attempt++ {
		_, err := f.s.Login(context.Background(), "admin", "fake-wrong-password")
		require.EqualError(t, err, Unauthenticated().Error())
		var user model.User
		require.NoError(t, f.db.First(&user).Error)
		require.EqualValues(t, attempt, user.FailedAttempts)
		if attempt < 10 {
			require.Nil(t, user.LockedUntil, "default lock must not activate before ten failures")
		} else {
			require.NotNil(t, user.LockedUntil)
			require.Equal(t, f.now.Add(15*time.Minute), *user.LockedUntil)
		}
	}
}
