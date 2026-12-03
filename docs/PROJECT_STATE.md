# KiranaConnect — Project State

Last updated: 2026-12-03
Current milestone: Safe database migrations and reproducible local environments.
Current feature: Part 02 — Safe migrations and reproducible local environments (next to start).
Roadmap: ROADMAP.md, version 3.0.
Previous verified base: `a7b58c4` (PR #17, OpenAPI/Swagger), after `git fetch origin`.
Latest merge: PR #18, feature/01-baseline-verification into main, confirmed by GitHub screenshot on 2026-12-02. One commit merged; exact commit and merge hashes not supplied.
Working branch: `main`; checkout and pull completed, developer-reported. Verify current HEAD with `git log -1 --oneline`.
Part 01 status: closed for progression with documented limitations; functional verification passed in the existing development database. Isolated DB regression coverage deferred to Part 02. PR #18 shows four checks, but their individual outcomes were not supplied.

> This is a living document, not the full roadmap. Update it after each feature or merge. The actual repository, migration files and test results take priority over these notes. Evidence includes the dated audit, reviewed staged diff and developer-shared command/API results. Historical authentication checks remain developer-reported unless specifically retested.

## 1. Project purpose

KiranaConnect is a hyperlocal grocery marketplace for small shops and nearby customers. Vendors list groceries, customers place orders, and shop staff deliver them. Administrators manage platform access and vendor verification.

The learning goal is to build a production-oriented full-stack application while understanding backend engineering, system design, security, testing and deployment through practical examples.

## 2. Current technology and local setup

| Area | Current state |
|---|---|
| Backend | Go, Gin, REST APIs, `database/sql`, layered handler/service/repository architecture |
| Go module | `github.com/GowthamMuddusetty/kirana-connect` (latest reported build output) |
| Database | MySQL 8, database `kirana` |
| Local environment | Windows, PowerShell, Docker Desktop; `D:\kirana-connect\backend\kirana-connect` |
| Local API | `http://localhost:1711/api/v1` |
| API testing | Swagger UI, cURL, Hoppscotch (historical), PowerShell and MySQL queries |
| Version control | Git and GitHub; feature branches and pull requests recommended |
| Frontend | React + TypeScript + Vite planned; no completed UI reported |
| Future infrastructure | Redis, Kafka, gRPC, Kubernetes and GCP; not yet confirmed implemented |

## 3. Completed implementation

### Core authentication and session management

- [x] Registration and bcrypt password hashing.
- [x] Login with active-user validation.
- [x] Short-lived JWT access tokens, with signature, algorithm, expiry and token-type validation.
- [x] Random opaque refresh tokens; only SHA-256 hashes stored in MySQL.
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
- [x] Existing access tokens rejected on subsequent protected requests after logout, compromise or session expiry.
- [x] Login transaction error handling: return 500 without tokens when the transaction fails (code fix reported; dedicated failure regression test still to verify).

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

Database: `kirana`. UUIDs are stored as `BINARY(16)`; refresh token hashes as `BINARY(32)`.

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

Latest reported migration filenames include `006_create_sessions_table.up.sql` and `007_create_refresh_tokens_table.up.sql`. The sessions migration was modified to add `expires_at TIMESTAMP NOT NULL`; the disposable development database was reset and the column verified. The audit inspected all eight tables and recorded versions `001`–`007` in the development DB. Historical version reuse (`001`–`004`) means those numbers alone do not prove safe upgrades. Reconcile histories in Part 02 before schema changes. Use forward migrations for existing deployed databases; never reset production data.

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

Auth routes accept JSON. Protected routes use `Authorization: Bearer <access_token>`. Refresh and logout accept `refresh_token`. The latest supplied OpenAPI specification documents login and refresh tokens in `data`. Success responses use `message`, optional `data`, and list metadata `meta.total_count`; errors use `error.code` and `error.message`. The earlier `_msg`, `_status`, `_data`, `_totalcount` format is historical and must not be assumed current. Current handler/router contract was reviewed in the audit; selected runtime responses were verified in Part 01.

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
| `internal/middleware/auth.go` | JWT, session and user validation |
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
| `DB_HOST` | `mysql` in Docker Compose |
| `DB_PORT` | `3306` |
| `DB_NAME` | `kirana` |
| `DB_USER`, `DB_PASSWORD` | Application DB credentials; use private environment values |
| `MYSQL_ROOT_PASSWORD` | MySQL administrator credential; do not inject into app container |
| `JWT_SECRET` | Secure random secret, never commit |
| `JWT_ACCESS_EXPIRY` | `15m` |
| `JWT_REFRESH_EXPIRY` | `168h` |
| `SESSION_ABSOLUTE_EXPIRY` | `720h` |

Use `.env` locally and placeholders in `.env.example`. Verify `.gitignore`, `.dockerignore`, credential rotation and container environment isolation. No real credentials or tokens belong in documentation.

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

## 10. Pending work and known risks

| Roadmap ID | Work | Status |
|---|---|---|
| Part 01 | Baseline verification | Merged via PR #18; closed for progression with isolated DB coverage deferred to Part 02; exact hashes, individual CI outcomes and final staged-review evidence outstanding |
| Part 02 | Safe migrations and reproducible local environments | Next: version reuse, fresh/upgrade DB tests, readiness, env template, Docker ignore, secret history |
| Part 03 | API conventions and functional errors | Pending: duplicate conflicts, no-op writes, bcrypt byte limit, UTC, price units, pagination, request IDs |
| Part 04 | Automated auth/session regression tests | Pending: JWT/middleware, real DB rollback, deterministic lock contention, ownership and concurrency |
| Part 05 | Auth rate limiting | Pending |
| Part 06 | React foundation and browser auth | Pending; no frontend implemented |
| Parts 07–09 | Roles, recovery, verification, session management | Pending |
| Parts 10–33 | Marketplace and launch foundations | Planned in ROADMAP.md; conditional/optional parts as specified |
| Parts 34–37 | Redis, Kafka, service extraction/gRPC, Kubernetes | Optional learning/scaling |

Additional review items: separate credential lookup failures from infrastructure errors; verify hard-delete behaviour with restricted foreign keys; review session cleanup and refresh reuse retention; check secret history and avoid passing root credentials to the app. Confirm current status before treating these as fixed.

## 11. Architecture decisions

Current implementation uses a modular-monolith direction, one MySQL database, per-login sessions, hashed refresh tokens, session locks and transactional authentication writes. Save the reasons and trade-offs in `docs/decisions/`.

Recommended (not finalized) business and architecture choices: single responsive React application with role-specific layouts; one shop per cart initially; cash on delivery first; vendor verification; introduce Redis, Kafka and microservices only after working business flows or a justified learning exercise.

## 12. Next development step

**Current action:** Save the post-merge documentation updates, review them and confirm current HEAD and PR #18 check outcomes. Preserve these updates in a reviewed documentation commit/PR (or include them in the next feature PR).

**Next feature: Part 02 — Safe migrations and reproducible local environments.** Follow the V3.0 roadmap. Investigate historical migration version reuse without deleting valuable data; prepare reproducible isolated environments and address secret handling. Repeat the six grocery regression scenarios on a fresh application image against the isolated test database. The developer requested progression after the confirmed merge; this is a documented deferral, not a claim that isolated tests passed.

### Prompt for the next chat

Use Part 02 Prompt 1 from ROADMAP.md. Provide ROADMAP.md, PROJECT_STATE.md, features/01-baseline.md, database-schema.md, dependency-map.md, features/authentication.md and features/openapi-swagger.md. Include PROJECT_AUDIT.md for migration history evidence and relevant source/inspection when requested. Never attach .env or live tokens.

## 13. How to maintain this file

After each feature, update the date, feature ID, implementation status, test results, schema/API changes, frontend progress, unresolved risks, commit/PR and next feature. Keep detailed feature reports in `docs/features/` and design decisions in `docs/decisions/`. Do not copy the whole roadmap here.

Before a new chat, obtain the actual current branch and commit with `git status -sb` and `git log -1 --oneline`. Share this file, ROADMAP.md and only the relevant code or feature reports. Never share `.env` or live tokens.
