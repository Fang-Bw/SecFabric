package restful

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestConfigDefaultsEnvironmentAndValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("Name: secfabric-test\nPort: 8080\nDataDir: /test-data\nMetadata:\n  Dialect: sqlite\nSecurity:\n  CookieSecure: true\n"), 0600))
	t.Setenv("SF_META_DSN", "file:test-env.db")
	c, err := LoadConfig(path)
	require.NoError(t, err)
	require.Equal(t, "file:test-env.db", c.Metadata.DSN)
	require.Equal(t, "/test-data", c.DataDir)
	require.Equal(t, 2*time.Hour, c.Security.SessionIdleTimeout)
	require.True(t, c.Security.CookieSecure)
	require.NoError(t, os.WriteFile(path, []byte("Name: test\nPort: 8080\nSecurity:\n  SessionIdleTimeout: -1s\n"), 0600))
	_, err = LoadConfig(path)
	require.Error(t, err)
}

func TestSecretEnvPrefixConfigurationRejectsUnsafePrefixes(t *testing.T) {
	for _, prefix := range []string{"", "SF_", "SHORT_", "HAS SPACE_", "9INVALID_"} {
		t.Run(prefix, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			require.NoError(t, os.WriteFile(path, []byte("Name: test\nPort: 8080\nSecurity:\n  SecretEnvPrefix: '"+prefix+"'\n"), 0600))
			_, err := LoadConfig(path)
			require.Error(t, err, "unsafe prefix must prevent startup")
		})
	}
}

func TestR7DefaultAndOmittedHostUseLoopback(t *testing.T) {
	require.Equal(t, "127.0.0.1", DefaultConfig().Host)
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("Name: test\nPort: 8080\n"), 0600))
	c, err := LoadConfig(path)
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1", c.Host)
	c, err = LoadConfig("etc/secfabric.yaml")
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1", c.Host)
}

func TestR7ExplicitExternalHostIsPreserved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("Name: test\nHost: 0.0.0.0\nPort: 8080\n"), 0600))
	c, err := LoadConfig(path)
	require.NoError(t, err)
	require.Equal(t, "0.0.0.0", c.Host)
}
