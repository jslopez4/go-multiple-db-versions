package database

import (
	"database/sql"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"multiple-db-versions/migrations"
)

// Migrate applies all pending SQL migrations for the database described by cfg.
// Migration files are read from the embedded FS under migrations/{cfg.Type}/.
// Each file must follow the Goose convention: statements live between
// "-- +goose Up" and "-- +goose Down" markers.
// Applied versions are tracked in a schema_migrations table created automatically.
func Migrate(db *sql.DB, cfg Config) error {
	if err := ensureMigrationsTable(db, cfg.Type); err != nil {
		return fmt.Errorf("migrate: create tracking table: %w", err)
	}

	entries, err := fs.ReadDir(migrations.FS, cfg.Type)
	if err != nil {
		return fmt.Errorf("migrate: read dir %q: %w", cfg.Type, err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		version := strings.TrimSuffix(name, ".sql")

		applied, err := isMigrationApplied(db, cfg.Type, version)
		if err != nil {
			return err
		}
		if applied {
			fmt.Printf("migrate: skip   %s\n", name)
			continue
		}

		content, err := fs.ReadFile(migrations.FS, cfg.Type+"/"+name)
		if err != nil {
			return fmt.Errorf("migrate: read %s: %w", name, err)
		}

		stmts := extractGooseUp(string(content))
		for _, stmt := range stmts {
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("migrate: exec %s: %w", name, err)
			}
		}

		if err := recordMigration(db, cfg.Type, version); err != nil {
			return fmt.Errorf("migrate: record %s: %w", name, err)
		}
		fmt.Printf("migrate: applied %s\n", name)
	}
	return nil
}

// ensureMigrationsTable creates the schema_migrations tracking table if it does
// not already exist. PostgreSQL supports IF NOT EXISTS; Oracle does not, so we
// catch the "name already used" error (ORA-00955) and treat it as success.
func ensureMigrationsTable(db *sql.DB, dbType string) error {
	var q string
	switch dbType {
	case "postgres":
		q = `CREATE TABLE IF NOT EXISTS schema_migrations (
				version    VARCHAR(255) NOT NULL PRIMARY KEY,
				applied_at TIMESTAMP    NOT NULL DEFAULT NOW()
			)`
	case "oracle":
		q = `CREATE TABLE schema_migrations (
				version    VARCHAR2(255)  NOT NULL PRIMARY KEY,
				applied_at TIMESTAMP DEFAULT SYS_EXTRACT_UTC(SYSTIMESTAMP) NOT NULL
			)`
	default:
		return fmt.Errorf("unknown db type %q", dbType)
	}

	_, err := db.Exec(q)
	if err != nil && isTableAlreadyExists(err) {
		return nil
	}
	return err
}

// isTableAlreadyExists returns true when the database reports that the table
// being created already exists (ORA-00955 for Oracle).
func isTableAlreadyExists(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "ORA-00955") || strings.Contains(msg, "00955")
}

// isMigrationApplied checks whether a migration version has already been recorded.
func isMigrationApplied(db *sql.DB, dbType, version string) (bool, error) {
	q := fmt.Sprintf(
		"SELECT COUNT(*) FROM schema_migrations WHERE version = %s",
		ph(dbType, 1),
	)
	var count int
	if err := db.QueryRow(q, version).Scan(&count); err != nil {
		return false, fmt.Errorf("migrate: check version %s: %w", version, err)
	}
	return count > 0, nil
}

// recordMigration inserts a version into the schema_migrations tracking table.
func recordMigration(db *sql.DB, dbType, version string) error {
	q := fmt.Sprintf(
		"INSERT INTO schema_migrations (version) VALUES (%s)",
		ph(dbType, 1),
	)
	_, err := db.Exec(q, version)
	return err
}

// ph returns the positional placeholder for the given driver:
// PostgreSQL uses $N, Oracle uses :N.
func ph(dbType string, n int) string {
	if dbType == "oracle" {
		return fmt.Sprintf(":%d", n)
	}
	return fmt.Sprintf("$%d", n)
}

// extractGooseUp parses the content of a Goose SQL file and returns all
// non-empty statements found between the "-- +goose Up" and "-- +goose Down"
// markers. Statements are separated by semicolons.
func extractGooseUp(content string) []string {
	lines := strings.Split(content, "\n")

	var upLines []string
	inUp := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "-- +goose Up" {
			inUp = true
			continue
		}
		if trimmed == "-- +goose Down" {
			break
		}
		if inUp {
			upLines = append(upLines, line)
		}
	}

	var stmts []string
	for _, raw := range strings.Split(strings.Join(upLines, "\n"), ";") {
		if stmt := strings.TrimSpace(raw); stmt != "" {
			stmts = append(stmts, stmt)
		}
	}
	return stmts
}
