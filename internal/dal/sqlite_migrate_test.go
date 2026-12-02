package dal

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSQLiteMigrationFailureRollsBackAndReportsDirty(t *testing.T) {
	db, err := Open(Config{DSN: filepath.Join(t.TempDir(), "migration.db"), DisableMigrations: true})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	driver, err := newSQLiteMigrationDriver(pool)
	require.NoError(t, err)
	require.NoError(t, driver.SetVersion(1, true))
	require.Error(t, driver.Run(strings.NewReader("CREATE TABLE sf_partial(id INTEGER); THIS IS INVALID SQL;")))
	require.False(t, db.Migrator().HasTable("sf_partial"), "a failed multi-statement migration must roll back every statement")
	v, err := Migrate(db, "version")
	require.NoError(t, err)
	require.Equal(t, MigrationVersion{Version: 1, Dirty: true}, v)
	_, err = Migrate(db, "up")
	require.ErrorContains(t, err, "Dirty database version 1")
}
