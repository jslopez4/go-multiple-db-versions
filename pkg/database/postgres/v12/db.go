// Package postgres provides a PostgreSQL 12 database connector using lib/pq.
package postgres

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// Factory implements the DBFactory interface for PostgreSQL 12.
type Factory struct{}

func NewFactory() *Factory { return &Factory{} }

// Connect opens and verifies a PostgreSQL 12 connection using the lib/pq driver.
// dsn example: postgres://pguser:pgpass@localhost:5432/usersdb?sslmode=disable
func (f *Factory) Connect(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres v12: open: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("postgres v12: ping: %w", err)
	}
	return db, nil
}
