# Part 02 — Safe migrations and PostgreSQL development baseline

Date: 2026-12-12.
Status: Completed for progression with documented limitations.
Pull request: #20 (Successfully merged into main).
Feature branch: `feature/02-postgresql-migration` (deleted locally).
Feature commit: `5b23efb`.
Merge commit: `1118b06`.
CI checks: All 6 passed.
Current branch: `main`.
Next milestone: Part 03 — Finish API conventions and fix functional errors.

## Scope and decision
KiranaConnect remains a Go/Gin modular monolith. Replace MySQL with PostgreSQL 17 for transactional schema changes, native UUIDs and future geospatial learning. PostGIS is not installed. No React work in this part. Existing REST routes remain unchanged; personal groceries are not shop inventory. No MySQL data transfer or in-place upgrade is supported in this development transition. Developer authorized recreation of the disposable PostgreSQL volume; never apply this reset to valuable databases. The historical MySQL audit remains a dated snapshot.

## Changes by area
| Area | Changes |
|---|---|
| `internal/migrations/` | 001–008 PostgreSQL migrations; native UUID, TIMESTAMPTZ, VARCHAR checks, mandatory creation/update timestamps, positive quantity, nonnegative price, lower-case email, session/token expiry checks, composite session-owner FK, 32-byte unique BYTEA token hash, FK indexes and four update triggers. |
| `migrations/migration.go` | Sequential version/file validation, SHA-256 history, dedicated connection with advisory lock 1711001, five-minute operation timeout and independent five-second cleanup, atomic SQL/history transactions, fail-fast errors, connection discard when lock state uncertain. |
| `internal/config/`, `internal/database/` | Optional `.env.local`, process overrides, required credentials and JWT secret validation, pgx stdlib with URL DSN and configurable SSL mode, ping and cleanup error propagation. Pool 20 open/10 idle/1h lifetime. |
| `internal/repo/`, `internal/service/`, `internal/infra/` | Native UUID and PostgreSQL placeholders, explicit scan columns, context-aware queries, RETURNING, error wrapping and rollback/cleanup error handling. Refresh rotation uses clock_timestamp() for actual expiry check after lock wait. |
| `internal/handler/`, `internal/apperrors/` | Duplicate email/phone mapped to conflict errors; user update not-found handled. Email lowercased on insert/update/lookup. |
| `cmd/server/main.go` | Startup error propagation; signal-driven HTTP shutdown and pool cleanup. |
| `docker-compose.yaml`, `Dockerfile`, `.dockerignore`, `.gitattributes`, `.env.example` | PostgreSQL readiness, persistent volume, app non-root user configured, LF SQL files, secret exclusion and separate local/container environment. |
| `api/graph/schema.resolvers.go`, `pkg/utils/uuid.go`, `go.mod`, `go.sum` | Disabled grocery GraphQL resolvers explicitly; removed obsolete binary UUID helper and MySQL driver; added pgx. |
| Tests | Added migration, config, database, transaction-manager, session and refresh repository tests; updated user/grocery repositories, services and handlers. |

## Local setup (no secrets)
Copy `.env.example` to `.env.local` and `.env.docker` if absent; fill required DB credentials and a secure random JWT secret privately. Use DB_HOST=localhost for host Go and DB_HOST=postgres for Compose; DB_PORT=5432, APP_PORT=1711, DB_SSL_MODE=disable only for local development. Use the same DB credentials in both files. Process environment overrides `.env.local`. Do not commit real environment files. Compose injects `.env.docker` into app; its CLI interpolation also uses that file.

```powershell
docker compose --env-file .env.docker up -d --build
docker compose --env-file .env.docker ps
docker compose --env-file .env.docker logs app
```
Swagger: http://localhost:1711/swagger/index.html when enabled. Host-only Go mode: stop app container, leave PostgreSQL running, run `go run ./cmd/server` from repository root. Stop containers with `docker compose --env-file .env.docker stop` to retain data. Never routinely delete volumes. Fresh PostgreSQL initialization uses POSTGRES_* values; changing env password alone does not change an existing DB password.

## Migration safety and recovery
After this baseline is released, never edit/delete applied migration files; append sequential migrations. The runner refuses missing, altered, gapped or out-of-order history and competing advisory locks. It does not automatically migrate MySQL or reconcile unknown historical databases. Use a separate PostgreSQL database for fresh installs. If valuable MySQL data exists, preserve it, take and verify a backup, plan schema mapping and export/import, validate counts and constraints and rehearse rollback before cutover. For PostgreSQL checksum failure restore the exact applied file from trusted Git history and investigate; do not manually edit recorded checksums. For a failed pending transactional migration correct the unapplied file and retry; prior committed migrations remain. Do not include transaction-control statements in migration SQL; comment-only files are not automatically rejected. The old MySQL release/database would be required for rollback to MySQL, not a downgrade of the PostgreSQL volume.

## Verified evidence
- 2026-12-12 final `go build ./...`, `go test -count=1 ./...` (13 tested packages), `go vet ./...` passed; `git diff --check` showed line-ending warnings only for tracked files. Staged check still needed for new files.
- Real isolated PostgreSQL migration DB: fresh initialization; intentionally failing SQL rolled back schema and tracking row; corrected retry succeeded; manual competing advisory lock refused startup; release allowed startup; modified/missing applied file rejected; backend termination during pending migration rolled it back and retry succeeded. Earlier committed migration history survived. Temporary migration DB removed. Two actual runners and populated business-data survival not specifically demonstrated.
- Final fresh Compose build/start with PostgreSQL 17: eight migration rows and eight tables; restart skipped applied migrations; graceful HTTP shutdown logged; Swagger browser opened. Database schema and four triggers inspected.
- Direct SQL rejected uppercase email, duplicate email/phone/hash, invalid status, NULL mandatory timestamp, invalid quantity/price, invalid session/token expiry, incorrect token/session owner, incorrect hash length and restricted parent deletion. Valid rows inserted and all four update triggers returned true. Temporary SQL fixtures deleted transactionally; zero users and eight migrations verified before API tests.
- Swagger: two registrations returned 201; duplicate email conflict body; lowercase email verified by profile; login A/B reported success; profile update success; grocery create/list/get/update/read-back/delete success; cross-user GET returned GROCERY_NOT_FOUND. Refresh rotation reported success; old and replacement refresh tokens rejected after reuse; access token rejected with INVALID_SESSION. Logout success; subsequent access rejected with UNAUTHORIZED (not proof of immediate session-specific invalidation). Some HTTP status codes were expected but only response bodies or developer confirmation were supplied.

## Remaining checks and limitations
- Duplicate phone HTTP conflict skipped (database constraint and handler tests passed); profile conflict/no-op updates, invalid/missing UUID and cross-user write cases not repeated on PostgreSQL. Part 03 owns contract review; historical MySQL evidence is not PostgreSQL proof.
- Refresh after logout was requested but not reported; immediate logout-specific invalidation inconclusive. Deterministic auth lock contention, expiry boundaries, JWT/middleware negatives, real auth rollback and automated isolated API regression remain for Part 04. API test accounts/sessions remain unless separately cleaned.
- PostgreSQL fresh-only path chosen; historical MySQL upgrade is unsupported. Separate staging/production provisioning, TLS, backup/restore drills and fully automated isolated test setup remain pending. Local env separation implemented; actual build-context secret exclusion inferred from ignore rules, not independently inspected. Non-root configuration exists; runtime UID not checked.
- Historical env files found in Git history; developer reported rotating DB password and JWT secret and removing old `.env`. Confirm old values are invalid everywhere, including any other deployments, before public release; history was not rewritten and other secret locations have not been comprehensively scanned.
- OpenAPI route parity passes; inspect and update conflict/not-found response definitions in `api/swagger.yaml` before PR if absent. README current setup not supplied; check for misleading MySQL/GraphQL instructions. No complete final source diff or remote CI review yet.

## Handoff
Part 03 — Finish API conventions and fix functional errors, after PR review/merge and explicit disposition of outstanding Part 02 acceptance items. Do not mark the roadmap checkbox complete until then. Provide ROADMAP.md, PROJECT_STATE.md, this report, database-schema.md, dependency-map.md, authentication.md and openapi-swagger.md, plus relevant code/spec. Never include private env files or tokens.
