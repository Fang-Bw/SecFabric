package auth

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPasswordPHCAndCheck(t *testing.T) {
	hash, err := HashPassword("fake-test-password-123")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=3,p=2$"))
	require.True(t, CheckPassword(hash, "fake-test-password-123"))
	require.False(t, CheckPassword(hash, "fake-wrong-password"))
	second, err := HashPassword("fake-test-password-123")
	require.NoError(t, err)
	require.NotEqual(t, hash, second)
	for _, bad := range []string{"", "plain", strings.Replace(hash, "65536", "4294967295", 1), strings.Replace(hash, "v=19", "v=9", 1), hash + "$extra"} {
		require.False(t, CheckPassword(bad, "fake-test-password-123"))
	}
	_, err = HashPassword("")
	require.Error(t, err)
	_, err = HashPassword(strings.Repeat("a", 1025))
	require.Error(t, err)
}
