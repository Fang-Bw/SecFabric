package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR6SecurityDefaultsAndProxyValidation(t *testing.T) {
	require.EqualValues(t, 10, Default().Security.LoginMaxFailures)
	for _, cidr := range []string{"invalid", "192.0.2.1", "10.0.0.0/33", "::/129"} {
		path := filepath.Join(t.TempDir(), "config.yaml")
		require.NoError(t, os.WriteFile(path, []byte("Name: test\nPort: 8080\nSecurity:\n  TrustedProxies: [\""+cidr+"\"]\n"), 0600))
		_, err := Load(path)
		require.Error(t, err, "invalid proxy CIDR must prevent startup")
	}
}

func TestR6OAPIRateConfiguration(t *testing.T) {
	c := Default()
	require.Equal(t, 600, c.Security.OAPIRatePerMinute)
	require.Empty(t, c.Security.TrustedProxies)
	for _, limit := range []int{0, -1, 1000001} {
		c.Security.OAPIRatePerMinute = limit
		require.Error(t, c.Validate())
	}
	c.Security.OAPIRatePerMinute = 2
	c.Security.TrustedProxies = []string{"127.0.0.0/8", "::1/128"}
	require.NoError(t, c.Validate())
}

func TestR6EgressProxyEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("Name: test\nPort: 8080\n"), 0600))
	t.Setenv("SF_EGRESS_PROXY", "http://proxy.example.invalid:8080")
	c, err := Load(path)
	require.NoError(t, err)
	require.Equal(t, "http://proxy.example.invalid:8080", c.Security.EgressProxy)
}
