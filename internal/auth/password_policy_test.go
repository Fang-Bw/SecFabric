package auth

import (
	"context"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestR7PasswordPolicyWrites(t *testing.T) {
	for _, password := range []string{"x", "fake-ADMIN-password", strings.Repeat("x", 1025)} {
		t.Run(password[:1], func(t *testing.T) {
			f := setup(t)
			_, err := f.s.Bootstrap(context.Background(), password, nil)
			var policy *Error
			require.ErrorAs(t, err, &policy)
			require.Equal(t, "SF_PASSWORD_POLICY", policy.Code)
			require.NotEmpty(t, policy.Details["rules"])
		})
	}
	f := setup(t)
	f.bootstrap(t)
	ctx, _ := f.login(t)
	require.Error(t, f.s.ChangePassword(ctx, fakePassword, "1"))
	require.NoError(t, f.s.ChangePassword(ctx, fakePassword, "fake-updated-passphrase"))
}

func TestR7PolicyDatasetAndConfig(t *testing.T) {
	f := setup(t)
	require.Len(t, f.s.PasswordPolicy().CommonPasswords, 1000)
	require.Equal(t, 12, f.s.PasswordPolicy().MinLength)
	f.s.config.PasswordMinLength = 8
	for _, password := range f.s.PasswordPolicy().CommonPasswords {
		require.Error(t, f.s.ValidatePassword("unrelated-user", password))
	}
	require.NoError(t, f.s.ValidatePassword("someone", "fake-good-long-password"))
	f.s.config.PasswordMinLength = 2
	require.Equal(t, 8, f.s.PasswordPolicy().MinLength)
	f.s.config.PasswordMinLength = 1024
	generated, err := f.s.NewPassword("a")
	require.NoError(t, err)
	require.NoError(t, f.s.ValidatePassword("a", generated))
}
