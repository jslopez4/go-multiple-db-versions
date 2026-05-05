// Package oracle provides an Oracle 19c Free database connector using go-ora.
package oracle

import (
	"database/sql"
	"fmt"

	_ "github.com/sijms/go-ora/v2"
)

// Factory implements the DBFactory interface for Oracle 19c Free.
type Factory struct{}

func NewFactory() *Factory { return &Factory{} }

// Connect opens and verifies an Oracle 19c connection using the go-ora driver.
// dsn example: oracle://system:Oracle123@localhost:1523/FREE
func (f *Factory) Connect(dsn string) (*sql.DB, error) {
	db, err := sql.Open("oracle", dsn)
	if err != nil {
		return nil, fmt.Errorf("oracle v19: open: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("oracle v19: ping: %w", err)
	}
	return db, nil
}
