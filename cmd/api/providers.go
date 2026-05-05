package main

import (
	"database/sql"
	"fmt"

	"multiple-db-versions/internal/database"
	"multiple-db-versions/internal/users/domain"
	oraRepo "multiple-db-versions/internal/users/infra/oracle"
	pgRepo "multiple-db-versions/internal/users/infra/postgres"
)

// provideDB reads DB_TYPE, DB_VERSION and DB_DSN from the environment,
// resolves the correct Abstract Factory and returns an open connection.
func provideDB() (*sql.DB, database.Config, error) {
	return database.Open()
}

// provideUserRepository selects the repository implementation that matches
// the database type returned by the factory (postgres or oracle).
func provideUserRepository(db *sql.DB, cfg database.Config) (domain.UserRepository, error) {
	switch cfg.Type {
	case "postgres":
		return pgRepo.NewRepository(db), nil
	case "oracle":
		return oraRepo.NewRepository(db), nil
	default:
		return nil, fmt.Errorf("providers: no repository for DB_TYPE=%q", cfg.Type)
	}
}
