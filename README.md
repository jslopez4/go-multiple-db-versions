# multiple-db-versions

API REST en Go que demuestra el patrón **Abstract Factory** para soportar múltiples motores y versiones de base de datos en tiempo de ejecución, seleccionados mediante variables de entorno.

---

## Tabla de contenidos

1. [Motivación](#motivación)
2. [Arquitectura general](#arquitectura-general)
3. [Estructura de archivos](#estructura-de-archivos)
4. [Diagrama de módulos Go](#diagrama-de-módulos-go)
5. [Abstract Factory — diagrama de clases](#abstract-factory--diagrama-de-clases)
6. [Flujo de arranque](#flujo-de-arranque)
7. [Diagrama de secuencia — POST /users](#diagrama-de-secuencia--post-users)
8. [Bases de datos soportadas](#bases-de-datos-soportadas)
9. [Migraciones automáticas](#migraciones-automáticas)
10. [Cómo levantar la aplicación](#cómo-levantar-la-aplicación)
11. [Variables de entorno](#variables-de-entorno)
12. [Endpoints](#endpoints)

---

## Motivación

Distintos clientes corren versiones diferentes de PostgreSQL u Oracle. En lugar de tener un binario por motor o contaminar el `go.mod` principal con todos los drivers, cada combinación `{motor}/{versión}` vive en su **propio módulo Go** con sus propias dependencias aisladas. El patrón Abstract Factory centraliza la selección en un único punto configurable por entorno.

---

## Arquitectura general

```
┌─────────────────────────────────────────────────────────────┐
│                      HTTP (port 8080)                       │
│                      UserHandler                            │
└────────────────────────────┬────────────────────────────────┘
                             │
┌────────────────────────────▼────────────────────────────────┐
│                       UserService                           │
│                    (lógica de negocio)                      │
└────────────────────────────┬────────────────────────────────┘
                             │ domain.UserRepository (interfaz)
          ┌──────────────────┴──────────────────┐
          ▼                                     ▼
┌──────────────────┐                 ┌──────────────────────┐
│  infra/postgres  │                 │   infra/oracle       │
│  repository.go   │                 │   repository.go      │
│  ($1/$2, RETURN) │                 │  (:1/:2, HEXTORAW)   │
└────────┬─────────┘                 └──────────┬───────────┘
         │                                      │
         └───────────────┬──────────────────────┘
                         │  *sql.DB  (database/sql estándar)
                         ▼
            ┌────────────────────────┐
            │   Abstract Factory     │
            │  internal/database/    │
            │    factory.go          │
            └────────────┬───────────┘
                         │ lee env vars
          ┌──────────────┼──────────────┬─────────────────┐
          ▼              ▼              ▼                  ▼
   pkg/.../postgres12  postgres18   oracle11           oracle19
   (lib/pq)           (pgx/v5)     (go-ora/v2)        (go-ora/v2)
   go.mod propio       go.mod       go.mod             go.mod
```

---

## Estructura de archivos

```
multiple-db-versions/
│
├── go.mod                          # módulo principal
├── go.work                         # workspace (une todos los sub-módulos)
│
├── cmd/
│   └── api/
│       ├── main.go                 # arranque: provideDB → provideUserRepository → HTTP
│       └── providers.go            # wiring: factory → repositorio concreto
│
├── internal/
│   ├── database/
│   │   └── factory.go              # Abstract Factory interface + resolver por env vars
│   └── users/
│       ├── domain/
│       │   └── user.go             # entidad User + interfaz UserRepository
│       ├── app/
│       │   └── service.go          # UserService (casos de uso)
│       └── infra/
│           ├── http/
│           │   └── handler.go      # UserHandler (entrada HTTP)
│           ├── postgres/
│           │   └── repository.go   # implementación PostgreSQL
│           └── oracle/
│               └── repository.go   # implementación Oracle
│
├── pkg/
│   └── database/
│       ├── postgres/
│       │   ├── v12/
│       │   │   ├── go.mod          # módulo: postgres12  |  driver: lib/pq
│       │   │   └── db.go
│       │   └── v18/
│       │       ├── go.mod          # módulo: postgres18  |  driver: pgx/v5/stdlib
│       │       └── db.go
│       └── oracle/
│           ├── v11/
│           │   ├── go.mod          # módulo: oracle11    |  driver: go-ora/v2
│           │   └── db.go
│           └── v19/
│               ├── go.mod          # módulo: oracle19    |  driver: go-ora/v2
│               └── db.go
│
├── migrations/
│   ├── postgres/
│   │   └── 20260401034955_create_users_table.sql
│   └── oracle/
│       └── 20260401034955_create_users_table.sql
│
└── db-compose.yml                  # PostgreSQL 12/18 + Oracle 11g/19c
```

---

## Diagrama de módulos Go

Cada sub-módulo tiene su propio `go.mod` y descarga sólo sus dependencias. El módulo raíz los referencia mediante directivas `replace` y el `go.work` los une en un único workspace de desarrollo.

```mermaid
graph TD
    root["fa:fa-cube multiple-db-versions\n(go.mod raíz)"]

    subgraph workspace["go.work"]
        root
        pg12["postgres12\npkg/database/postgres/v12/go.mod\n→ github.com/lib/pq"]
        pg18["postgres18\npkg/database/postgres/v18/go.mod\n→ github.com/jackc/pgx/v5"]
        ora11["oracle11\npkg/database/oracle/v11/go.mod\n→ github.com/sijms/go-ora/v2"]
        ora19["oracle19\npkg/database/oracle/v19/go.mod\n→ github.com/sijms/go-ora/v2"]
    end

    root -->|replace| pg12
    root -->|replace| pg18
    root -->|replace| ora11
    root -->|replace| ora19
```

---

## Abstract Factory — diagrama de clases

```mermaid
classDiagram
    class DBFactory {
        <<interface>>
        +Connect(dsn string) sql.DB
    }

    class PostgresV12Factory {
        +Connect(dsn string) sql.DB
    }

    class PostgresV18Factory {
        +Connect(dsn string) sql.DB
    }

    class OracleV11Factory {
        +Connect(dsn string) sql.DB
    }

    class OracleV19Factory {
        +Connect(dsn string) sql.DB
    }

    class FactoryResolver {
        +New(dbType, version string) DBFactory
        +Open() sql.DB, Config
        +ConfigFromEnv() Config
    }

    class Config {
        +Type string
        +Version string
        +DSN string
    }

    DBFactory <|.. PostgresV12Factory : implements
    DBFactory <|.. PostgresV18Factory : implements
    DBFactory <|.. OracleV11Factory   : implements
    DBFactory <|.. OracleV19Factory   : implements

    FactoryResolver ..> DBFactory       : returns
    FactoryResolver ..> Config          : uses
    FactoryResolver ..> PostgresV12Factory : creates
    FactoryResolver ..> PostgresV18Factory : creates
    FactoryResolver ..> OracleV11Factory   : creates
    FactoryResolver ..> OracleV19Factory   : creates

    class UserRepository {
        <<interface>>
        +Save(ctx, user) error
        +FetchAll(ctx) User[]
        +FetchById(ctx, id) User
    }

    class PostgresRepository {
        -db sql.DB
        +Save(ctx, user) error
        +FetchAll(ctx) User[]
        +FetchById(ctx, id) User
    }

    class OracleRepository {
        -db sql.DB
        +Save(ctx, user) error
        +FetchAll(ctx) User[]
        +FetchById(ctx, id) User
    }

    UserRepository <|.. PostgresRepository : implements
    UserRepository <|.. OracleRepository   : implements
```

---

## Flujo de arranque

```mermaid
flowchart TD
    Start([Inicio: go run ./cmd/api]) --> ReadEnv

    ReadEnv["ConfigFromEnv()\nDB_TYPE · DB_VERSION · DB_DSN"]
    ReadEnv --> Validate{¿env vars\ncompletas?}

    Validate -->|No| ErrEnv[("fatal: variable\nno configurada")]
    Validate -->|Sí| ResolveFactory

    ResolveFactory["New(dbType, version)"]
    ResolveFactory --> Switch{DB_TYPE\n+ DB_VERSION}

    Switch -->|postgres v12| F12["pgv12.NewFactory()\ndriver: lib/pq\ndriver name: 'postgres'"]
    Switch -->|postgres v18| F18["pgv18.NewFactory()\ndriver: pgx/v5/stdlib\ndriver name: 'pgx'"]
    Switch -->|oracle v11| F11["orav11.NewFactory()\ndriver: go-ora/v2\ndriver name: 'oracle'"]
    Switch -->|oracle v19| F19["orav19.NewFactory()\ndriver: go-ora/v2\ndriver name: 'oracle'"]
    Switch -->|otro| ErrType[("fatal: tipo/versión\nno soportado")]

    F12 & F18 & F11 & F19 --> Connect["factory.Connect(DSN)\nsql.Open + db.Ping()"]
    Connect --> PingOk{¿Ping OK?}
    PingOk -->|No| ErrConn[("fatal: sin conexión")]
    PingOk -->|Sí| ProvideRepo

    ProvideRepo["provideUserRepository(db, cfg)"]
    ProvideRepo --> RepoSwitch{cfg.Type}
    RepoSwitch -->|postgres| PGRepo["postgres.NewRepository(db)"]
    RepoSwitch -->|oracle| ORARepo["oracle.NewRepository(db)"]

    PGRepo & ORARepo --> Service["app.NewUserService(repo)"]
    Service --> HTTP["http.Server :8080\nPOST /api/v1/users\nGET  /api/v1/users\nGET  /api/v1/users/{id}"]
    HTTP --> Ready("[Listo]")
```

---

## Diagrama de secuencia — POST /users

```mermaid
sequenceDiagram
    actor Client
    participant Handler as UserHandler<br/>(infra/http)
    participant Service as UserService<br/>(app)
    participant Repo as UserRepository<br/>(infra/postgres o oracle)
    participant DB as Base de datos

    Client->>Handler: POST /api/v1/users<br/>{"name","email","password"}
    Handler->>Handler: json.Decode(body)
    Handler->>Service: Create(ctx, CreateUserRequest)
    Service->>Service: construye domain.User
    Service->>Repo: Save(ctx, user)
    Repo->>Repo: genera UUID v4
    Repo->>DB: INSERT INTO users ...
    DB-->>Repo: created_at, updated_at
    Repo-->>Service: nil (user.Id/Timestamps ya asignados)
    Service-->>Handler: *domain.User
    Handler-->>Client: 201 Created<br/>{"id","name","email","created_at","updated_at"}
```

---

## Bases de datos soportadas

| Motor      | Versión | Puerto local | Driver Go           | Imagen Docker                              |
|------------|---------|:------------:|---------------------|--------------------------------------------|
| PostgreSQL | 12      | 5432         | `lib/pq`            | `postgres:12-alpine`                       |
| PostgreSQL | 18      | 5434         | `pgx/v5/stdlib`     | `postgres:18-alpine`                       |
| Oracle     | 11g XE  | 1521         | `go-ora/v2`         | `oracleinanutshell/oracle-xe-11g`          |
| Oracle     | 19c     | 1523         | `go-ora/v2`         | `container-registry.oracle.com/database/free:latest` |

---

## Migraciones automáticas

Las migraciones se aplican **automáticamente al arrancar** la API, antes de levantar el servidor HTTP. No se necesita ningún paso manual ni herramienta externa.

### Cómo funciona

```
migrations/
  migrations.go          ← embed.FS embebe los SQL en el binario
  postgres/
    20260401034955_create_users_table.sql
  oracle/
    20260401034955_create_users_table.sql

internal/database/
  migrate.go             ← runner: parsea -- +goose Up, ejecuta, rastrea versiones
```

El runner (`internal/database/migrate.go`):
1. Crea `schema_migrations` si no existe (usa `IF NOT EXISTS` en PG; captura `ORA-00955` en Oracle)
2. Lee todos los `.sql` de `migrations/{DB_TYPE}/` en orden alfabético
3. Salta los que ya están en `schema_migrations`
4. Extrae el bloque `-- +goose Up` y ejecuta cada sentencia
5. Registra la versión aplicada

Salida en consola:
```
connected to oracle v19
migrate: applied 20260401034955_create_users_table.sql
Local API starting on :8080

# Segunda ejecución:
migrate: skip   20260401034955_create_users_table.sql
```

### SQL por motor

**PostgreSQL** — `UUID` nativo con `pgcrypto`:
```sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE TABLE users (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(100)  NOT NULL,
    email      VARCHAR(255)  NOT NULL UNIQUE,
    password   VARCHAR(255)  NOT NULL,
    created_at TIMESTAMP     NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP     NOT NULL DEFAULT NOW()
);
```

**Oracle** — tipos nativos (`RAW(16)`, `VARCHAR2`, `TIMESTAMP`):
```sql
CREATE TABLE users (
    id         RAW(16)        DEFAULT SYS_GUID() PRIMARY KEY,
    name       VARCHAR2(100)  NOT NULL,
    email      VARCHAR2(255)  NOT NULL UNIQUE,
    password   VARCHAR2(255)  NOT NULL,
    created_at TIMESTAMP DEFAULT SYS_EXTRACT_UTC(SYSTIMESTAMP) NOT NULL,
    updated_at TIMESTAMP DEFAULT SYS_EXTRACT_UTC(SYSTIMESTAMP) NOT NULL
);
```

---

## Cómo levantar la aplicación

### 1. Requisitos

- Go 1.25+
- Docker + Docker Compose

### 2. Levantar las bases de datos

```bash
# Todas las bases de datos a la vez
docker compose -f db-compose.yml up -d

# O sólo la que necesites
docker compose -f db-compose.yml up -d postgres-v12
docker compose -f db-compose.yml up -d postgres-v18
docker compose -f db-compose.yml up -d oracle-v11
docker compose -f db-compose.yml up -d oracle-v19
```

> Oracle 11g puede tardar ~60 s en estar disponible; Oracle 19c puede tardar hasta ~3 min en el primer arranque.

### 3. Descargar dependencias

```bash
go work sync
```

### 4. Correr la API

Elige la combinación que quieras:

```bash
# PostgreSQL 12
DB_TYPE=postgres DB_VERSION=v12 \
DB_DSN="postgres://pguser:pgpass@localhost:5432/usersdb?sslmode=disable" \
go run ./cmd/api

# PostgreSQL 18
DB_TYPE=postgres DB_VERSION=v18 \
DB_DSN="postgres://pguser:pgpass@localhost:5434/usersdb?sslmode=disable" \
go run ./cmd/api

# Oracle 11g XE
DB_TYPE=oracle DB_VERSION=v11 \
DB_DSN="oracle://system:oracle123@localhost:1521/XE" \
go run ./cmd/api

# Oracle 19c Free
DB_TYPE=oracle DB_VERSION=v19 \
DB_DSN="oracle://system:Oracle123@localhost:1523/FREE" \
go run ./cmd/api
```

### 5. Verificar la conexión

Al arrancar, la consola muestra:

```
connected to postgres v12
Local API starting on :8080
```

---

## Variables de entorno

| Variable     | Obligatoria | Valores válidos                          | Descripción                     |
|--------------|:-----------:|------------------------------------------|---------------------------------|
| `DB_TYPE`    | ✓           | `postgres` \| `oracle`                   | Motor de base de datos          |
| `DB_VERSION` | ✓           | `v12` \| `v18` (PG) · `v11` \| `v19` (ORA) | Versión del motor             |
| `DB_DSN`     | ✓           | string de conexión del driver            | URL de conexión                 |

**Formatos de DSN:**

| Combinación    | Formato                                                |
|----------------|--------------------------------------------------------|
| postgres v12   | `postgres://user:pass@host:5432/db?sslmode=disable`   |
| postgres v18   | `postgres://user:pass@host:5434/db?sslmode=disable`   |
| oracle v11     | `oracle://user:pass@host:1521/XE`                     |
| oracle v19     | `oracle://user:pass@host:1523/FREE`                   |

---

## Endpoints

| Método | Ruta                   | Descripción          | Body / Response           |
|--------|------------------------|----------------------|---------------------------|
| `POST` | `/api/v1/users`        | Crear usuario        | `{"name","email","password"}` → `201 User` |
| `GET`  | `/api/v1/users`        | Listar usuarios      | `200 User[]`              |
| `GET`  | `/api/v1/users/{id}`   | Obtener por ID       | `200 User`                |

**Ejemplo — crear usuario:**

```bash
curl -s -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Ana García","email":"ana@example.com","password":"secret"}' | jq .
```

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Ana García",
  "email": "ana@example.com",
  "created_at": "2026-04-01T03:49:55Z",
  "updated_at": "2026-04-01T03:49:55Z"
}
```
