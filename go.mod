module multiple-db-versions

go 1.25.0

require (
	multiple-db-versions/pkg/database/oracle11 v0.0.0
	multiple-db-versions/pkg/database/oracle19 v0.0.0
	multiple-db-versions/pkg/database/postgres12 v0.0.0
	multiple-db-versions/pkg/database/postgres18 v0.0.0
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.9.1 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/lib/pq v1.12.1 // indirect
	github.com/sijms/go-ora/v2 v2.9.0 // indirect
	golang.org/x/sync v0.17.0 // indirect
	golang.org/x/text v0.29.0 // indirect
)

replace (
	multiple-db-versions/pkg/database/oracle11 => ./pkg/database/oracle/v11
	multiple-db-versions/pkg/database/oracle19 => ./pkg/database/oracle/v19
	multiple-db-versions/pkg/database/postgres12 => ./pkg/database/postgres/v12
	multiple-db-versions/pkg/database/postgres18 => ./pkg/database/postgres/v18
)
