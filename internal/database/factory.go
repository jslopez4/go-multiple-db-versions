// Package database implements the Abstract Factory pattern for multi-database support.
// The factory is selected at runtime via environment variables:
//
//	DB_TYPE — "postgres" | "oracle"
//	DB_VERSION — "v12" | "v18" (postgres) | "v11" | "v19" (oracle)
//	DB_DSN — driver-specific connection string
//
// Each concrete factory lives in its own Go module under pkg/database/{type}/{version}/,
// so their dependencies are fully isolated from the main module and from each other.
package database

import (
	"database/sql"
	"fmt"
	"os"

	orav11 "multiple-db-versions/pkg/database/oracle11"
	orav19 "multiple-db-versions/pkg/database/oracle19"
	pgv12 "multiple-db-versions/pkg/database/postgres12"
	pgv18 "multiple-db-versions/pkg/database/postgres18"
)

// DBFactory is the abstract factory interface. Each concrete implementation
// wraps a specific database driver and version.
type DBFactory interface {
	Connect(dsn string) (*sql.DB, error)
}

// New returns the DBFactory for the given database type and version.
func New(dbType, version string) (DBFactory, error) {
	switch dbType {
	case "postgres":
		switch version {
		case "v12":
			return pgv12.NewFactory(), nil
		case "v18":
			return pgv18.NewFactory(), nil
		}
	case "oracle":
		switch version {
		case "v11":
			return orav11.NewFactory(), nil
		case "v19":
			return orav19.NewFactory(), nil
		}
	}
	return nil, fmt.Errorf("database: unsupported type=%q version=%q", dbType, version)
}

// Config holds the values read from environment variables.
type Config struct {
	Type    string // DB_TYPE
	Version string // DB_VERSION
	DSN     string // DB_DSN
}

// ConfigFromEnv reads DB_TYPE, DB_VERSION and DB_DSN from the environment.
func ConfigFromEnv() (Config, error) {
	cfg := Config{
		Type:    os.Getenv("DB_TYPE"),
		Version: os.Getenv("DB_VERSION"),
		DSN:     os.Getenv("DB_DSN"),
	}
	if cfg.Type == "" {
		return cfg, fmt.Errorf("database: DB_TYPE is not set")
	}
	if cfg.Version == "" {
		return cfg, fmt.Errorf("database: DB_VERSION is not set")
	}
	if cfg.DSN == "" {
		return cfg, fmt.Errorf("database: DB_DSN is not set")
	}
	return cfg, nil
}

// Open resolves the factory from environment variables and returns an open *sql.DB.
func Open() (*sql.DB, Config, error) {
	cfg, err := ConfigFromEnv()
	if err != nil {
		return nil, cfg, err
	}
	factory, err := New(cfg.Type, cfg.Version)
	if err != nil {
		return nil, cfg, err
	}
	db, err := factory.Connect(cfg.DSN)
	if err != nil {
		return nil, cfg, err
	}
	return db, cfg, nil
}
