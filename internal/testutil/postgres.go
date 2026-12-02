package testutil

import (
	"fmt"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/stretchr/testify/require"
	"net/url"
	"os"
	"testing"
	"time"
)

// Postgres owns a private schema on the disposable acceptance cluster.
func Postgres(t *testing.T) Metadata {
	t.Helper()
	dsn := os.Getenv("SF_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("SF_TEST_POSTGRES_DSN is not set")
	}
	parsed, err := url.Parse(dsn)
	require.NoError(t, err)
	root, err := dal.Open(dal.Config{Dialect: "postgres", DSN: dsn, DisableMigrations: true})
	require.NoError(t, err)
	rootPool, err := root.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, rootPool.Close()) })
	name := fmt.Sprintf("sf_r3_test_%d", time.Now().UnixNano())
	require.NoError(t, root.Exec("CREATE SCHEMA "+name).Error)
	t.Cleanup(func() { require.NoError(t, root.Exec("DROP SCHEMA "+name+" CASCADE").Error) })
	params := parsed.Query()
	params.Set("search_path", name)
	parsed.RawQuery = params.Encode()
	db, err := dal.Open(dal.Config{Dialect: "postgres", DSN: parsed.String()})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	return WithDB(t, db)
}
