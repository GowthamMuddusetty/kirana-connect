# KiranaConnect — Project State

Last updated: 2026-12-20
Current milestone: Part 04 — Automated authentication and session tests (verified locally; PR/CI/merge pending).
Roadmap: V3.0, with PostgreSQL scope corrections.
Working branch: `feature/04-auth-tests` (branched from `main` at `85bd460`).
Part 01: Completed and merged via PR #18.
Part 02: Completed for progression with documented limitations (PR #20, feature `5b23efb`, merge `1118b06`, 6 CI checks passed).
Part 03: Completed and merged via PR #21 (feature `6211a00`, merge `61a1682`, all 6 CI checks passed as developer-reported).
Part 04: Implemented and verified locally on `feature/04-auth-tests`; PR/CI/merge pending.

> Living document. Actual repository and test evidence take priority. See [Part 02 report](features/02-safe-migrations.md), [Part 03 report](features/03-api-conventions.md), and [Part 04 report](features/04-auth-tests.md) for current evidence; historical manual tests below are kept separate from automated evidence.

## 1. Project purpose

KiranaConnect is a hyperlocal grocery marketplace for small shops and nearby customers. Vendors list groceries, customers place orders, and shop staff deliver them. Administrators manage platform access and vendor verification.

The learning goal is to build a production-oriented full-stack application while understanding backend engineering, system design, security, testing and deployment through practical examples.

## 2. Current technology and local setup

| Area | Current state |
|---|---|
| Backend | Go, Gin, REST APIs, `database/sql`, layered handler/service/repository architecture |
| Go module | `github.com/GowthamMuddusetty/kirana-connect` |
| Database | PostgreSQL 17, database `kirana` (isolated test container `kirana-test-postgres` on port `5433`) |
| Local environment | Windows, PowerShell, Docker Desktop; `D:\kirana-connect\backend\kirana-connect`; `CGO_ENABLED=0` |
| Local API | `http://localhost:1711/api/v1` |
| API testing | Swagger UI, cURL, Hoppscotch (historical), PowerShell and PostgreSQL queries |
| Version control | Git and GitHub; feature branches and pull requests |
| Frontend | React + TypeScript + Vite planned; no completed UI reported |
| Future infrastructure | Redis, Kafka, gRPC, Kubernetes and GCP; not yet implemented |

## 3. Completed implementation

### Core authentication and session management

- [x] Registration and bcrypt password hashing.
- [x] Login with active-user validation.
- [x] Short-lived JWT access tokens, with signature, algorithm, expiry and token-type validation.
- [x] Random opaque refresh tokens; only SHA-256 hashes stored in PostgreSQL.
- [x] Unique session per successful login; multiple independent sessions per user.
- [x] Refresh token rotation with old-token revocation and conditional SQL updates.
- [x] Refresh token reuse detection; revoke the associated session and remaining refresh tokens when a rotated token is reused.
- [x] Pessimistic row-level locking (`SELECT ... FOR UPDATE`) on the session during rotation, logout and reuse-related revocation.
- [x] Atomic transactions for session creation, token rotation and session revocation.
- [x] Idempotent logout.
- [x] Sliding refresh token expiration (7 days by default).
- [x] Absolute session expiration (30 days by default).
- [x] Refresh token expiry capped at the session expiry during login and rotation.
- [x] Access JWT contains `session_id`; middleware checks session ownership, expiry and revocation, plus user status.
- [x] Session checks reject revoked/expired/wrong-owner sessions and inactive users (automated unit + real PostgreSQL integration verified in Part 04).
- [x] Login transaction error handling: return error without tokens when session/refresh/commit fails (automated unit verified in Part 04).

### Other existing backend work

- [x] REST API versioning with `/api/v1`.
- [x] Dependency injection and a service-level transaction manager for authentication.
- [x] User profile and personal grocery list routes exist.
- [x] Grocery list `GetAll()` and `GetByID()` use explicit columns, native UUIDs and owner filters.
- [x] Initial customer, vendor and shop tables exist. Their marketplace workflows are not implemented in the audited code.

### API documentation and foundation (Parts 01–03)

- [x] F0.2 OpenAPI 3.0.3 and Swagger UI covering 11 operations across Authentication, Users and Groceries.
- [x] Part 01 baseline merged via PR #18.
- [x] Part 02 PostgreSQL 17 migration & safe runner merged via PR #20.
- [x] Part 03 API conventions (72-byte password bound, normalization, strict JSON, Request IDs, paise/UTC, duplicate 409, unchanged PATCH 200) merged via PR #21.
- [ ] Hoppscotch import and complete runtime contract tests remain pending.

### Part 04 automated authentication and session tests (verified locally; PR pending)

- [x] `pkg/jwt/jwt_test.go`: JWT algorithm/type/expiry/iat/claims/secret and refresh token randomness/SHA-256 tests.
- [x] `internal/middleware/auth_test.go`: AuthMiddleware success and 15 failure cases (header, JWT, claims, session state/owner, inactive/missing user, DB errors).
- [x] `internal/service/user/service_test.go`: Added login inactive/tx-failure, refresh rotation/cap/expiry/logout/reuse/owner/rollback, and logout idempotency unit tests.
- [x] `internal/service/user/auth_integration_test.go` (`//go:build integration`): Isolated PostgreSQL 17 suite passing all 8 tests, including deterministic `pg_stat_activity` `FOR UPDATE` lock wait, rollback/recovery, composite FK (`23503`), session isolation, immediate invalidation, and concurrent refresh/logout.
- [ ] Go `-race` detector run pending (Windows host has `CGO_ENABLED=0`).
- [ ] PR, CI checks, and merge for `feature/04-auth-tests` pending.
- See [Part 04 report](features/04-auth-tests.md).

## 4. Authentication rules to preserve

| Rule | Behaviour |
|---|---|
| Access token | 15 minutes by default; used for protected APIs |
| Refresh token | 7 days by default; successful rotation replaces the old token |
| Absolute session lifetime | 30 days by default; never extended by rotation |
| Token reuse | Rotated token reused: reject and revoke its session as `compromised` if not already revoked |
| Concurrent refresh | At most one successful rotation of the same token; another request may trigger reuse detection |
| Logout | Revoke only the associated session and its remaining refresh tokens; repeated/unknown-token logout returns success |
| Revocation reasons | Refresh token: `rotation`, `logout`, `compromised`; session: `logout`, `compromised`, `admin` |
| Expiration | Normal expiry is not itself evidence of compromise |
| Protected API | Reject a revoked, expired, missing or wrong-owner session even when JWT is otherwise valid |

Important trade-offs and risks:

- A legitimate duplicate refresh request can look like token theft. The React client must coordinate refresh requests within and across tabs (Part 06).
- `GenerateAccessToken` does not reject non-positive `JWTAccessExpiry` durations (`<= 0`).
- `Logout` and `revokeSessionOnReuse` rely on the DB composite FK `(session_id, user_id)` rather than also checking `session.UserID == token.UserID` in Go.
- Current logout design permits old rotated or expired refresh tokens to revoke their associated session; review before public release (Part 09).
- Immediate invalidation applies to new authorization checks after revocation commits. Already-authorized in-flight requests may still finish.

## 5. Database baseline

Database: `kirana` (PostgreSQL 17). Native UUIDs, 32-byte BYTEA refresh hashes, TIMESTAMPTZ timestamps. Migrations `001`–`008` unchanged in Part 04. See [schema](database-schema.md) and [Part 02 report](features/02-safe-migrations.md).

## 6. Current API inventory

11 operations under `/api/v1`:
- `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout` (public)
- `GET /users/me`, `PATCH /users/me` (Bearer)
- `GET /groceries`, `POST /groceries`, `GET /groceries/:id`, `PATCH /groceries/:id`, `DELETE /groceries/:id` (Bearer)

No API contract changes in Part 04. See [Part 03 report](features/03-api-conventions.md).

## 7. Important source and test files

| File / directory | Responsibility |
|---|---|
| `api/swagger.yaml` | OpenAPI 3.0.3 API contract |
| `internal/handler/routes.go`, `user_handler.go`, `grocery_handler.go` | Routes and HTTP handlers |
| `internal/service/user/service.go`, `service_test.go` | Auth business logic and unit tests |
| `internal/service/user/auth_integration_test.go` | Real PostgreSQL integration tests (`//go:build integration`) |
| `internal/middleware/auth.go`, `auth_test.go` | JWT/session/user middleware and unit tests |
| `internal/middleware/request_id.go`, `request_id_test.go` | Server-generated request IDs and tests |
| `internal/repo/session/`, `internal/repo/refresh_token/`, `internal/repo/user/`, `internal/repo/grocery_list/` | Persistence and mock repository tests |
| `internal/infra/transaction_manager.go` | Transaction begin, commit and rollback |
| `pkg/jwt/jwt.go`, `refresh_token.go`, `jwt_test.go` | JWT/refresh helpers and unit tests |

## 8. Configuration reference (no secrets)

| Key | Development value / purpose |
|---|---|
| `APP_PORT` | `1711` |
| `DB_HOST` | `postgres` in Docker Compose; `localhost` on host |
| `DB_PORT` | `5432` (dev), `5433` (isolated `kirana-test-postgres`) |
| `DB_NAME` | `kirana` (dev), `kirana_test` (test) |
| `DB_SSL_MODE` | `disable` for local only |
| `MIGRATIONS_DIR` | `internal/migrations` |
| `SWAGGER_ENABLED` | `true` in local example |
| `JWT_ACCESS_EXPIRY` | `15m` |
| `JWT_REFRESH_EXPIRY` | `168h` |
| `SESSION_ABSOLUTE_EXPIRY` | `720h` |
| `TEST_DB_DSN` | Ephemeral env var for `go test -tags=integration` only; never commit |

## 9. Test evidence

### Automated evidence (Part 04, 2026-12-20)

- `go test -count=1 -v ./pkg/jwt` — passed.
- `go test -count=1 -v ./internal/middleware` — passed (auth + request ID tests).
- `go test -count=1 -v ./internal/service/user` — passed (27 tests/subtests).
- `go test -tags=integration -count=1 -v ./internal/service/user -run TestIntegration` — passed all 8 real PostgreSQL 17 integration tests against isolated `kirana-test-postgres` (`5433`).
- `go build ./...`, `go test -count=1 ./...` (16 tested packages), `go vet ./...` — passed.
- `go test -race` — skipped locally (`CGO_ENABLED=0` on Windows host).

### Prior parts (historical, preserved separately)

- **Part 01 (2026-12-02):** Merged via PR #18; baseline regression passed on dev MySQL DB (see `features/01-baseline.md`).
- **Part 02 (2026-12-12):** Merged via PR #20 (`1118b06`); PostgreSQL 17 migration & recovery checks passed; 6 CI checks passed (see `features/02-safe-migrations.md`).
- **Part 03 (2026-12-19):** Merged via PR #21 (`61a1682`); 15 Go packages, vet, and 15 isolated PostgreSQL acceptance checks passed; 6 CI checks passed as developer-reported (see `features/03-api-conventions.md`).
- Historical manual auth checks remain recorded in `features/authentication.md`.

## 10. Pending work and known risks

| Roadmap ID | Work | Status |
|---|---|---|
| Part 01 | Baseline verification | Merged via PR #18 |
| Part 02 | Safe migrations and reproducible local environments | Merged via PR #20 |
| Part 03 | API conventions and functional errors | Merged via PR #21 |
| Part 04 | Automated auth/session regression tests | Verified locally on `feature/04-auth-tests`; PR/CI/merge and `-race` pending |
| Part 05 | Auth rate limiting and abuse protection | Next milestone |
| Part 06 | React foundation and browser auth | Pending; no frontend implemented |
| Parts 07–09 | Roles, recovery, verification, session management | Pending |
| Parts 10–33 | Marketplace and launch foundations | Planned in ROADMAP.md |
| Parts 34–37 | Redis, Kafka, service extraction/gRPC, Kubernetes | Optional learning/scaling |

## 11. Architecture decisions

No new ADR needed for Part 04. Existing ADR `docs/decisions/001-session-authentication.md` remains current.

## 12. Next development step

1. Review, commit, push, open PR, pass CI, and merge `feature/04-auth-tests` into `main`.
2. Update Part 04 commit/PR/merge hashes in `PROJECT_STATE.md`, `ROADMAP.md`, and `docs/features/04-auth-tests.md` after merge.
3. Start **Part 05 — Authentication rate limiting and abuse protection** using its Prompt 1 in `ROADMAP.md`. Provide `ROADMAP.md`, `PROJECT_STATE.md`, `docs/features/04-auth-tests.md`, `docs/database-schema.md`, `docs/dependency-map.md`, `docs/features/authentication.md`, and `docs/features/openapi-swagger.md`. Never attach `.env*` files or live tokens.

## 13. How to maintain this file

After each feature, update the date, status, test results, unresolved risks, actual Git/PR identifiers, and next step. Keep secrets and live tokens out of documentation.