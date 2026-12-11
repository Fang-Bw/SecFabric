// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import (
	"errors"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Metadata struct {
	Dialect           string        `json:",default=sqlite"`
	DSN               string        `json:",optional"`
	DisableMigrations bool          `json:",default=false"`
	MaxOpenConns      int           `json:",default=20"`
	MaxIdleConns      int           `json:",default=10"`
	ConnMaxLifetime   time.Duration `json:",default=30m"`
}
type Security struct {
	PasswordMinLength      int           `json:",default=12"`
	TrustedProxies         []string      `json:",optional"`
	OAPIRatePerMinute      int           `json:",default=600"`
	EgressProxy            string        `json:",optional"`
	EgressAllowlist        []string      `json:",optional"`
	SecretEnvPrefix        string        `json:",default=SF_DEVICE_SECRET_"`
	SessionIdleTimeout     time.Duration `json:",default=2h"`
	SessionAbsoluteTimeout time.Duration `json:",default=12h"`
	LoginMaxFailures       int64         `json:",default=10"`
	LoginLockDuration      time.Duration `json:",default=15m"`
	CookieSecure           bool          `json:",default=true"`
}
type Packages struct {
	RunTestsOnImport bool `json:",default=true"`
}
type Health struct {
	Interval    time.Duration `json:",default=5m"`
	Concurrency int           `json:",default=8"`
}
type Query struct {
	Concurrency      int `json:",default=16"`
	MaxRows          int `json:",default=5000"`
	MaxRowsPerDevice int `json:",default=1000"`
}
type Changes struct {
	Interval time.Duration `json:",default=30s"`
}
type Catalog struct {
	AutoInstallBuiltin bool `json:",default=true"`
}
type XDRMetadata struct {
	Enabled         bool          `json:",default=false"`
	DSN             string        `json:",optional"`
	SnapshotPath    string        `json:",optional"`
	RefreshInterval time.Duration `json:",default=5m"`
	MaxOpenConns    int           `json:",default=4"`
	MaxIdleConns    int           `json:",default=2"`
	ConnMaxLifetime time.Duration `json:",default=30m"`
}
type Config struct {
	Catalog   Catalog
	DataQuery DataQuery
	Changes   Changes
	rest.RestConf
	Packages    Packages
	Health      Health
	Query       Query
	Metadata    Metadata
	XDRMetadata XDRMetadata
	Security    Security
	DataDir     string `json:",default=data"`
}

func Default() Config {
	var c Config
	_ = conf.FillDefault(&c)
	c.Name = "secfabric"
	c.Host = "127.0.0.1"
	c.Port = 8080
	return c
}
func Load(path string) (Config, error) {
	var c Config
	if err := conf.Load(path, &c); err != nil {
		return c, errors.New("Invalid configuration; check the YAML file and value types")
	}
	// RestConf defaults to a wildcard listener; deployment defaults must be
	// loopback even when Host is omitted. Decode its explicit value separately.
	var listener struct {
		Host string `json:",default=127.0.0.1"`
	}
	if err := conf.Load(path, &listener); err != nil {
		return c, errors.New("Invalid Host configuration")
	}
	c.Host = listener.Host
	if dsn, ok := os.LookupEnv("SF_META_DSN"); ok {
		c.Metadata.DSN = dsn
	}
	if proxy, ok := os.LookupEnv("SF_EGRESS_PROXY"); ok {
		c.Security.EgressProxy = proxy
	}
	if dsn, ok := os.LookupEnv("SF_XDR_METADATA_DSN"); ok {
		c.XDRMetadata.DSN = dsn
		if strings.TrimSpace(dsn) != "" {
			c.XDRMetadata.Enabled = true
		}
	}
	if snap, ok := os.LookupEnv("SF_XDR_METADATA_SNAPSHOT"); ok {
		c.XDRMetadata.SnapshotPath = snap
	}
	return c, c.Validate()
}
func (c Config) Validate() error {
	if err := c.DataQuery.Validate(); err != nil {
		return err
	}
	if c.Security.PasswordMinLength < 8 || c.Security.PasswordMinLength > 1024 {
		return errors.New("Security.PasswordMinLength must be between 8 and 1024")
	}
	if _, err := auth.NewClientIPResolver(c.Security.TrustedProxies); err != nil {
		return err
	}
	if c.Security.OAPIRatePerMinute < 1 || c.Security.OAPIRatePerMinute > 1000000 {
		return errors.New("Security.OAPIRatePerMinute must be between 1 and 1000000")
	}
	if _, err := egress.New(egress.Config{ProxyURL: c.Security.EgressProxy, Allowlist: c.Security.EgressAllowlist}); err != nil {
		return err
	}
	if _, err := secret.NewEnvPolicy(c.Security.SecretEnvPrefix); err != nil {
		return err
	}
	if c.Metadata.Dialect != "sqlite" && c.Metadata.Dialect != "postgres" {
		return errors.New("Metadata.Dialect must be sqlite or postgres")
	}
	if c.Metadata.MaxOpenConns < 1 || c.Metadata.MaxIdleConns < 0 || c.Metadata.ConnMaxLifetime <= 0 {
		return errors.New("Metadata connection pool limits must be positive")
	}
	if c.Security.SessionIdleTimeout <= 0 || c.Security.SessionAbsoluteTimeout <= 0 || c.Security.LoginLockDuration <= 0 || c.Security.LoginMaxFailures <= 0 {
		return errors.New("Security durations and login failure limit must be positive")
	}
	if c.Changes.Interval <= 0 || c.Health.Interval <= 0 || c.Health.Concurrency < 1 || c.Health.Concurrency > 128 || c.Query.Concurrency < 1 || c.Query.Concurrency > 128 || c.Query.MaxRows < 1 || c.Query.MaxRowsPerDevice < 1 {
		return errors.New("Changes/Health intervals and Query limits must be positive; Health/Query concurrency cannot exceed 128")
	}
	if c.Port < 0 || c.Port > 65535 {
		return errors.New("Port must be between 0 and 65535")
	}
	if c.XDRMetadata.RefreshInterval <= 0 || c.XDRMetadata.MaxOpenConns < 1 || c.XDRMetadata.MaxIdleConns < 0 || c.XDRMetadata.ConnMaxLifetime <= 0 {
		return errors.New("XDRMetadata refresh interval and connection pool limits must be positive")
	}
	if c.XDRMetadata.Enabled && strings.TrimSpace(c.XDRMetadata.DSN) == "" && strings.TrimSpace(c.XDRMetadata.SnapshotPath) == "" {
		return errors.New("XDRMetadata.DSN or XDRMetadata.SnapshotPath is required when XDRMetadata.Enabled is true")
	}
	return nil
}

func (c Config) XDRMetadataConfig() datakind.XDRConfig {
	snap := strings.TrimSpace(c.XDRMetadata.SnapshotPath)
	if snap == "" && strings.TrimSpace(c.DataDir) != "" {
		snap = filepath.Join(c.DataDir, "xdr-metadata-snapshot.json")
	}
	return datakind.XDRConfig{
		Enabled:         c.XDRMetadata.Enabled,
		DSN:             c.XDRMetadata.DSN,
		SnapshotPath:    snap,
		RefreshInterval: c.XDRMetadata.RefreshInterval,
		MaxOpenConns:    c.XDRMetadata.MaxOpenConns,
		MaxIdleConns:    c.XDRMetadata.MaxIdleConns,
		ConnMaxLifetime: c.XDRMetadata.ConnMaxLifetime,
	}
}
func (c Config) Database() dal.Config {
	return dal.Config{Dialect: c.Metadata.Dialect, DSN: c.Metadata.DSN, DataDir: c.DataDir, DisableMigrations: c.Metadata.DisableMigrations,
		MaxOpenConns: c.Metadata.MaxOpenConns, MaxIdleConns: c.Metadata.MaxIdleConns, ConnMaxLifetime: c.Metadata.ConnMaxLifetime}
}
func (c Config) Auth() auth.Config {
	return auth.Config{PasswordMinLength: c.Security.PasswordMinLength, SessionIdleTimeout: c.Security.SessionIdleTimeout, SessionAbsoluteTimeout: c.Security.SessionAbsoluteTimeout, LoginMaxFailures: c.Security.LoginMaxFailures, LoginLockDuration: c.Security.LoginLockDuration}
}
