// Package testutil provides real metadata fixtures for integration tests.
package testutil

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type Metadata struct {
	DB      *gorm.DB
	Auth    *auth.Service
	Context context.Context
}

func Setup(t *testing.T) Metadata {
	t.Helper()
	db, err := dal.Open(dal.Config{DSN: filepath.Join(t.TempDir(), "metadata.db")})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	return WithDB(t, db)
}
func WithDB(t *testing.T, db *gorm.DB) Metadata {
	t.Helper()
	a := auth.New(db, auth.Config{}, nil)
	_, err := a.Bootstrap(context.Background(), "fake-initial-password-r3", nil)
	require.NoError(t, err)
	login, err := a.Login(context.Background(), "admin", "fake-initial-password-r3")
	require.NoError(t, err)
	p, err := a.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), p)
	require.NoError(t, a.ChangePassword(ctx, "fake-initial-password-r3", "fake-updated-password-r3"))
	p, err = a.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	return Metadata{db, a, rbac.WithPrincipal(context.Background(), p)}
}
func PackagePath(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		candidate := filepath.Join(dir, "packages/demo/demo-firewall")
		if info, e := os.Stat(candidate); e == nil && info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		require.NotEqual(t, dir, parent)
		dir = parent
	}
}
func PackageCopy(t *testing.T, mutate func(map[string][]byte)) string {
	t.Helper()
	p, r := pkgspec.Load(PackagePath(t))
	require.Empty(t, r.Errors)
	mutate(p.Files)
	dir := t.TempDir()
	for name, data := range p.Files {
		target := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(target), 0700))
		require.NoError(t, os.WriteFile(target, data, 0600))
	}
	return dir
}

// PackageVersion follows the package imported by these integration fixtures.
// Literal alternative versions in tests describe their own synthetic releases,
// not a promise that the catalog's demo package will never be patched.
func PackageVersion(t *testing.T) string {
	t.Helper()
	p, report := pkgspec.Load(PackagePath(t))
	require.Empty(t, report.Errors, report.String())
	return p.Metadata.Version
}
