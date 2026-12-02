package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/stretchr/testify/require"
)

func execute(t *testing.T, input string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	root := NewRoot()
	root.SetIn(strings.NewReader(input))
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}
func cliConfig(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	config := filepath.Join(dir, "config.yaml")
	data := filepath.Join(dir, "data")
	require.NoError(t, os.WriteFile(config, []byte("Name: test-cli\nPort: 8080\nDataDir: "+data+"\n"), 0600))
	return config, data
}
func TestCLIVersionMigrateAndAdminCreate(t *testing.T) {
	output, err := execute(t, "", "version")
	require.NoError(t, err)
	require.Contains(t, output, Version)
	config, data := cliConfig(t)
	for _, direction := range []string{"up", "version", "down", "up"} {
		out, err := execute(t, "", "migrate", direction, "--config", config)
		require.NoError(t, err)
		require.Contains(t, out, "version=")
	}
	password := "test-only-stdin-secret"
	out, err := execute(t, password+"\n", "admin", "create", "--username", "cli-admin", "--password-stdin", "--config", config)
	require.NoError(t, err)
	require.NotContains(t, out, password)
	require.Contains(t, out, "cli-admin")
	db, err := dal.Open(dal.Config{DataDir: data})
	require.NoError(t, err)
	pool, _ := db.DB()
	defer pool.Close()
	login, err := auth.New(db, auth.Config{}, nil).Login(context.Background(), "cli-admin", password)
	require.NoError(t, err)
	require.True(t, login.User.MustChangePassword)
	out, err = execute(t, "", "admin", "create", "--username", "random-admin", "--config", config)
	require.NoError(t, err)
	require.Equal(t, 1, strings.Count(out, "Temporary password:"))
	_, err = execute(t, strings.Repeat("x", 1025), "admin", "create", "--username", "too-long", "--password-stdin", "--config", config)
	require.Error(t, err)
	require.NotContains(t, err.Error(), strings.Repeat("x", 10))
	_, err = execute(t, "", "admin", "create", "--username", "empty-stdin", "--password-stdin", "--config", config)
	require.Error(t, err)
}
