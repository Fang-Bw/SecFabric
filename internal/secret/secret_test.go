package secret_test

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/secret"
	"github.com/stretchr/testify/require"
)

func TestEncryptionRoundTripAndTamperBoundaries(t *testing.T) {
	k, err := secret.New(bytes.Repeat([]byte{1}, 32))
	require.NoError(t, err)
	plain := []byte(`{"password":"fake-password-only"}`)
	a, err := k.Seal(plain, "device:1")
	require.NoError(t, err)
	b, err := k.Seal(plain, "device:1")
	require.NoError(t, err)
	require.NotEqual(t, a, b)
	require.NotContains(t, string(a), "fake-password-only")
	got, err := k.Open(a, "device:1")
	require.NoError(t, err)
	require.Equal(t, plain, got)
	_, err = k.Open(a, "device:2")
	require.Error(t, err)
	a[len(a)-1] ^= 1
	_, err = k.Open(a, "device:1")
	require.Error(t, err)
	other, err := secret.New(bytes.Repeat([]byte{2}, 32))
	require.NoError(t, err)
	_, err = other.Open(b, "device:1")
	require.Error(t, err)
	for _, bad := range [][]byte{nil, []byte("v2:unknown"), b[:8]} {
		_, err = k.Open(bad, "device:1")
		require.Error(t, err)
	}
	_, err = secret.New([]byte("fake-short"))
	require.Error(t, err)
}
func TestMasterKeySourcesPermissionsAndInvalidKeys(t *testing.T) {
	t.Setenv("SF_MASTER_KEY", "")
	t.Setenv("SF_MASTER_KEY_FILE", "")
	dir := t.TempDir()
	warnings := []string{}
	k, err := secret.Load(dir, func(s string) { warnings = append(warnings, s) })
	require.NoError(t, err)
	require.Len(t, warnings, 1)
	info, err := os.Stat(filepath.Join(dir, "master.key"))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0600), info.Mode().Perm())
	again, err := secret.Load(dir, nil)
	require.NoError(t, err)
	require.Equal(t, k.ID(), again.ID())
	external := filepath.Join(t.TempDir(), "external.key")
	require.NoError(t, os.WriteFile(external, []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32))), 0600))
	t.Setenv("SF_MASTER_KEY_FILE", external)
	fileKey, err := secret.Load(dir, nil)
	require.NoError(t, err)
	require.NotEqual(t, k.ID(), fileKey.ID())
	t.Setenv("SF_MASTER_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{4}, 32)))
	envKey, err := secret.Load(dir, nil)
	require.NoError(t, err)
	require.NotEqual(t, fileKey.ID(), envKey.ID())
	t.Setenv("SF_MASTER_KEY", "fake-invalid-key")
	_, err = secret.Load(dir, nil)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "fake-invalid-key")
	t.Setenv("SF_MASTER_KEY", "")
	require.NoError(t, os.Chmod(external, 0644))
	_, err = secret.Load(dir, nil)
	require.Error(t, err)
}
func TestResolveEnvironmentWithoutMutationOrValuesInErrors(t *testing.T) {
	t.Setenv("SF_DEVICE_SECRET_TEST_FAKE_CREDENTIAL", "fake-resolved-credential")
	source := map[string]any{"password": "env:SF_DEVICE_SECRET_TEST_FAKE_CREDENTIAL", "nested": map[string]any{"value": "literal-fake"}}
	got, err := secret.Resolve(source)
	require.NoError(t, err)
	require.Equal(t, "fake-resolved-credential", got["password"])
	require.Equal(t, "env:SF_DEVICE_SECRET_TEST_FAKE_CREDENTIAL", source["password"])
	_, err = secret.Resolve(map[string]any{"password": "env:SF_DEVICE_SECRET_TEST_UNSET_R3_CREDENTIAL"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "SF_SECRET_UNRESOLVED")
	require.NotContains(t, err.Error(), "fake-resolved-credential")
	_, err = secret.Resolve(map[string]any{"password": "env:"})
	require.Error(t, err)
}

func TestResolveDeniesPlatformAndUnrelatedEnvironmentReferences(t *testing.T) {
	for _, name := range []string{"SF_MASTER_KEY", "SF_MASTER_KEY_FILE", "SF_META_DSN", "SF_BOOTSTRAP_ADMIN_PASSWORD", "HOME", "AWS_SECRET_ACCESS_KEY"} {
		t.Run(name, func(t *testing.T) {
			if name != "HOME" {
				t.Setenv(name, "fake-platform-secret")
			}
			_, err := secret.Resolve(map[string]any{"nested": map[string]any{"password": "env:" + name}})
			require.Error(t, err)
			require.Contains(t, err.Error(), "SF_SECRET_REF_DENIED")
			require.NotContains(t, err.Error(), name)
			require.NotContains(t, err.Error(), "fake-platform-secret")
		})
	}
}

func TestCustomEnvironmentPrefixNeverAuthorizesPlatformSecrets(t *testing.T) {
	for _, item := range []struct{ prefix, name string }{
		{"SF_EGRESS", "SF_EGRESS_PROXY"}, {"SF_MASTER_", "SF_MASTER_KEY"}, {"SF_MASTER_", "SF_MASTER_KEY_FILE"}, {"SF_MASTER_", "SF_MASTER_KEY_BACKUP"},
		{"SF_META_", "SF_META_DSN"}, {"SF_BOOTSTRAP_", "SF_BOOTSTRAP_ADMIN_PASSWORD"}, {"ACME_DEVICE_", "SF_DEVICE_SECRET_PASSWORD"},
	} {
		t.Run(item.name, func(t *testing.T) {
			policy, err := secret.NewEnvPolicy(item.prefix)
			require.NoError(t, err)
			t.Setenv(item.name, "fake-platform-secret")
			input := map[string]any{"nested": map[string]any{"password": "env:" + item.name}}
			require.ErrorIs(t, policy.Validate(input), secret.ErrReferenceDenied)
			_, err = policy.Resolve(input)
			require.ErrorIs(t, err, secret.ErrReferenceDenied)
		})
	}
	policy, err := secret.NewEnvPolicy("ACME_DEVICE_")
	require.NoError(t, err)
	t.Setenv("ACME_DEVICE_TEST_PASSWORD", "fake-allowed-password")
	resolved, err := policy.Resolve(map[string]any{"password": "env:ACME_DEVICE_TEST_PASSWORD"})
	require.NoError(t, err)
	require.Equal(t, "fake-allowed-password", resolved["password"])
	// An unset allowed reference can be stored; only execution requires its value.
	require.NoError(t, policy.Validate(map[string]any{"password": "env:ACME_DEVICE_TEST_MISSING"}))
	_, err = policy.Resolve(map[string]any{"password": "env:ACME_DEVICE_TEST_MISSING"})
	require.ErrorIs(t, err, secret.ErrUnresolved)
}
