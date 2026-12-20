# KiranaConnect — Project State

Last updated: 2026-12-19
Current milestone: Part 03 — Finish API conventions and fix functional errors.
Roadmap: V3.0, with PostgreSQL scope corrections.
Working branch: `feature/03-api-conventions` (developer-confirmed creation; recheck current branch/HEAD). Starting main HEAD: `e9f320b`, synchronized at the start of Part 03.
Part 01: Completed and merged via PR #18.
Part 02: Completed for progression with documented limitations.
Part 03: implementation and acceptance testing complete; final Git review, commit, PR, CI and merge remain pending.
Part 02 pull request: #20 (Merged).
Part 02 feature commit: `5b23efb`.
Part 02 merge commit: `1118b06`.
Part 02 CI checks: All 6 passed.

> Living document. Actual repository and test evidence take priority. See [Part 02 report](features/02-safe-migrations.md) and [Part 03 report](features/03-api-conventions.md) for current evidence; historical tests below are not new PostgreSQL results.

## 1. Project purpose

KiranaConnect is a hyperlocal grocery marketplace for small shops and nearby customers. Vendors list groceries, customers place orders, and shop staff deliver them. Administrators manage platform access and vendor verification.

The learning goal is to build a production-oriented full-stack application while understanding backend engineering, system design, security, testing and deployment through practical examples.

## 2. Current technology and local setup

| Area | Current state |
|---|---|
| Backend | Go, Gin, REST APIs, `database/sql`, layered handler/service/repository architecture |
| Go module | `github.com/GowthamMuddusetty/kirana-connect` (latest reported build output) |
| Database | PostgreSQL 17, database `kirana` |
| Local environment | Windows, PowerShell, Docker Desktop; `D:\kirana-connect\backend\kirana-connect` |
| Local API | `http://localhost:1711/api/v1` |
| API testing | Swagger UI, cURL, Hoppscotch (historical), PowerShell and PostgreSQL queries |
| Version control | Git and GitHub; feature branches and pull requests recommended |
| Frontend | React + TypeScript + Vite planned; no completed UI reported |
| Future infrastructure | Redis, Kafka, gRPC, Kubernetes and GCP; not yet confirmed implemented |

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
- [x] Session checks reject revoked/expired sessions; PostgreSQL compromise rejection verified, logout-specific rejection inconclusive.
- [x] Login transaction error handling: return 500 without tokens when the transaction fails (handler-level generic 500 regression passed in Part 03; real transaction failure coverage remains Part 04).

### Other existing backend work

- [x] REST API versioning with `/api/v1`.
- [x] Dependency injection and a service-level transaction manager for authentication.
- [x] User profile and personal grocery list routes exist.
- [x] Grocery list `GetAll()` uses explicit columns; list returned the expected item in real MySQL testing.
- [x] `GetByID()` explicit columns, string UUID conversion, scan order and owner filter reviewed; real MySQL lookup, missing and cross-user cases passed.
- [x] Initial customer, vendor and shop tables exist. Their marketplace workflows are not implemented in the audited code.

### API documentation and foundation (2026-12-02)

- [x] F0.2 OpenAPI 3.0.3 and Swagger UI implemented, as confirmed by the developer.
- [x] Specification covers 11 operations across Authentication, Users and Groceries.
- [x] Swagger UI integration and test files visible in the repository Explorer.
- [x] OpenAPI 3.0.3 validator passed in audit; uncached route parity tests and live Swagger UI/YAML verified.
- [ ] Hoppscotch import and complete runtime contract tests remain pending.
- [x] Main and origin/main confirmed at `a7b58c4` after fetch.
- [x] Part 01 documentation/code merged in PR #18; checkout and pull reported.
- [ ] Record exact Part 01 commit/merge hashes and verify individual PR #18 CI outcomes. Final post-package staged review evidence was not supplied.
- See [Part 01 baseline report](features/01-baseline.md).
- See [OpenAPI and Swagger feature report](features/openapi-swagger.md).

### Part 03 API conventions (local implementation)

- [x] Byte-aware 72-byte password bound, trim/lowercase normalization, strict JSON decoding and PATCH/UUID regression tests.
- [x] Server-generated Request IDs, scoped error logs and CORS exposure.
- [x] Integer INR paise; UTC grocery API timestamps and IST local SQL display.
- [x] Duplicate email/phone 409; unchanged profile PATCH verified on real PostgreSQL; matched-row repository tests pass.
- [x] OpenAPI request/response conventions, all 11 route matches and response header tests.
- [x] Future page/page_size and HTTP 429 conventions defined, not implemented.
- [x] Isolated PostgreSQL acceptance: all 15 checks passed, including unchanged grocery updates, cross-user ownership, strict JSON and zero price. Final Git review, commit, PR, CI and merge remain pending.

## 4. Authentication rules to preserve

| Rule | Behaviour |
|---|---|
| Access token | 15 minutes by default; used for protected APIs |
| Refresh token | 7 days by default; successful rotation replaces the old token |
| Absolute session lifetime | 30 days by default; never extended by rotation |
| Token reuse | Rotated token reused: reject and revoke its session as `compromised` if not already revoked |
| Concurrent refresh | At most one successful rotation of the same token; another request may trigger reuse detection |
| Logout | Revoke only the associated session and its remaining refresh tokens; repeated/unknown-token logout is designed to return success |
| Revocation reasons | Refresh token: `rotation`, `logout`, `compromised`; session: `logout`, `compromised`, `admin` |
| Expiration | Normal expiry is not itself evidence of compromise |
| Protected API | Reject a revoked, expired, missing or wrong-owner session even when JWT is otherwise valid |

Important trade-offs:

- A legitimate duplicate refresh request can look like token theft. The React client must coordinate refresh requests within and across tabs.
- Login creates a new session each time; device deduplication is not implemented.
- The current logout design permits old rotated or expired refresh tokens to revoke their associated session; review this policy before public release.
- Immediate invalidation applies to new authorization checks after revocation commits. Already-authorized in-flight requests may still finish.
- Session middleware currently relies on database reads. Do not introduce caching that silently weakens revocation guarantees.

## 5. Database baseline

Database: `kirana` (PostgreSQL 17). Native UUIDs, 32-byte BYTEA refresh hashes, TIMESTAMPTZ timestamps.

| Table | Purpose / status |
|---|---|
| `users` | Account identity, credentials, active/inactive status |
| `customers` | Customer profile foundation |
| `vendors` | Vendor profile foundation |
| `shops` | Shop foundation |
| `grocery_list` | Existing personal grocery list; not the marketplace catalog |
| `sessions` | User login session, absolute `expires_at`, revocation information |
| `refresh_tokens` | Hashed refresh tokens, session/user IDs, expiry and revocation information |
| `schema_migrations` | Applied migration tracking |

Final local PostgreSQL has eight tables and migrations 001–008 with SHA-256 checksums. Mandatory timestamps, lowercase email, grocery checks, session/token expiry checks, composite ownership FK and four triggers are implemented and verified. Migration runner uses transactional SQL/history and advisory locking. Historical MySQL version reuse is not reconciled by this fresh-only transition. Preserve any valuable old DB; plan a separate backed-up migration if needed. See [schema](database-schema.md) and [Part 02 report](features/02-safe-migrations.md).

## 6. Current API inventory

| Method | Route | Purpose |
|---|---|---|
| POST | `/api/v1/auth/register` | Register a user |
| POST | `/api/v1/auth/login` | Return access and refresh tokens |
| POST | `/api/v1/auth/refresh` | Rotate tokens |
| POST | `/api/v1/auth/logout` | Revoke associated session |
| GET | `/api/v1/users/me` | Own profile |
| PATCH | `/api/v1/users/me` | Update own profile |

| GET, POST | `/api/v1/groceries` | List or add personal grocery items |
| GET, PATCH, DELETE | `/api/v1/groceries/:id` | Read, update or delete own grocery item |

Auth routes accept JSON. Protected routes use `Authorization: Bearer <access_token>`. Refresh and logout accept `refresh_token`. The latest supplied OpenAPI specification documents login and refresh tokens in `data`. Success responses use `message`, optional `data`, and list metadata `meta.total_count`; errors use `error.code` and `error.message`. The earlier `_msg`, `_status`, `_data`, `_totalcount` format is historical and must not be assumed current. Current routes and core runtime responses were verified in Part 02. Duplicate email/phone mapping returns 409 CONFLICT and is documented/tested. Part 03 adds normalization, strict JSON, canonical UUIDs, server-generated X-Request-ID response headers, integer INR paise and UTC grocery timestamps. Pagination and 429 are future contracts, not live features. See [Part 03 report](features/03-api-conventions.md).

The latest specification documents 11 operations and does not include `DELETE /api/v1/users/me`. The audited application router registers neither user-delete nor user-list. The older user-list handler/test route is not an active API.

## 7. Important source files

| File / directory | Responsibility |
|---|---|
| `api/swagger.yaml` | OpenAPI 3.0.3 API contract |
| `api/swagger.go` | Swagger-related Go integration |
| `internal/swaggerui/swagger.go` | Swagger UI implementation file |
| `internal/swaggerui/swagger_test.go` | Swagger UI tests; uncached suite passed |
| `internal/response/` | Centralized response envelopes |
| `cmd/server/main.go` | Startup and dependency injection |
| `internal/handler/routes.go` | Public and protected routes |
| `internal/handler/user_handler.go` | Authentication HTTP handlers |
| `internal/service/user/service.go` | Authentication business logic and transactions |
| `internal/middleware/auth.go` | JWT, session and user validation; request-correlated logs |
| `internal/middleware/request_id.go`, `pkg/logger/request.go` | Server-generated request IDs and scoped Zap logging |
| `internal/handler/request_validation.go`, `internal/dto/normalization.go` | Decode, normalize and validate JSON requests |
| `internal/repo/session/` | Session creation, lookup, locking and revocation |
| `internal/repo/refresh_token/` | Refresh token hash storage, lookup, rotation and revocation |
| `internal/repo/user/` | User persistence |
| `internal/repo/grocery_list/` | Personal grocery list persistence |
| `internal/infra/transaction_manager.go` | Transaction begin, commit and rollback |
| `internal/models/`, `internal/dto/` | Models and API request/response types |
| `internal/migrations/` | SQL migrations |
| `pkg/jwt/` | Access token generation/validation and refresh token utilities |
| `internal/config/config.go` | Environment configuration |
| `docker-compose.yaml`, `Dockerfile` | Local container setup |

Paths are based on earlier code; verify them against the current repository.

## 8. Configuration reference (no secrets)

| Key | Development value / purpose |
|---|---|
| `APP_PORT` | `1711` |
| `DB_HOST` | `postgres` in Docker Compose; `localhost` on host |
| `DB_PORT` | `5432` |
| `DB_NAME` | `kirana` |
| `DB_USER`, `DB_PASSWORD` | Application DB credentials; use private environment values |
| `DB_SSL_MODE` | `disable` for local only |
| `MIGRATIONS_DIR` | `internal/migrations` |
| `SWAGGER_ENABLED` | `true` in local example |
| `JWT_SECRET` | Secure random secret, never commit |
| `JWT_ACCESS_EXPIRY` | `15m` |
| `JWT_REFRESH_EXPIRY` | `168h` |
| `SESSION_ABSOLUTE_EXPIRY` | `720h` |

Use `.env.local` on host and `.env.docker` with Compose; placeholders in `.env.example`. Ignore rules verified; historical DB/JWT credential rotation developer-reported. Production secret management remains pending. No real credentials or tokens belong in documentation.

## 9. Test evidence

Manual tests reported successful during development:

| Test | Observed / reported result |
|---|---|
| Register and login | 201 and 200; session and token hash created |
| Normal refresh | 200; old token revoked as `rotation`; same session |
| Reuse detection | 401; session and remaining token revoked as `compromised` |
| Refresh after compromise | 401 |
| Multiple session isolation | Logout in one session; other session successfully refreshed |
| Concurrent refresh via PowerShell | One 200, one 401; session compromised; actual lock waiting not directly measured |
| Logout and repeated logout | 200 on both; records revoked as `logout`; exact timestamp comparison not recorded |
| Refresh after logout | Rejection reported during isolation testing |
| Expired refresh token | 401; no new token; no compromise marker |
| Unknown refresh token | 401; database unchanged not independently checked |
| Refresh transaction failure | Temporary insert trigger caused 500; old token remained valid; retry succeeded after trigger removed |
| Absolute session creation | 30-day session and 7-day refresh token |
| Rotation with absolute expiry | Session expiry unchanged |
| Refresh expiry cap | New token expiry matched shortened session expiry |
| Expired session with otherwise valid refresh token | 401; no new token |
| Protected API with active session | 200; profile returned |
| Access token after logout | 401, invalid or expired session |
| Both access tokens after reuse detection | Both 401, reported |
| Access token after absolute session expiry | 401, reported |

Last reported verification (2026-12-01):

- `go build ./...` — passed.
- `go test ./...` — passed (existing tests, cached output).
- `go vet ./...` — passed.
- `git diff --check` — no whitespace errors; Windows LF/CRLF warnings only.
- Dedicated middleware, JWT, session and refresh repository tests were absent in the reported test output.

Part 01 verification (2026-12-02):

- `go test -count=1 -v ./internal/repo/grocery_list` — passed.
- `go build ./...`, `go test -count=1 ./...`, `go vet ./...` — passed.
- `git diff --cached --check` — passed after documentation whitespace cleanup and README restaging; Windows line-ending warnings only.
- Swagger UI and YAML returned 200. OpenAPI validator passed during audit; route parity passed in uncached suite.
- Real MySQL: create 201, list 200 with correct item; initial lookup failed (500, old image). Rebuilt app container; lookup 200, missing UUID 404, invalid UUID 400 via cURL, cross-user lookup 404. Create/list were before rebuild; not separately rerun afterward.
- Both test-account logouts returned 200; User B's subsequent protected request returned 401 `INVALID_SESSION`. User A's post-logout rejection not separately checked. Duplicate registration returned 500 (known Part 03 issue).
- Dedicated dummy accounts in existing development database, not isolated; test rows remain. No schema migration changes or destructive reset performed in this part.
- Previous CI pass developer-confirmed, not independently inspected. PR #18 merged; four checks shown, individual outcomes unverified. Preliminary secret pattern check found no matches; not a comprehensive scan. `.env` untracked; historical secret exposure/build-context risks remain.

Rerun relevant tests after code changes. See [baseline report](features/01-baseline.md) for limits.

Part 02 verification (2026-12-12): fresh PostgreSQL and Docker startup, restart, graceful HTTP shutdown, migration recovery, all planned direct SQL constraint/trigger tests, core REST CRUD and token rotation/reuse checks passed. Build, uncached tests (13 packages), vet passed. Duplicate-phone HTTP test skipped; logout-specific immediate invalidation inconclusive and refresh-after-logout not reported. See [Part 02 report](features/02-safe-migrations.md) for details and remaining checks.

Part 03 verification: build, uncached Go tests (15 tested packages), vet and unstaged diff check passed on 2026-12-18; uncached tests and vet passed again on 2026-12-19. Swagger tests verify availability, route parity and request ID response header declarations. Isolated PostgreSQL 17 migrations 001–008 verified; actual duplicate registration 409, duplicate-email profile 409 and unchanged profile PATCH 200 observed. Duplicate-phone profile conflict body observed; automated test verifies 409. Grocery UTC API/IST SQL, paise storage and development Compose IST were verified. On 2026-12-19, all 15 isolated PostgreSQL acceptance checks passed using a fresh API build on port 1713 and kirana_test on port 5433. Registration and grocery creation returned 201; unchanged update returned 200; cross-user grocery GET/PATCH/DELETE returned 404; uppercase ITEM_NAME and null quantity returned 400; PostgreSQL confirmed the zero-price update. No new migrations; no React, pagination or actual limiter. See [Part 03 report](features/03-api-conventions.md) for evidence limitations.

## 10. Pending work and known risks

| Roadmap ID | Work | Status |
|---|---|---|
| Part 01 | Baseline verification | Merged via PR #18; closed for progression with isolated DB coverage deferred to Part 02; exact hashes, individual CI outcomes and final staged-review evidence outstanding |
| Part 02 | Safe migrations and reproducible local environments | Merged via PR #20; six CI checks passed; completed for progression with documented limitations |
| Part 03 | API conventions and functional errors | Implementation and acceptance testing complete; final Git review, commit, PR, CI and merge pending |
| Part 04 | Automated auth/session regression tests | Pending: JWT/middleware, real auth DB rollback, deterministic lock contention, ownership and concurrency; repository tests now present |
| Part 05 | Auth rate limiting | Pending |
| Part 06 | React foundation and browser auth | Pending; no frontend implemented |
| Parts 07–09 | Roles, recovery, verification, session management | Pending |
| Parts 10–33 | Marketplace and launch foundations | Planned in ROADMAP.md; conditional/optional parts as specified |
| Parts 34–37 | Redis, Kafka, service extraction/gRPC, Kubernetes | Optional learning/scaling |

Additional review items: separate credential lookup failures from infrastructure errors; verify hard-delete behaviour with restricted foreign keys; review session cleanup and refresh reuse retention; check secret history and avoid passing root credentials to the app. Confirm current status before treating these as fixed.

## 11. Architecture decisions

Current implementation uses a modular-monolith direction, one PostgreSQL database, per-login sessions, hashed refresh tokens, session locks and transactional authentication writes. Save the reasons and trade-offs in `docs/decisions/`.

Recommended (not finalized) business and architecture choices: single responsive React application with role-specific layouts; one shop per cart initially; cash on delivery first; vendor verification; introduce Redis, Kafka and microservices only after working business flows or a justified learning exercise.

## 12. Next development step

Current action: review Part 03 changes and Git status, then stage/commit/push and raise a PR only with developer approval. Part 03 CI/merge not confirmed. After merge update this file, roadmap and feature report with actual hashes and check outcomes.

Next feature after Part 03 acceptance and merge: Part 04 — Automated authentication and session tests. Use its Prompt 1 in ROADMAP.md and attach ROADMAP.md, PROJECT_STATE.md, features/03-api-conventions.md, features/authentication.md, features/openapi-swagger.md, database-schema.md and dependency-map.md. Include Part 02 report and auth ADR if needed for migration/session context. Never attach `.env*` credential files or live tokens.

## 13. How to maintain this file

After each feature, update the date, feature ID, implementation status, test results, schema/API changes, frontend progress, unresolved risks, commit/PR and next feature. Keep detailed feature reports in `docs/features/` and design decisions in `docs/decisions/`. Do not copy the whole roadmap here.

Before a new chat, obtain the actual current branch and commit with `git status -sb` and `git log -1 --oneline`. Share this file, ROADMAP.md and only the relevant code or feature reports. Never share `.env` or live tokens.
