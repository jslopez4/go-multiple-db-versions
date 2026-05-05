// Package migrations embeds the SQL migration files so they are available
// inside the compiled binary regardless of the working directory.
package migrations

import "embed"

// FS contains all migration files under migrations/postgres/ and migrations/oracle/.
// The path passed to fs.ReadDir / fs.ReadFile must be relative to this package,
// e.g. "postgres" or "oracle".
//
//go:embed postgres oracle
var FS embed.FS
