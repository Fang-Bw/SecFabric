package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMetadataPoolDefaultsAndValidation(t *testing.T) {
	c := Default()
	require.Equal(t, 20, c.Metadata.MaxOpenConns)
	require.Equal(t, 10, c.Metadata.MaxIdleConns)
	require.Equal(t, 30*time.Minute, c.Metadata.ConnMaxLifetime)
	database := c.Database()
	require.Equal(t, 20, database.MaxOpenConns)
	for _, mutate := range []func(*Config){
		func(c *Config) { c.Metadata.MaxOpenConns = 0 },
		func(c *Config) { c.Metadata.MaxIdleConns = -1 },
		func(c *Config) { c.Metadata.ConnMaxLifetime = 0 },
	} {
		invalid := Default()
		mutate(&invalid)
		require.Error(t, invalid.Validate())
	}
}
