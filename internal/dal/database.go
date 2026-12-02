// Package dal opens the platform metadata store and applies embedded migrations.
package dal

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Config struct {
	Dialect           string
	DSN               string
	DataDir           string
	DisableMigrations bool
	// PostgreSQL pool bounds; zero selects the defaults below. Concurrent
	// probes and searches wait for a connection instead of exhausting the
	// server's max_connections.
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

const (
	DefaultMaxOpenConns    = 20
	DefaultMaxIdleConns    = 10
	DefaultConnMaxLifetime = 30 * time.Minute
)

// PoolLimits resolves the PostgreSQL pool bounds, applying defaults and
// keeping idle connections within the open limit.
func (c Config) PoolLimits() (maxOpen, maxIdle int, lifetime time.Duration) {
	maxOpen, maxIdle, lifetime = c.MaxOpenConns, c.MaxIdleConns, c.ConnMaxLifetime
	if maxOpen <= 0 {
		maxOpen = DefaultMaxOpenConns
	}
	if maxIdle <= 0 {
		maxIdle = DefaultMaxIdleConns
	}
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}
	if lifetime <= 0 {
		lifetime = DefaultConnMaxLifetime
	}
	return maxOpen, maxIdle, lifetime
}

type MigrationVersion struct {
	Version uint
	Dirty   bool
}

// Open opens a metadata database. Migrations run unless explicitly disabled.
// It never logs SQL or includes the DSN in an error because either may contain secrets.
func Open(config Config) (*gorm.DB, error) {
	dialector, err := metadataDialector(config)
	if err != nil {
		return nil, err
	}
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger:  logger.Default.LogMode(logger.Silent),
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return nil, errors.New("open metadata database: connection unavailable")
	}
	pool, err := db.DB()
	if err != nil {
		return nil, errors.New("open metadata database: connection pool unavailable")
	}
	if db.Dialector.Name() == "sqlite" {
		pool.SetMaxOpenConns(1)
		pool.SetMaxIdleConns(1)
	} else {
		maxOpen, maxIdle, lifetime := config.PoolLimits()
		pool.SetMaxOpenConns(maxOpen)
		pool.SetMaxIdleConns(maxIdle)
		pool.SetConnMaxLifetime(lifetime)
	}
	if !config.DisableMigrations {
		if _, err := Migrate(db, "up"); err != nil {
			_ = pool.Close()
			return nil, err
		}
	}
	return db, nil
}

func metadataDialector(config Config) (gorm.Dialector, error) {
	switch config.Dialect {
	case "", "sqlite":
		dsn, err := sqliteDSN(config)
		if err != nil {
			return nil, err
		}
		return sqlite.Open(dsn), nil
	case "postgres":
		if config.DSN == "" {
			return nil, errors.New("postgres metadata DSN is required")
		}
		return postgres.Open(config.DSN), nil
	default:
		return nil, errors.New("metadata dialect must be sqlite or postgres")
	}
}

func sqliteDSN(config Config) (string, error) {
	dsn := config.DSN
	if dsn == "" {
		dataDir := config.DataDir
		if dataDir == "" {
			dataDir = "data"
		}
		if err := os.MkdirAll(dataDir, 0700); err != nil {
			return "", errors.New("create metadata data directory failed")
		}
		dsn = filepath.Join(dataDir, "secfabric.db")
	}
	separator := "?"
	if strings.Contains(dsn, "?") {
		separator = "&"
	}
	return dsn + separator + "_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", nil
}
