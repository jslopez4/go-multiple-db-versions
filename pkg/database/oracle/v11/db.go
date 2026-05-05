// Package oracle provides an Oracle 11g XE database connector using go-ora.
package oracle

import (
	"database/sql"
	"fmt"

	_ "github.com/sijms/go-ora/v2"
)

// Factory implements the DBFactory interface for Oracle 11g XE.
type Factory struct{}

func NewFactory() *Factory { return &Factory{} }

// Connect opens and verifies an Oracle 11g connection using the go-ora driver.
// dsn example: oracle://system:oracle123@localhost:1521/XE
func (f *Factory) Connect(dsn string) (*sql.DB, error) {
	db, err := sql.Open("oracle", dsn)
	if err != nil {
		return nil, fmt.Errorf("oracle v11: open: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("oracle v11: ping: %w", err)
	}
	return db, nil
}
