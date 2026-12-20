# KiranaConnect — Database Schema

## 1. Overview

- Database: PostgreSQL 17.
- Database name: Configured through `DB_NAME`.
- Database driver: `github.com/jackc/pgx/v5/stdlib`.
- Connection management: Go `database/sql`.
- Migration directory: Configured through `MIGRATIONS_DIR`.
- Default migration directory: `internal/migrations`.
- Source: PostgreSQL migration files and Go migration runner.
- Status: PostgreSQL schema verified locally on 2026-12-12.

All business tables use native PostgreSQL UUID primary keys with
`gen_random_uuid()` as the default value.

UUIDs can be queried directly without binary conversion functions.

All foreign keys use `ON DELETE RESTRICT`, which prevents deleting
parent records while dependent records exist.

Timestamps use `TIMESTAMPTZ` to represent absolute instants; display depends on session timezone. Part 03 configures local PostgreSQL SQL display to Asia/Kolkata and returns grocery timestamps from the API in UTC (RFC 3339). This does not change stored instants or column types.

Status and revocation reason fields use VARCHAR columns with CHECK
constraints.

## 2. Table Inventory

| Table | Purpose |
|---|---|
| `users` | Shared account identity and credentials |
| `customers` | Customer profile and status |
| `vendors` | Vendor business details and verification |
| `shops` | Shops belonging to vendors |
| `grocery_list` | Personal grocery items belonging to users |
| `sessions` | Login sessions and expiration |
| `refresh_tokens` | Hashed refresh tokens and rotation history |
| `schema_migrations` | Applied migration versions and checksums |

The grocery_list table represents personal grocery lists, not
marketplace product inventory.

## 3. Relationships

```mermaid
erDiagram
    USERS ||--o| CUSTOMERS : has
    USERS ||--o| VENDORS : has
    VENDORS ||--o{ SHOPS : owns
    USERS ||--o{ GROCERY_LIST : owns
    USERS ||--o{ SESSIONS : has
    USERS ||--o{ REFRESH_TOKENS : has
    SESSIONS ||--o{ REFRESH_TOKENS : contains
```

- A user may have zero or one customer profile.
- A user may have zero or one vendor profile.
- The database allows a user to have both profiles.
- A vendor may own multiple shops.
- A user may have multiple grocery items and sessions.
- A session may contain multiple refresh token records due to rotation.
- The schema_migrations table is independent of business tables.

## 4. Table Definitions

The following definitions describe the implemented PostgreSQL
migration files.

Verified against the final local PostgreSQL schema and migration files; see Part 02 report for test limits.

Nullable indicates whether SQL NULL is allowed.

A dash in the Default column means no explicit default is defined.

### 4.1 users

Stores account information. Passwords are stored as hashes,
not plaintext.

| Column | Type | Nullable | Default / Behavior |
|---|---|---|---|
| id | UUID | No | gen_random_uuid() |
| name | VARCHAR(100) | No | — |
| email | VARCHAR(255) | No | — |
| phone | VARCHAR(15) | No | — |
| password_hash | VARCHAR(255) | No | — |
| status | VARCHAR(10) | No | active |
| created_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP; trigger updated |

Constraints:

- Primary key: id.
- Unique keys: email, phone.
- Email must equal LOWER(email); application normalizes email.
- Allowed status values: active, inactive.
- Account deactivation is supported without deleting records.

Trigger:

- trg_users_updated_at.

### 4.2 customers

Stores customer profiles linked to existing users.

| Column | Type | Nullable | Default / Behavior |
|---|---|---|---|
| id | UUID | No | gen_random_uuid() |
| user_id | UUID | No | — |
| status | VARCHAR(10) | No | active |
| created_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP; trigger updated |

Constraints:

- Primary key: id.
- Unique key: user_id.
- Foreign key: user_id → users.id.
- Delete behavior: RESTRICT.
- Allowed status values: active, inactive.
- One customer profile per user.

The UNIQUE constraint automatically creates an index on user_id.

Trigger:

- trg_customers_updated_at.

### 4.3 vendors

Stores vendor business information and approval status.

| Column | Type | Nullable | Default / Behavior |
|---|---|---|---|
| id | UUID | No | gen_random_uuid() |
| user_id | UUID | No | — |
| business_name | VARCHAR(150) | No | — |
| gst_number | VARCHAR(15) | Yes | NULL |
| verification_status | VARCHAR(10) | No | pending |
| status | VARCHAR(10) | No | inactive |
| created_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP; trigger updated |

Constraints:

- Primary key: id.
- Unique keys: user_id, gst_number.
- Foreign key: user_id → users.id.
- Delete behavior: RESTRICT.
- Verification statuses: pending, approved, rejected.
- Operational statuses: active, inactive.
- Multiple NULL GST values are allowed.

Verification status and operational status are independent.

The application must enforce vendor approval and activation rules.

Trigger:

- trg_vendors_updated_at.

### 4.4 shops

Stores shop information, addresses and optional coordinates.

| Column | Type | Nullable | Default / Behavior |
|---|---|---|---|
| id | UUID | No | gen_random_uuid() |
| vendor_id | UUID | No | — |
| name | VARCHAR(150) | No | — |
| description | TEXT | Yes | NULL |
| phone | VARCHAR(15) | No | — |
| address | TEXT | No | — |
| city | VARCHAR(100) | No | — |
| state | VARCHAR(100) | No | — |
| pincode | VARCHAR(6) | No | — |
| latitude | DECIMAL(10,7) | Yes | NULL |
| longitude | DECIMAL(10,7) | Yes | NULL |
| status | VARCHAR(10) | No | inactive |
| created_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP; trigger updated |

Constraints:

- Primary key: id.
- Foreign key: vendor_id → vendors.id.
- Delete behavior: RESTRICT.
- Allowed status values: active, inactive.

Indexes:

- idx_shops_vendor_id on vendor_id.

Trigger:

- trg_shops_updated_at.

Shop ownership checks must be enforced in the application.

PostGIS integration is planned for future location-based features.
It is not currently implemented.

### 4.5 grocery_list

Stores personal grocery items owned by users.

| Column | Type | Nullable | Default / Behavior |
|---|---|---|---|
| id | UUID | No | gen_random_uuid() |
| user_id | UUID | No | — |
| item_name | VARCHAR(255) | No | — |
| quantity | INT | No | — |
| price | INT | No | 0 |
| category | VARCHAR(100) | No | — |
| added_date | TIMESTAMPTZ | No | CURRENT_TIMESTAMP |

Constraints:

- Primary key: id.
- Foreign key: fk_grocery_user.
- Relationship: user_id → users.id.
- Delete behavior: RESTRICT.

Indexes:

- idx_grocery_list_user_id on user_id.

CHECK constraints enforce quantity > 0 and price >= 0.

The application/API convention is INR paise (100 paise = INR 1); `price` remains INT and the database itself does not encode currency or unit. Existing values entered as rupees must be explicitly converted or otherwise dispositioned before reuse. No bulk data conversion or migration was added in Part 03.

### 4.6 sessions

Stores login sessions.

Each session can expire or be revoked independently of other sessions.

| Column | Type | Nullable | Default / Behavior |
|---|---|---|---|
| id | UUID | No | gen_random_uuid() |
| user_id | UUID | No | — |
| revocation_reason | VARCHAR(20) | Yes | NULL |
| revoked_at | TIMESTAMPTZ | Yes | NULL |
| created_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP |
| expires_at | TIMESTAMPTZ | No | — |

Constraints:

- Primary key: id.
- Foreign key: user_id → users.id.
- Delete behavior: RESTRICT.
- Allowed revocation reasons: logout, compromised, admin.
- UNIQUE (id, user_id) supports the refresh token composite foreign key.
- CHECK (expires_at > created_at).

Indexes:

- idx_sessions_user_id on user_id.

The expires_at column stores the session expiration deadline.

Expiration and revocation rules are enforced by application logic.

### 4.7 refresh_tokens

Stores hashed refresh tokens and token lifecycle information.

Raw refresh tokens must never be stored in this table.

| Column | Type | Nullable | Default / Behavior |
|---|---|---|---|
| id | UUID | No | gen_random_uuid() |
| user_id | UUID | No | — |
| session_id | UUID | No | — |
| token_hash | BYTEA | No | — |
| revocation_reason | VARCHAR(20) | Yes | NULL |
| revoked_at | TIMESTAMPTZ | Yes | NULL |
| created_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP |
| expires_at | TIMESTAMPTZ | No | — |

Constraints:

- Primary key: id.
- Unique key: token_hash.
- token_hash must contain exactly 32 bytes.
- Foreign key: user_id → users.id.
- Composite foreign key: (session_id, user_id) → sessions(id, user_id), ensuring matching owners.
- CHECK (expires_at > created_at).
- Delete behavior: RESTRICT.
- Allowed revocation reasons: logout, rotation, compromised.

Indexes:

- idx_refresh_tokens_session_id on session_id.
- idx_refresh_tokens_user_id on user_id.

SHA-256 produces a 32-byte binary hash.

The BYTEA column stores this binary hash, while the CHECK
constraint enforces its expected length.

Refresh token rotation retains previous token records for
reuse detection.

Expiration, revocation and rotation rules are enforced by
application logic.

### 4.8 schema_migrations

Tracks successfully applied database migrations.

| Column | Type | Nullable | Default / Behavior |
|---|---|---|---|
| version | VARCHAR(50) | No | — |
| checksum | VARCHAR(64) | No | — |
| applied_at | TIMESTAMPTZ | No | CURRENT_TIMESTAMP |

Constraints:

- Primary key: version.
- No foreign keys.

The checksum column stores the hexadecimal SHA-256 checksum
of the migration file.

SHA-256 produces a 64-character hexadecimal representation.

The migration SQL and its tracking record are committed
within the same database transaction.

If migration execution or tracking insertion fails before
commit, the transaction is rolled back.

The previous MySQL migration history is not reused by the
new PostgreSQL database.

MySQL-to-PostgreSQL data transfer is outside the current
development migration scope.

## 5. Database Triggers

PostgreSQL uses a reusable trigger function to automatically
maintain updated_at timestamps.

Function:

- set_updated_at()

The function assigns CURRENT_TIMESTAMP to NEW.updated_at
before an updated row is saved.

Registered triggers:

| Trigger | Table |
|---|---|
| trg_users_updated_at | users |
| trg_customers_updated_at | customers |
| trg_vendors_updated_at | vendors |
| trg_shops_updated_at | shops |

All four triggers execute BEFORE UPDATE FOR EACH ROW.

Benefits:

- Automatic timestamp maintenance.
- No repeated timestamp logic in repository queries.
- One reusable trigger function.
- Consistent timestamp handling across tables.

CURRENT_TIMESTAMP represents the current transaction's
start time in PostgreSQL.

## 6. Migration Files

Migration directory:

`internal/migrations`

| Version | Filename | Purpose |
|---|---|---|
| 001 | 001_create_users_table.up.sql | Create users |
| 002 | 002_create_grocery_list_table.up.sql | Create grocery lists |
| 003 | 003_create_customers_table.up.sql | Create customers |
| 004 | 004_create_vendors_table.up.sql | Create vendors |
| 005 | 005_create_shops_table.up.sql | Create shops |
| 006 | 006_create_sessions_table.up.sql | Create sessions |
| 007 | 007_create_refresh_tokens_table.up.sql | Create refresh tokens |
| 008 | 008_create_updated_at_triggers.up.sql | Create timestamp triggers |

The schema_migrations table is initialized by the Go
migration runner rather than a separate SQL migration file.

## 7. Migration Runner

Location:

`migrations/migration.go`

The migration runner executes during application startup,
before the API server starts accepting requests.

### 7.1 Migration Execution Flow

1. Create a migration context with a timeout.
2. Load migration files from the configured directory.
3. Validate migration filenames and file contents.
4. Calculate SHA-256 checksums.
5. Acquire a dedicated database connection.
6. Acquire a PostgreSQL advisory lock.
7. Initialize the schema_migrations table.
8. Fetch applied migration versions and checksums.
9. Sort migration files by version.
10. Validate migration history.
11. Collect pending migrations.
12. Execute pending migrations transactionally.
13. Record each successful migration and checksum.
14. Release the advisory lock.
15. Return the connection to the pool.
16. Return success or errors to the caller.

The API server must not start if migration execution
returns an error.

### 7.2 Migration Validation

The migration runner rejects:

- Empty migration directory configuration.
- Nonexistent migration directories.
- Paths that are not directories.
- Directories containing no migration files.
- Invalid migration filenames.
- Invalid version numbers.
- Duplicate migration versions.
- Empty or whitespace-only migration files.
- Skipped migration versions.
- Out-of-order migration execution.
- Modified previously applied migration files.
- Missing previously applied migration files.

Migration versions must contain exactly three numeric digits.

Supported versions: 001 through 999.

Versions must be sequential without gaps.

Comment-only SQL files are not currently rejected automatically.

### 7.3 Checksum Validation

Every migration file receives a SHA-256 checksum.

Before applying pending migrations, the runner compares
previously applied checksums against the stored checksums.

A mismatch causes migration execution to stop.

The migration file is checked again before executing its SQL
to detect modifications made after initial loading.

Git line-ending configuration:

```text
internal/migrations/*.sql text eol=lf
```

LF line endings maintain consistent file checksums across
Windows and Linux environments.

### 7.4 Transactional Migration Execution

Every pending migration is executed in its own transaction.

The transaction contains:

1. Migration SQL execution.
2. Insertion of the migration version and checksum.
3. Transaction commit.

If an operation fails before commit, the transaction is
rolled back.

PostgreSQL supports transactional execution of the schema
operations used by our current migration files.

A failed migration does not roll back earlier migrations
that have already committed successfully.

Some PostgreSQL operations cannot execute inside a
transaction and require a separately reviewed migration strategy.

### 7.5 Advisory Locking

The migration runner uses PostgreSQL session-level
advisory locks to prevent concurrent migration execution
by cooperating application instances.

Lock key:

`1711001`

Lock acquisition:

```sql
SELECT pg_try_advisory_lock($1);
```

Lock release:

```sql
SELECT pg_advisory_unlock($1);
```

The same dedicated database connection is used throughout
the migration process.

If another application instance holds the lock, the
current migration runner returns an error immediately.

If the connection's lock state becomes uncertain,
the connection is discarded rather than reused.

Advisory locks do not prevent unrelated database clients
from manually modifying the schema.

### 7.6 Timeouts

| Configuration | Value |
|---|---|
| migrationTimeout | 5 minutes |
| cleanupTimeout | 5 seconds |

An independent cleanup context is used for advisory lock
release.

This allows cleanup to execute even if the main migration
context has expired.

These timeouts are currently defined as Go constants.

### 7.7 Error Handling

The migration package follows these error-handling rules:

- Return errors to the caller.
- Do not terminate the application inside helper functions.
- Use fmt.Errorf with %w to preserve underlying errors.
- Use errors.Join to preserve multiple failures.
- Handle transaction rollback errors.
- Handle database row iteration and cleanup errors.
- Handle advisory lock acquisition and release errors.
- Handle connection discard and cleanup errors.
- Ignore only explicitly expected errors, such as
  sql.ErrTxDone after a completed transaction.
- Log overall migration success only after RunMigrations
  returns successfully.

Application startup failure is handled in main.go.

### 7.8 Database Query Optimization

Applied migration versions and checksums are loaded using
a single database query.

```sql
SELECT version, checksum
FROM schema_migrations;
```

The records are stored in a Go map.

Migration validation uses this map instead of executing
a separate database query for every migration.

This reduces database round trips and improves startup
efficiency.

## 8. Migration Safety Rules

- Never modify an already-applied migration.
- Never delete an already-applied migration.
- Use a new migration for every released schema change.
- Always use sequential migration versions.
- Maintain LF line endings.
- Review migration SQL before merging.
- Test migrations before deploying.
- Back up important databases before risky schema changes.
- Never manually change stored checksums to bypass validation.
- Keep migration files limited to operations compatible with
  the runner's transaction strategy.

Do not include explicit transaction-control commands such as:

```sql
BEGIN;
COMMIT;
ROLLBACK;
```

The Go migration runner already manages transactions.

BEGIN ... END blocks inside PostgreSQL PL/pgSQL functions
are allowed because they define procedural code blocks,
not standalone transaction boundaries.

These transaction-control restrictions are enforced through
developer review and documentation, not automatic SQL parsing.

## 9. Database Configuration

The PostgreSQL database is configured using environment variables.

| Variable | Purpose |
|---|---|
| DB_HOST | Database hostname |
| DB_PORT | Database port |
| DB_NAME | Database name |
| DB_USER | Database username |
| DB_PASSWORD | Database password |
| MIGRATIONS_DIR | Migration directory |
| DB_SSL_MODE | PostgreSQL SSL mode; disable for local development |

PostgreSQL default port: 5432.

When running the application inside Docker:

```env
DB_HOST=postgres
DB_PORT=5432
MIGRATIONS_DIR=internal/migrations
```

When running the Go application directly on the host:

```env
DB_HOST=localhost
DB_PORT=5432
MIGRATIONS_DIR=internal/migrations
```

Actual credentials must be stored outside source control.

Current database connection pool configuration:

| Setting | Value |
|---|---|
| Maximum open connections | 20 |
| Maximum idle connections | 10 |
| Maximum connection lifetime | 1 hour |

The current PostgreSQL connection uses sslmode=disable
for local development.

Production TLS configuration is pending.

Required credentials and JWT secret length are validated. Additional duration/port validation and production configuration remain for review.

## 10. Docker Configuration

Database image:

`postgres:17`

Local development timezone startup option in Compose: `command: ["postgres", "-c", "timezone=Asia/Kolkata"]`. Uses the same PostgreSQL image and named volume. Verified on 2026-12-18 with SHOW timezone and NOW().

Database container:

`postgres`

Persistent volume:

`postgres_data`

Volume mount:

`/var/lib/postgresql/data`

Host port mapping:

`127.0.0.1:5432:5432`

The PostgreSQL database port is restricted to localhost
for local development.

The application communicates with PostgreSQL using the
Docker service hostname postgres.

The PostgreSQL volume is independent of the previous
MySQL volume.

Compose PostgreSQL healthcheck and app dependency readiness were exercised in the fresh local startup. Use `docker compose --env-file .env.docker up -d --build`.

## 11. Database Verification

Connect to PostgreSQL using Docker:

```powershell
docker exec -it postgres psql -U <DB_USER> -d <DB_NAME>
```

Replace the placeholders with the configured database
username and database name.

List all tables:

```sql
\dt
```

Inspect table structures:

```sql
\d+ users
\d+ customers
\d+ vendors
\d+ shops
\d+ grocery_list
\d+ sessions
\d+ refresh_tokens
\d+ schema_migrations
```

Inspect applied migrations:

```sql
SELECT version, checksum, applied_at
FROM schema_migrations
ORDER BY version;
```

Inspect indexes:

```sql
SELECT tablename, indexname, indexdef
FROM pg_indexes
WHERE schemaname = 'public'
ORDER BY tablename, indexname;
```

Inspect triggers:

```sql
SELECT
    event_object_table,
    trigger_name,
    action_timing,
    event_manipulation
FROM information_schema.triggers
WHERE trigger_schema = 'public'
ORDER BY event_object_table, trigger_name;
```

Inspect the timestamp trigger function:

```sql
\df+ set_updated_at
```

These commands inspect schema and migration metadata.

Do not include credentials, password hashes, refresh token
hashes or customer data in documentation.

## 12. Testing and Verification Status

Verified 2026-12-12: fresh PostgreSQL initialization, all eight migrations, schema and constraints, four timestamp triggers, repeat startup, transaction rollback and interrupted migration recovery, checksum/missing-file rejection and advisory lock contention simulated with a manual session. Go build, uncached tests and vet passed. Core REST integration exercised on PostgreSQL. See [Part 02 report](features/02-safe-migrations.md) for exact results and gaps. Mock tests alone do not establish actual database behavior. Historical MySQL upgrade, simultaneous actual runners, automated isolated API testing and production environment validation are not established.

## 13. Future Improvements

The following improvements are not currently implemented:

- PostGIS integration for nearby shop discovery.
- Geospatial indexes and location-based queries.
- Coordinate range validation.
- Session and token expiration indexes based on actual query plans.
- Session and token retention and cleanup policies.
- Verify timezone behavior in future deployment environments and format client timestamps in local time (local Compose and grocery API convention verified in Part 03).
- Vendor approval and activation rules.
- Account deletion and deactivation policies.
- Production database TLS configuration.
- Secure database credential configuration.
- Configurable migration timeouts.
- Separate development, testing, staging and production
  database environments.
- Backup and recovery procedures.

## 14. Maintenance

Update this document whenever a migration changes:

- A table.
- A column.
- A data type.
- A constraint.
- An index.
- A relationship.
- A trigger.
- Migration runner behaviour.

Always verify the actual PostgreSQL database schema rather
than assuming the migration files match the running database.

Related documents:

- [Project State](PROJECT_STATE.md)
- [Roadmap](ROADMAP.md)
- [Authentication](features/authentication.md)
- [Session Authentication Decision](decisions/001-session-authentication.md)

## 15. Foundation Task Status

Part 01 established the MySQL baseline. Part 02 replaces it with PostgreSQL for fresh development installations; merged via PR #20 and completed for progression with documented limitations. See [Part 02 report](features/02-safe-migrations.md). Historical MySQL data transfer is not supported by this runner.

Part 03 (2026-12-19): no schema or migration changes. Isolated PostgreSQL repeated all eight migrations; UTC/IST and integer paise behavior verified, unchanged profile PATCH accepted. All 15 isolated acceptance checks passed, including unchanged grocery updates, cross-user ownership and data integrity; see [Part 03 report](features/03-api-conventions.md) for details.
