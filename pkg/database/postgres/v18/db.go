// Package postgres provides a PostgreSQL 18 database connector using pgx/v5.
package postgres

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Factory implements the DBFactory interface for PostgreSQL 18.
type Factory struct{}

func NewFactory() *Factory { return &Factory{} }

// Connect opens and verifies a PostgreSQL 18 connection using the pgx/v5 driver.
// dsn example: postgres://pguser:pgpass@localhost:5434/usersdb?sslmode=disable
func (f *Factory) Connect(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres v18: open: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("postgres v18: ping: %w", err)
	}
	return db, nil
}
