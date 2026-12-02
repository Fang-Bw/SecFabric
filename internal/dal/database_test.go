package dal_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func openDB(t *testing.T, migrate bool) *gorm.DB {
	t.Helper()
	db, err := dal.Open(dal.Config{Dialect: "sqlite", DSN: filepath.Join(t.TempDir(), "test.db"), DisableMigrations: !migrate})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	return db
}

func TestSQLiteMigrationsRoundTrip(t *testing.T) {
	db := openDB(t, false)
	v, err := dal.Migrate(db, "version")
	require.NoError(t, err)
	require.Zero(t, v.Version)
	v, err = dal.Migrate(db, "up")
	require.NoError(t, err)
	require.EqualValues(t, 9, v.Version)
	require.False(t, v.Dirty)
	for _, table := range []string{"sf_user", "sf_role", "sf_role_binding", "sf_session", "sf_api_token", "sf_audit_log", "sf_setting", "sf_lease"} {
		require.True(t, db.Migrator().HasTable(table), table)
	}
	_, err = dal.Migrate(db, "up")
	require.NoError(t, err, "up must be idempotent")
	v, err = dal.Migrate(db, "down")
	require.NoError(t, err)
	require.Zero(t, v.Version)
	require.False(t, db.Migrator().HasTable("sf_user"))
	_, err = dal.Migrate(db, "up")
	require.NoError(t, err)
	require.True(t, db.Migrator().HasTable("sf_user"))
}

func TestSQLiteConfigurationAndConstraints(t *testing.T) {
	db := openDB(t, true)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.Equal(t, 1, sqlDB.Stats().MaxOpenConnections)
	var foreignKeys int
	var journal string
	require.NoError(t, db.Raw("PRAGMA foreign_keys").Scan(&foreignKeys).Error)
	require.NoError(t, db.Raw("PRAGMA journal_mode").Scan(&journal).Error)
	require.Equal(t, 1, foreignKeys)
	require.Equal(t, "wal", journal)
	require.Error(t, db.Exec("INSERT INTO sf_role_binding(user_id, role_id) VALUES (999, 999)").Error)
	require.NoError(t, db.Exec("INSERT INTO sf_user(username, password_hash) VALUES (?, ?)", "fixture", "fake-hash").Error)
	require.Error(t, db.Exec("INSERT INTO sf_user(username, password_hash) VALUES (?, ?)", "fixture", "fake-hash").Error)
}

func TestPostgresMigrationColumnParity(t *testing.T) {
	db := openDB(t, true)
	files, err := filepath.Glob("../../deploy/migrations/postgres/*.up.sql")
	require.NoError(t, err)
	var data []byte
	for _, file := range files {
		migration, err := os.ReadFile(file)
		require.NoError(t, err)
		data = append(data, migration...)
	}
	added := regexp.MustCompile(`(?i)ALTER TABLE (sf_\w+) ADD COLUMN (\w+)`).FindAllStringSubmatch(string(data), -1)
	// Deliberately inspect real SQLite metadata, rather than comparing two SQL strings.
	tables := regexp.MustCompile(`(?is)CREATE TABLE (sf_\w+)\s*\((.*?)\n\);`).FindAllStringSubmatch(string(data), -1)
	require.Len(t, tables, 22)
	for _, table := range tables {
		var expected []string
		for _, line := range strings.Split(table[2], "\n") {
			parts := strings.Fields(strings.TrimSpace(line))
			if len(parts) > 1 && !strings.Contains("CONSTRAINT PRIMARY UNIQUE CHECK FOREIGN", strings.ToUpper(parts[0])) {
				expected = append(expected, parts[0])
			}
		}
		for _, column := range added {
			if column[1] == table[1] {
				expected = append(expected, column[2])
			}
		}
		columns, err := db.Migrator().ColumnTypes(table[1])
		require.NoError(t, err)
		var actual []string
		for _, column := range columns {
			actual = append(actual, column.Name())
		}
		sort.Strings(expected)
		sort.Strings(actual)
		require.Equal(t, expected, actual, table[1])
	}
}

func TestOpenRejectsUnknownDialectWithoutLeakingDSN(t *testing.T) {
	_, err := dal.Open(dal.Config{Dialect: "mysql", DSN: "fake-password-sensitive"})
	require.Error(t, err)
	require.NotContains(t, err.Error(), "fake-password-sensitive")
}

func TestSQLiteReconnectPreservesRequiredPragmas(t *testing.T) {
	db := openDB(t, true)
	pool, err := db.DB()
	require.NoError(t, err)
	pool.SetConnMaxLifetime(time.Nanosecond)
	var foreignKeys int
	require.NoError(t, db.Raw("PRAGMA foreign_keys").Scan(&foreignKeys).Error)
	require.Equal(t, 1, foreignKeys)
	require.Error(t, db.Exec("INSERT INTO sf_role_binding(user_id, role_id) VALUES (999, 999)").Error)
}

func TestPackageDeviceMigrationConstraints(t *testing.T) {
	db := openDB(t, true)
	for _, name := range []string{"sf_package", "sf_package_operation", "sf_package_binding", "sf_device"} {
		require.True(t, db.Migrator().HasTable(name), name)
	}
	require.NoError(t, db.Exec("INSERT INTO sf_package(name, version, digest) VALUES ('test-fw', '1.0.0', 'fake-digest')").Error)
	require.Error(t, db.Exec("INSERT INTO sf_package(name, version, digest) VALUES ('test-fw', '1.0.0', 'different')").Error)
	require.NoError(t, db.Exec("INSERT INTO sf_device(name, package_name, package_version, secret_cipher, secret_key_id) VALUES ('test-device', 'test-fw', '1.0.0', ?, 'fake-key')", []byte("encrypted-fake")).Error)
	require.Error(t, db.Exec("DELETE FROM sf_package WHERE name = 'test-fw'").Error)
	require.Error(t, db.Exec("UPDATE sf_device SET health_status = 'invalid'").Error)
	require.NoError(t, db.Exec("DELETE FROM sf_device").Error)
	require.NoError(t, db.Exec("DELETE FROM sf_package").Error)
}

func TestPackageStorageVersionDefaultMetadata(t *testing.T) {
	db := openDB(t, true)
	columns, err := db.Migrator().ColumnTypes("sf_package")
	require.NoError(t, err)
	found := false
	for _, column := range columns {
		if column.Name() != "storage_version" {
			continue
		}
		found = true
		value, present := column.DefaultValue()
		require.True(t, present)
		require.Equal(t, "0", value, "gorm/gen must receive a valid integer default")
	}
	require.True(t, found)
	require.NoError(t, db.Exec("INSERT INTO sf_package(name, version, digest) VALUES ('legacy', '1.0.0', 'fake-digest')").Error)
	var version int64
	require.NoError(t, db.Raw("SELECT storage_version FROM sf_package WHERE name = 'legacy'").Scan(&version).Error)
	require.Zero(t, version)
	require.Error(t, db.Exec("UPDATE sf_package SET storage_version = -1 WHERE name = 'legacy'").Error)
}
