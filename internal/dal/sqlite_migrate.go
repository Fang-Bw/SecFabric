package dal

import (
	"database/sql"
	"errors"
	"io"
	"sync/atomic"

	"github.com/golang-migrate/migrate/v4/database"
)

// sqliteMigrationDriver borrows the glebarez connection. The upstream sqlite
// driver imports modernc.org/sqlite, which conflicts with glebarez's registration
// of the same database/sql driver name. This adapter keeps the binary pure Go.
type sqliteMigrationDriver struct {
	db     *sql.DB
	locked atomic.Bool
}

func newSQLiteMigrationDriver(db *sql.DB) (*sqliteMigrationDriver, error) {
	_, err := db.Exec("CREATE TABLE IF NOT EXISTS sf_schema_migrations (version BIGINT PRIMARY KEY, dirty BOOLEAN NOT NULL)")
	return &sqliteMigrationDriver{db: db}, err
}

func (*sqliteMigrationDriver) Open(string) (database.Driver, error) {
	return nil, errors.New("SQLite migrations require an existing metadata connection")
}
func (*sqliteMigrationDriver) Close() error { return nil } // The caller owns the pool.
func (*sqliteMigrationDriver) Drop() error  { return errors.New("use the reversible down migrations") }
func (d *sqliteMigrationDriver) Lock() error {
	if !d.locked.CompareAndSwap(false, true) {
		return database.ErrLocked
	}
	return nil
}
func (d *sqliteMigrationDriver) Unlock() error {
	if !d.locked.CompareAndSwap(true, false) {
		return database.ErrNotLocked
	}
	return nil
}
func (d *sqliteMigrationDriver) Run(migration io.Reader) error {
	contents, err := io.ReadAll(migration)
	if err != nil {
		return err
	}
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(string(contents)); err != nil {
		return err
	}
	return tx.Commit()
}
func (d *sqliteMigrationDriver) SetVersion(version int, dirty bool) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("DELETE FROM sf_schema_migrations"); err != nil {
		return err
	}
	if version >= 0 || dirty {
		if _, err := tx.Exec("INSERT INTO sf_schema_migrations(version, dirty) VALUES (?, ?)", version, dirty); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (d *sqliteMigrationDriver) Version() (int, bool, error) {
	var version int
	var dirty bool
	err := d.db.QueryRow("SELECT version, dirty FROM sf_schema_migrations LIMIT 1").Scan(&version, &dirty)
	if errors.Is(err, sql.ErrNoRows) {
		return database.NilVersion, false, nil
	}
	return version, dirty, err
}
