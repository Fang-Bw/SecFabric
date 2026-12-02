package dal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"github.com/JimWen/secfabric/deploy/migrations"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/gorm"
)

var migrationMutex sync.Mutex

// Migrate applies all migrations up or down, or returns the current version.
// Version zero denotes a clean database without an applied application migration.
// Call it before serving requests, never from within a transaction.
func Migrate(db *gorm.DB, direction string) (MigrationVersion, error) {
	if direction != "up" && direction != "down" && direction != "version" {
		return MigrationVersion{}, errors.New("migration direction must be up, down or version")
	}
	migrationMutex.Lock()
	defer migrationMutex.Unlock()
	source, err := iofs.New(migrations.Files, db.Dialector.Name())
	if err != nil {
		return MigrationVersion{}, fmt.Errorf("open embedded migrations: %w", err)
	}
	defer source.Close()
	driver, release, err := migrationDriver(db)
	defer release()
	if err != nil {
		return MigrationVersion{}, fmt.Errorf("open migration driver: %w", err)
	}
	runner, err := migrate.NewWithInstance("iofs", source, db.Dialector.Name(), driver)
	if err != nil {
		return MigrationVersion{}, err
	}
	if direction == "up" {
		err = runner.Up()
	}
	if direction == "down" {
		err = runner.Down()
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return MigrationVersion{}, fmt.Errorf("migrate %s: %w", direction, err)
	}
	version, dirty, err := runner.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		return MigrationVersion{}, nil
	}
	return MigrationVersion{Version: version, Dirty: dirty}, err
}

func migrationDriver(db *gorm.DB) (database.Driver, func(), error) {
	pool, err := db.DB()
	if err != nil {
		return nil, func() {}, err
	}
	if db.Dialector.Name() == "sqlite" {
		driver, err := newSQLiteMigrationDriver(pool)
		return driver, func() {}, err
	}
	return postgresMigrationDriver(pool)
}

func postgresMigrationDriver(pool *sql.DB) (database.Driver, func(), error) {
	conn, err := pool.Conn(context.Background())
	if err != nil {
		return nil, func() {}, err
	}
	driver, err := postgres.WithConnection(context.Background(), conn, &postgres.Config{MigrationsTable: "sf_schema_migrations", MultiStatementEnabled: true})
	return driver, func() { _ = conn.Close() }, err
}
