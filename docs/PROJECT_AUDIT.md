# KiranaConnect — Current Project Audit

> Historical snapshot dated 2026-12-02 (MySQL baseline). For current PostgreSQL state see [Part 02](features/02-safe-migrations.md) and [Project State](PROJECT_STATE.md). Original findings below are retained as historical evidence.


**Audit date:** 2026-12-02
**Scope:** Current local working tree at `D:\kirana-connect\backend\kirana-connect`; the code includes uncommitted grocery repository and test changes.
**Purpose:** Give a future conversation a factual starting point for a new sequential production roadmap. This document is an audit, not that roadmap.

## 1. Executive summary and evidence

KiranaConnect currently runs as **one Go/Gin REST application backed by MySQL**. It implements account registration, login, access and refresh tokens, per-login sessions, token rotation and logout. Protected endpoints provide a user profile and a **personal grocery list**. Customer, vendor and shop tables exist, but their marketplace APIs do not.

The current working tree fixes the grocery `GetByID` column-order problem using explicit columns; that change and its adjusted mock test are **not committed**. The committed `main` version still contains the earlier `SELECT *` implementation. The current working-tree test suite passes, but SQL mocks do not prove real MySQL behavior.

**High-priority findings:**

1. Migration numbers were reused for different migrations in earlier Git history. Old databases can be incorrectly treated as upgraded. The inspected local database currently has the expected tables, but that does not prove other installations are safe.
2. There is no rate limiting, password recovery or verification, shop-scoped authorization, order flow, payment flow or delivery flow.
3. JWT/session/refresh/logout code has major real-MySQL, concurrency and security regression test gaps.
4. Browser-facing production authentication, secret management, safe deployments and operations are unfinished.

### Evidence and limits

- Source, migrations, configuration, tests, CI, API documentation, local Git state and existing notes were inspected. Generated GraphQL boilerplate and dependency artifacts were not treated as evidence of working features.
- Read-only queries against the configured local MySQL database on the local machine inspected `information_schema` columns, indexes, foreign keys, table engines and collations, plus migration version numbers. No application rows were queried and no database records or schema were changed.
- All eight expected tables were visible; metadata matched the current migration definitions for the inspected columns, indexes and relationships. Versions `001`–`007` were recorded. Current migrations use no checksums, so those numbers cannot prove which historical file was applied.
- Docker engine access was denied in this environment. The running containers, actual Docker image, browser UI, and production deployment were not verified. MySQL metadata was reachable directly despite Docker access being denied.
- OpenAPI 3.0 validation passed using a temporary external validator; route-to-spec comparison passes in the existing Swagger tests. Postman/Hoppscotch import and a live Swagger browser session were not re-tested in this audit.
- Existing notes report earlier manual auth checks. Those are **developer-reported historical evidence**, not tests independently reproduced in this audit.

## 2. Architecture and technology

The Go module is `github.com/GowthamMuddusetty/kirana-connect`; `go.mod` targets Go 1.25. The application uses Gin, MySQL through `database/sql` and the MySQL driver, bcrypt, HS256 JWTs, `gqlgen` code, Zap logging, Docker Compose and GitHub Actions. The audited host uses Go 1.25.5.

This is a **layered monolith**: a single process and shared database. Interfaces and folders provide separation; there are no separately deployed microservices, brokers or caches in the repository. `customers`, `vendors` and `shops` are schema groundwork, not working vendor or shop workflows.

### Startup

1. [main.go](../cmd/server/main.go) calls [config.LoadConfig](../internal/config/config.go), loading environment variables and an optional `.env`. It requires a JWT secret of at least 32 characters.
2. [database.Connect](../internal/database/database.go) builds a MySQL connection, configures a pool and pings it. The pool is set to 20 maximum open, 10 idle and a one-hour connection lifetime.
3. [migrations.RunMigrations](../migrations/migration.go) creates `schema_migrations`, finds forward SQL files relative to the working directory and applies unrecorded versions.
4. Gin's default router is created; CORS and optional Swagger routes are registered.
5. Shared DB-backed user, grocery, refresh-token and session repositories and a transaction manager are constructed. Repositories and the manager are passed to services; services are passed to handlers.
6. [routes.go](../internal/handler/routes.go) registers `/api/v1` routes and the app listens on `APP_PORT`.

A connection failure returns from `main`; the server has no explicit graceful shutdown or health/readiness route. The GraphQL server start call is commented out.

### Request and dependency flow

```mermaid
flowchart LR
  Client --> Gin["Gin + CORS"]
  Gin --> Public["Public auth routes"]
  Gin --> Protected["Protected routes"]
  Protected --> Auth["Auth middleware"]
  Public --> UH["User handler"]
  Auth --> UH
  Auth --> GH["Grocery handler"]
  UH --> US["User service"]
  GH --> GS["Grocery service"]
  Auth --> UR["User repository"]
  Auth --> SR["Session repository"]
  US --> UR
  US --> SR
  US --> RR["Refresh-token repository"]
  US --> JWT["JWT and token helpers"]
  GS --> GR["Grocery repository"]
  US --> TX["Transaction manager"]
  GS --> TX
  UR --> DB[("MySQL")]
  SR --> DB
  RR --> DB
  GR --> DB
  TX --> DB
```

Handlers parse Gin requests, validate DTOs, call services and map errors to HTTP JSON. Services coordinate application rules and call repository interfaces. Repositories execute SQL and use models; `pkg/utils` includes UUID conversion, table-name constants and a column builder. [response](../internal/response/response.go) and [apperrors](../internal/apperrors/codes.go) provide response shapes and error codes.

[TransactionManager](../internal/infra/transaction_manager.go) begins a request-context SQL transaction, invokes a callback, commits on success and defers rollback. User registration, login, refresh, logout and profile update, plus grocery writes, use service-level transactions. Reads normally use the shared pool. Middleware directly receives user/session repository interfaces and performs two reads per protected request. Services pass concrete `*sql.Tx` values to repositories.

Configuration is held in a package-global struct; the database client is also package-global. Relevant names are `APP_PORT`, `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, `JWT_SECRET`, `JWT_ACCESS_EXPIRY`, `JWT_REFRESH_EXPIRY`, `SESSION_ABSOLUTE_EXPIRY` and `SWAGGER_ENABLED`. Compose also needs `MYSQL_ROOT_PASSWORD`. JWT access/refresh/session defaults are 15 minutes/168 hours/720 hours. No secret values are included in this report.

### GraphQL and utility status

[GraphQL schema/resolvers](../api/graph/schema.resolvers.go) and a separate [GraphQL server](../internal/gqlServer/server.go) exist, but startup is disabled. Resolvers bypass the service layer, have no authenticated owner context, and use empty owner IDs; the generated input and schema do not supply the resolver's owner field. [gqlgen.yml](../gqlgen.yml) points to `graph/` while files are under `api/graph/`. Treat GraphQL as incomplete and not an active production API.

## 3. Database and migrations

The current live local schema has eight InnoDB tables with `utf8mb4_0900_ai_ci` collation. Seven business tables come from [001–007](../internal/migrations/); the runner creates `schema_migrations`. All business-table IDs are `BINARY(16)` primary keys with a MySQL UUID default. Unless stated, a required column has no explicit default. Timestamp default and nullability below reflect the inspected local metadata.

### 3.1 Table definitions

| Table | Columns and defaults | Keys and relationships | API status |
|---|---|---|---|
| `users` | `id BINARY(16)`; `name VARCHAR(100)`, `email VARCHAR(255)`, `phone VARCHAR(15)`, `password_hash VARCHAR(255)` all required; `status ENUM(active,inactive)` required, default active; nullable `created_at TIMESTAMP` default current time; nullable `updated_at TIMESTAMP` default current time with update-on-change. | PK `id`; unique email and phone. | Registration, login and current profile use it. |
| `grocery_list` | `id BINARY(16)`; required `user_id BINARY(16)`, `item_name VARCHAR(255)`, `quantity INT`, `price INT DEFAULT 0`, `category VARCHAR(100)`; nullable `added_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP`. | PK `id`; indexed `user_id` FK to users, delete restrict. | Personal grocery CRUD; not shop inventory. |
| `customers` | `id BINARY(16)`, required unique `user_id BINARY(16)`; `status ENUM(active,inactive) DEFAULT active`; nullable created/updated timestamps, default current time, update-on-change for updated time. | PK `id`; unique FK `user_id -> users.id`, delete restrict. | Table only; no customer onboarding API. |
| `vendors` | `id BINARY(16)`, required unique `user_id BINARY(16)`, `business_name VARCHAR(150)`; nullable unique `gst_number VARCHAR(15) DEFAULT NULL`; `verification_status ENUM(pending,approved,rejected) DEFAULT pending`; `status ENUM(active,inactive) DEFAULT inactive`; nullable created/updated timestamps with current-time defaults and update-on-change. | PK `id`; unique FK `user_id -> users.id`; unique GST, delete restrict. | Table only; no registration/approval API. |
| `shops` | `id BINARY(16)`, required `vendor_id BINARY(16)`, `name VARCHAR(150)`, `phone VARCHAR(15)`, `address TEXT`, `city VARCHAR(100)`, `state VARCHAR(100)`, `pincode VARCHAR(6)`; nullable `description TEXT`, `latitude DECIMAL(10,7)`, `longitude DECIMAL(10,7)`; `status ENUM(active,inactive) DEFAULT inactive`; nullable created/updated timestamps as above. | PK `id`; indexed FK `vendor_id -> vendors.id`, delete restrict. | Table only; no shop API or nearby search. |
| `sessions` | `id BINARY(16)`, required `user_id BINARY(16)`; nullable `revocation_reason ENUM(logout,compromised,admin)` and `revoked_at TIMESTAMP`, both default NULL; required `created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP` and `expires_at TIMESTAMP`. | PK `id`; indexed FK `user_id -> users.id`, delete restrict. | Login, refresh, logout and access checks. |
| `refresh_tokens` | `id BINARY(16)`, required `user_id BINARY(16)`, `session_id BINARY(16)`, `token_hash BINARY(32)`; nullable `revocation_reason ENUM(logout,rotation,compromised)` and `revoked_at TIMESTAMP`, both default NULL; required `created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP` and `expires_at TIMESTAMP`. | PK `id`; unique token hash; indexed user and session FKs to users/sessions, both delete restrict. Explicit `idx_refresh_tokens_session_id`. | Refresh rotation, replay detection and logout. |
| `schema_migrations` | `version VARCHAR(50)` required; nullable `applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP`. | PK `version`. | Tracks numeric migration versions. |

Users can have one customer row and one vendor row due to the separate unique keys, but nothing prevents having both. One vendor can have many shops; one user many groceries and sessions; one session many refresh token history records. MySQL may create indexes to support foreign keys. There is no order, product catalogue, cart, inventory ledger, payment or delivery table in these migrations.

### 3.2 Migration and data concerns

- **Version reuse:** at historical commit `c245ba9`, `001`–`004` meant grocery creation, price, users and grocery ownership. Current files reuse `001`–`004` for users, grocery, customers and vendors. An older DB may skip new migrations because only the numeric prefix is recorded. For example, shops may then fail if vendors was skipped. The current inspected local DB has the expected tables, so this is an **upgrade risk**, not a claim that its upgrade currently failed.
- The runner performs DDL and records the version separately, has no migration lock or checksum, and silently accepts an empty glob. MySQL DDL can commit implicitly, so an interruption or parallel instance can leave state and records out of sync. Files are relative to the process working directory; only forward migrations are present.
- The schema doesn't define price currency or units, product measurement units, or database checks for nonnegative stock/price. The API requires quantity > 0, so zero stock cannot be represented through its create/update DTOs.
- Independent `refresh_tokens.user_id` and `session_id` foreign keys do not themselves require both rows to have the same owner. Application refresh and middleware checks provide part of the protection; consider a database-level invariant.
- Grocery creation formats Kolkata wall-clock time; DB connection/session timezone is not explicitly fixed. Verify timestamps and choose a consistent UTC policy.
- Unique email/phone constraints are useful, but duplicate writes currently become generic 500 responses. Case/phone normalization and uniqueness policy need a decision.

## 4. Authentication and session implementation

| Feature | Current code and status | Testing / limitations |
|---|---|---|
| Registration | Implemented: [handler](../internal/handler/user_handler.go), [service](../internal/service/user/service.go), [user repository](../internal/repo/user/repository.go). DTO validates required name, email, phone and password; repository hashes with bcrypt and inserts inside a transaction. | Unit tests cover validation and registration transaction outcomes. No dedicated real-MySQL signup test. Passwords > bcrypt's 72-byte limit pass the current minimum-only validation but can fail hashing and return 500. |
| Login and account status | Implemented: lookup by email, bcrypt comparison, active status check, session and tokens. Missing user/wrong password use the same message; inactive user is forbidden. | Mocked login success, wrong password and missing user tests pass. Missing-user and wrong-password paths do different amounts of work, a possible timing signal. |
| Access JWT | Implemented in [pkg/jwt/jwt.go](../pkg/jwt/jwt.go): HS256, user/session/email, type, issued time and expiry. Verification pins HS256, requires expiration, checks issued-at if present and checks token type. | Login success test validates a generated token. No dedicated JWT or middleware negative-case test suite. Access duration is parsed but not checked as positive at startup. |
| Refresh generation/hash | Implemented in [refresh_token.go](../pkg/jwt/refresh_token.go): cryptographically random opaque token; SHA-256 hash stored. | Login mock test checks stored hash. Dedicated token-helper/repository integration tests absent. |
| Session isolation | Each successful login creates a new session ID and stores it with the refresh record. Middleware checks session ownership. | Code implements per-session separation; real multi-device and cross-user regression tests are pending. |
| Rotation/sliding expiration | Refresh looks up hash, validates token and active user, locks session, conditionally revokes old token and inserts a replacement in one transaction. New refresh expiry uses the earlier of refresh lifetime and absolute session expiry. | Login tests cover session and refresh expiry cap. No dedicated refresh-service rotation test or real database concurrency test found. |
| Reuse detection | A token revoked for rotation, when reused, causes that session and its remaining refresh tokens to be revoked as compromised. | Present in code; no dedicated automated reuse test. A duplicate legitimate request or lost-response retry can also trigger revocation. |
| Pessimistic lock / concurrency | Session repository uses `SELECT ... FOR UPDATE` inside refresh, logout and reuse-related transactions; the old-token update checks state and expiry. | Design is present. Actual lock waiting, concurrent refresh/logout, isolation and multi-instance behavior were not verified in this audit. |
| Atomicity and rollback | Session creation + refresh record, rotation, and session/token revocation use the transaction manager. Errors are propagated; deferred rollback is attempted on failure. | Registration begin/commit/rollback paths and login success transaction are mocked. Auth-specific failure and real-DB rollback/commit cases remain. |
| Absolute expiration | Session expiry is fixed at login; refresh checks it and does not extend it. | Initial login expiry and cap are unit tested; refresh-at-boundary/session expiry needs coverage. |
| Immediate access invalidation | Each new protected request validates JWT, then reads session and user and rejects a revoked/expired/wrong-owner session or inactive account. | Code is present; no dedicated middleware test or live revocation test in this audit. A request already authorized before a concurrent logout may finish. |
| Logout idempotency | Unknown token returns success; known token locks and revokes its session and remaining refresh tokens. | No dedicated automated logout/idempotency test. A known old/expired token can still initiate revocation of its associated session; confirm the intended policy. |
| Rate limiting / brute-force control | Not implemented in reviewed app routes or CI configuration. | Required before public exposure, together with monitoring and abuse policy. |
| Roles and shop authorization | No roles/permissions or shop membership checks in current middleware/routes. | Required before vendor, staff and admin APIs. |
| Reset / verification / advanced sessions | No password-reset, email/phone verification, device/session listing, selective management UI or MFA endpoints found. | Plan and test based on launch requirements. |

Raw refresh tokens and access tokens are returned in JSON; refresh/logout accept a refresh token in the request body. No HttpOnly cookie flow is implemented. Refresh/session records have no observed retention cleanup job.

## 5. Registered REST API and contracts

Source of truth for routes is [routes.go](../internal/handler/routes.go); request validation is in [DTOs](../internal/dto/) and handlers. Public routes have no Bearer middleware. Protected routes first require a valid access JWT, active session and active user.

Success responses use `{"message": ..., "data": ..., "meta": ...}`; `data` and `meta` are omitted when nil. Errors use `{"error":{"code":...,"message":...}}`. Validation errors are 400 `INVALID_REQUEST`; unexpected service/DB errors are 500 `INTERNAL_SERVER_ERROR`. Protected middleware may return 401 `UNAUTHORIZED`, `INVALID_TOKEN` or `INVALID_SESSION`, 403 `ACCOUNT_INACTIVE`, or 500 on DB failure.

| Method and path | Auth | Request validation and business logic | Success | Other errors / ownership |
|---|---|---|---|---|
| POST `/api/v1/auth/register` | Public | name required/nonblank/max 100; email required/valid/max 255; phone required/nonblank/max 15; password required/min 8. Inserts user with bcrypt hash. | 201 message; no user body. | 400 validation; 500 DB/hash errors including duplicate unique values and overlong bcrypt input. |
| POST `/api/v1/auth/login` | Public | email required/valid/max 255; password required. Check credentials/status; create session and tokens. | 200 message + access and refresh tokens. | 400 invalid body; 401 `INVALID_CREDENTIALS`; 403 `ACCOUNT_INACTIVE`; 500 failures. |
| POST `/api/v1/auth/refresh` | Public | nonempty `refresh_token`; rotate within session. | 200 message + new tokens. | 400 invalid body; 401 `INVALID_TOKEN`; 500 DB or other failure. |
| POST `/api/v1/auth/logout` | Public | nonempty `refresh_token`; revoke its session. Unknown token is successful. | 200 message. | 400 validation; 500 DB/transaction failure. |
| GET `/api/v1/users/me` | Bearer | Uses authenticated user ID; returns name/email/phone only. | 200 message + profile. | 401/403/500 middleware; 404 `USER_NOT_FOUND` is handled if lookup misses after authorization. Own user only. |
| PATCH `/api/v1/users/me` | Bearer | At least one of name, email, phone; same field limits as registration. Updates authenticated user. | 200 message. | 400 invalid/empty; middleware errors; 500 including duplicate or unchanged-value cases. Own user only. |
| POST `/api/v1/groceries` | Bearer | item_name required/nonblank/max 255; category required/nonblank/max 100; quantity 1–2147483647; optional integer price 0–2147483647, defaults 0. | 201 message, no created item or ID. | 400; middleware errors; 500. Owner comes from token, not request. |
| GET `/api/v1/groceries` | Bearer | Lists items for authenticated user; no filtering or pagination. | 200 message + array + `meta.total_count`. | Middleware errors; 500. Rows are scoped to user. |
| GET `/api/v1/groceries/{id}` | Bearer | Valid UUID; lookup by item ID and current user ID. | 200 message + grocery item. | 400 invalid UUID; 404 `GROCERY_NOT_FOUND` for missing/other owner; middleware errors; 500. Working-tree query fix is uncommitted. |
| PATCH `/api/v1/groceries/{id}` | Bearer | UUID and at least one valid non-null item_name, category, quantity or price; scoped update. | 200 message. | 400 invalid/empty; 404 for missing/other owner and potentially unchanged values; middleware errors; 500. |
| DELETE `/api/v1/groceries/{id}` | Bearer | Valid UUID; delete by item ID and current user ID. | 200 message. | 400 invalid UUID; 404 missing/other owner; middleware errors; 500. |

The handlers have `GetAllUsers` code, and some handler tests register it locally, but it is **not** registered in the actual application router. There is no registered user-delete endpoint. Don't infer an API merely from a handler method or a test-only router.

### OpenAPI and API inconsistencies

[api/swagger.yaml](../api/swagger.yaml) is OpenAPI 3.0.3. It has the same 11 method/path pairs as the router in the passing [route comparison test](../internal/swaggerui/swagger_test.go). The spec was also validated during this audit. It describes the current success/error envelopes and Bearer access; Swagger UI and YAML are opt-in via `SWAGGER_ENABLED=true`.

The spec and server cannot communicate the currently undefined price currency/unit. Its password minimum does not explain bcrypt's byte maximum or current 500 behavior. Duplicate email/phone produces 500 rather than an explicit conflict; unchanged updates may produce 404/500. Request schemas note recognized non-null PATCH fields, while Go's default JSON binding can ignore unknown fields. More contract tests are needed for actual status/error cases and JSON contents. Swagger UI uses pinned remote CDN assets, so browser access to that CDN is required.

## 6. Tests and verification

### Commands run against the current working tree

| Check | Result |
|---|---|
| `go test -count=1 ./...` | **Passed** on Go 1.25.5. The uncached run includes the uncommitted grocery repository and test changes. |
| `go build ./...` | **Passed**, exit 0; Go emitted a nonfatal permission warning while writing a module stat-cache file. |
| `go vet ./...` | **Passed**. |
| `git diff --check` | **Passed**; Git printed line-ending warnings. It does not inspect untracked docs. |
| OpenAPI 3 validator | **Passed** for `api/swagger.yaml`. |
| Local MySQL | Read-only metadata inspection passed; data paths, fresh migrations and runtime APIs were not exercised. |
| Docker / live UI / CI run | **Not verified**; Docker engine access was denied. No CI run was inspected. |

The Go build cache was redirected to a temporary writable cache. No race-detector, load, external UI or live MySQL transaction test was run in this audit.

### Existing automated coverage

- [DTO validation tests](../internal/dto/validation_test.go) cover required/blank/length/number cases.
- [Handler tests](../internal/handler/) use Gin's in-process HTTP testing and mocked services. They cover selected registration, login, profile and grocery success/error cases. Some tests create their own older route names, including an unregistered user-list route, so passing them does not prove the actual router exposes those routes.
- [User service tests](../internal/service/user/service_test.go) cover login success, refresh expiry cap at login, bad password, missing user, registration begin/commit/rollback, and profile/update cases, using mocks and sqlmock.
- [Grocery service tests](../internal/service/grocery_list/service_test.go) cover reads, ownership argument passing, not-found cases and transaction outcomes using mocks/sqlmock.
- [User](../internal/repo/user/repository_test.go) and [grocery](../internal/repo/grocery_list/repository_test.go) repository tests use sqlmock. The uncommitted grocery test checks the new explicit `GetByID` query and returned IDs.
- [Swagger tests](../internal/swaggerui/swagger_test.go) check enabled/disabled routes and registered method/path parity with the YAML. They do not exercise a browser, CDN or actual endpoint contracts.

No repository test files were found for sessions or refresh tokens; no dedicated JWT or auth middleware test files, real-MySQL integration suite, migration tests, or dedicated transaction-manager tests were found. There are no automated end-to-end or concurrency tests in the repository. `sqlmock` simulates SQL calls: it does not validate migration SQL, actual column order, MySQL changed-row behavior, FK rules, locking or rollback.

Important missing cases: login transaction failure without issuing tokens; refresh expiry/reuse/rotation/rollback; session ownership and revocation; JWT algorithm/type/expiry/invalid claims; logout repeat/unknown/revoked token policy; parallel refresh and logout with barriers and actual row locks; duplicate writes and no-op updates; migration fresh/upgrade/crash/restart; cross-user access against real DB.

## 7. Infrastructure, security and operations

| Area | Current state | Needed before public production |
|---|---|---|
| Docker | Multi-stage Go build, Alpine runtime; binary and migrations copied. Compose defines app + MySQL 8 and a named persistent volume. | Test image and runtime; non-root runtime, image scanning, pinning policy and deploy-specific configuration as appropriate. |
| Startup/readiness | App pings DB once. Compose `depends_on` gives ordering, not MySQL readiness; restart may retry. | Health/readiness endpoints, retry/backoff strategy and tested startup behavior. |
| Config/secrets | Optional `.env` and process environment; `.env` currently ignored. JWT secret length checked; DB fallback values exist. | No tracked example file was found. Use explicit production config, secret management and rotation; verify auth expiry values at startup. |
| Secret history/build | `.env` is not tracked in current HEAD but appears in local Git history. No `.dockerignore`; build context/intermediate build stage can contain local `.env`. | Review history privately for real exposed values and rotate any affected secrets; exclude secrets and unnecessary files from build context. Do not print secrets. |
| Transport/browser | App-level TLS configuration and production ingress are not present in the reviewed repo. CORS permits any origin, Authorization and PATCH, with credentials false. | Terminate TLS safely; define allowed origins. Cookie-based browser auth would require credentials-enabled specific origins and an appropriate CSRF and cookie policy. |
| CI/CD | [Go workflow](../.github/workflows/go-ci.yml) runs golangci-lint v2.5, Go tests, then build after both pass. Push triggers are `main` and `feature/*`; PRs target `main`. | Add vet/race where appropriate, real DB tests, build/security checks, deployment and environment protection. Actual remote CI status not checked. |
| Logging/observability | Zap production logger and Gin default request/recovery logging. | Add request correlation, metrics, tracing, useful dashboards/alerts and careful PII handling. |
| Lifecycle | No app health endpoints or graceful shutdown found; DB pool is globally stored. | Add health/readiness, HTTP timeouts, graceful shutdown and connection cleanup. |
| Deployment | Docker files are present; no Kubernetes, Helm, GCP infrastructure or deployment pipeline found. | A secure staged deploy, secret delivery, backups and restore drills, monitoring and rollback are launch requirements; orchestration choice is separate. |

## 8. Frontend readiness

No frontend application, package manifest or React source was found in this repository. The versioned REST API, JSON error envelopes and OpenAPI document are useful starting points. They do not yet constitute a complete customer/vendor marketplace API.

For a future React client:

- Decide where access tokens live and how the client recovers a session. Current API returns both tokens in JSON; it does **not** provide HttpOnly cookies.
- If adopting HttpOnly refresh cookies, design `Secure`, `SameSite`, domain/path and expiry settings, credentialed CORS with explicit origins, and CSRF defenses together; verify behavior in browsers. This is a proposed change, not current behavior.
- Serialize refresh calls within and across tabs and handle lost responses: repeated use of a rotated token can revoke the whole session. A client must replace tokens together and handle a rejected refresh by returning to login.
- Add UI-ready registration conflict/validation errors, reliable profile updates and stable error codes. The grocery create response currently lacks an ID; agree on a contract before building a UI around it.
- Role-based navigation requires server-side roles and shop permissions first; hiding a UI route is not authorization.
- Browser token theft/XSS, logout, expiry, tab coordination and refresh race cases need tests. Rate limiting and production TLS are prerequisites for public auth.

## 9. Git state and documentation

At audit time, local branch `main` and the locally stored `origin/main` reference both point to `a7b58c4`, a merge commit for PR #17 (OpenAPI/Swagger). No fetch or remote API call was made, so **current remote merge/branch status is not independently verified**.

Existing uncommitted files before creating this report:

- Modified: `internal/repo/grocery_list/repository.go` and its `repository_test.go` (explicit `GetByID` columns and matching mock).
- Untracked: `docs/ROADMAP.md`, `docs/PROJECT_STATE.md`, `docs/database-schema.md`, `docs/dependency-map.md`, `docs/decisions/001-session-authentication.md`, `docs/features/authentication.md`, and `docs/features/openapi-swagger.md`.
- This report is an additional untracked file. No commit or push was made.

Documentation discrepancies to review later:

- [ROADMAP.md](ROADMAP.md) is a historical baseline and lists `DELETE /api/v1/users/me` and old `_msg`/`_status` envelopes. The current router has no user-delete route and uses the centralized `message`/`data`/`meta` and `error` format.
- [PROJECT_STATE.md](PROJECT_STATE.md) describes the old local folder and says merge/route and Swagger details need confirmation. Local history shows PR #17 merged at `a7b58c4`, and the router/spec comparison passes; current remote freshness and live client/UI behavior remain unverified.
- [features/openapi-swagger.md](features/openapi-swagger.md) says source and test inspection are pending; source, spec validation and in-process tests have now been checked here, while browser/import checks are still pending.
- [dependency-map.md](dependency-map.md) notes the older `GetByID SELECT *` mismatch. That applies to committed HEAD, but the current working tree has an uncommitted explicit-column fix.
- [Readme.md](../Readme.md) gives GraphQL examples even though GraphQL startup is disabled and incomplete. Its host-network Docker example and database-user instructions need environment-specific review.

## 10. Feature status summary

**Status meanings:** “Implemented and verified” means code and the specific evidence named here were checked; it does not mean production-ready. “Implemented but testing pending” means a code path exists without sufficient dedicated verification. “Partially implemented” means only part of the intended feature exists. “Not implemented” means no relevant implementation was found. “Unable to verify” means the evidence was unavailable.

| Feature | Implementation status | Testing status | Relevant source | Pending improvements |
|---|---|---|---|---|
| Registration/password hashing | Implemented and verified | Unit/mocked SQL tests pass; no live signup run. | `internal/handler/user_handler.go`, `internal/service/user/service.go`, `internal/repo/user/repository.go` | Duplicate handling, bcrypt limit, rate limits, verification. |
| Login/access JWT | Implemented and verified | Mocked login and generated-token check pass; middleware negative cases missing. | `internal/service/user/service.go`, `pkg/jwt/jwt.go` | Full JWT and login transaction failure tests. |
| Refresh rotation / reuse | Implemented but testing pending | No dedicated refresh/reuse service test or real concurrent DB test found. | `internal/service/user/service.go`, `internal/repo/refresh_token/` | Replay policy, rotation, rollback and race tests. |
| Session checks / logout | Implemented but testing pending | No dedicated middleware/session repository/logout regression suite. | `internal/middleware/auth.go`, `internal/repo/session/` | Real-DB and middleware tests; session management/cleanup policy. |
| User profile | Implemented and verified | Handler/service mock tests pass. | `internal/handler/user_handler.go`, `internal/service/user/service.go` | No-op/duplicate error semantics and real DB tests. |
| Personal grocery list | Implemented and verified | Unit/mock tests pass for current uncommitted working tree. | `internal/handler/grocery_handler.go`, `internal/repo/grocery_list/` | Commit/review lookup fix; real-MySQL ownership and no-op tests. |
| Customer/vendor/shop | Partially implemented | Schema metadata observed; no API tests because workflows are absent. | `internal/migrations/003*`–`005*` | Implement onboarding, permissions, shop management. |
| Product catalogue/inventory | Not implemented | No relevant implementation tests. | Existing `grocery_list` is personal data. | Model products, shop listings, price and stock. |
| Orders/cart/payment/delivery | Not implemented | No relevant implementation tests. | No corresponding API/migrations found. | Define domain and safe order/stock/payment flows. |
| REST/OpenAPI | Implemented and verified | OpenAPI validator and route comparison pass; live browser/import pending. | `api/swagger.yaml`, `internal/swaggerui/` | Contract tests, CDN availability, client import. |
| GraphQL | Partially implemented | Builds as part of Go suite; no active runtime verification. | `api/graph/`, `internal/gqlServer/` | Authentication, ownership, schema/code generation alignment. |
| MySQL migrations | Implemented but testing pending | Current local metadata inspected; fresh/upgrade/concurrent migration tests missing. | `internal/migrations/`, `migrations/migration.go` | Address version reuse and safe migration process. |
| CI | Implemented but testing pending | Workflow inspected; remote run not checked. | `.github/workflows/go-ci.yml` | DB integration, vet/race, image and deployment checks. |
| Frontend | Not implemented | No frontend files found in this repo. | Repository root. | React application and browser authentication plan. |
| Redis/Kafka/gRPC/Kubernetes/GCP | Not implemented | No implementation to verify. | No relevant service/config found. | Optional learning/scaling after a working monolith and measured need. |
| Running Docker image / production deployment | Unable to verify | Docker engine access denied; no deployment evidence. | `Dockerfile`, `docker-compose.yaml` | Test locally and define staging/deployment. |

## 11. Issues and recommendations

### Critical bugs / deployment risks

- **Migration version reuse:** Historical files and current files share numeric versions with different meanings. A previously initialized database may skip required schema changes or fail a later FK migration. Verify affected environments and design a forward-only reconciliation and backup/restore plan; do not delete a volume as a shortcut. The inspected local schema is currently aligned.
- **No confirmed active critical exploit was demonstrated by this audit.** Real-MySQL and security tests are still needed before drawing a production-safety conclusion.

### Security issues

- Public authentication lacks rate limits and abuse controls. Add measured controls around registration/login/refresh and security monitoring.
- The refresh token is exposed to the client as JSON. Agree on a browser storage and threat model; if moving to cookies, implement CSRF/CORS/cookie settings together.
- Current config has development DB fallbacks, and historical Git commits contain a tracked `.env`. Audit and rotate any actual historical secrets; exclude `.env` from Docker build context.
- Password maximum is not validated against bcrypt's 72-byte limit; long inputs can produce 500. Define byte-aware validation and a safe client error.
- Authentication comparisons may have a timing difference for unknown users; assess and test a mitigation. The JWT secret length check alone does not establish randomness or production secret delivery.
- Wildcard CORS and externally loaded Swagger UI assets require review before public deployment; Swagger routes are disabled by default.

### Functional issues

- MySQL changed-row semantics mean submitting an unchanged grocery update can return 404; unchanged user updates can return 500. Distinguish “matched but unchanged” from “not found” and add real-MySQL tests.
- Duplicate registration/profile email or phone returns 500, not a conflict response.
- Zero quantity is rejected by current grocery DTOs, price unit/currency is undefined, and creation returns no resource ID. Decide the API contract before presenting this as stock management.
- `GetByID` had a `SELECT *` scan-order issue in committed HEAD; an explicit-column change exists in the working tree and passes mocks. Verify it against MySQL before merging. Some repository parameters such as requested field lists remain unused or tightly coupled.
- GraphQL is disabled and not ready for authenticated ownership; README examples should not imply otherwise.

### Architecture improvements

- Keep the modular monolith while domain boundaries and single-database transactions are sufficient. Review direct DB dependencies in middleware, global config/DB state and SQL transaction types crossing service/repository interfaces as testability needs grow.
- Make migrations safe for concurrency, crash recovery, checksums/version history and missing files. Introduce graceful shutdown, timeouts and readiness.
- Registration hashes the password while a DB transaction is open; consider moving expensive work outside the transaction while preserving validation and atomic writes.

### Performance improvements

- Measure the two MySQL reads per protected request and DB pool behavior. Any caching must preserve the required revocation guarantees.
- Add pagination, suitable indexes and query plans when measured access patterns require them. Current grocery and user lists are unbounded.
- Do not introduce partitioning, sharding, Kafka or microservices before data volume, ownership boundaries or operational needs justify them.

### Missing tests

See section 6. Highest priority is real isolated MySQL migration and transaction tests; authentication middleware/JWT tests; refresh rotation/replay/logout race tests with explicit barriers; and actual ownership and no-op update tests. Add a race-detector job for Go memory races, but it does not prove MySQL lock correctness.

### Documentation issues and future enhancements

Reconcile the outdated notes identified in section 9 with current source. Add API examples and a maintained environment template without real secrets. Product catalogue, vendor approval, cart, checkout, inventory, payments, delivery, Redis, Kafka and service extraction are future work, not existing capabilities.

## 12. Recommended next steps and dependencies

These are priorities for a later roadmap, not implementation instructions for this audit.

1. **Preserve and establish the baseline:** review the uncommitted grocery lookup fix, test it on an isolated real MySQL database, reconcile the old documentation, and confirm remote/CI state. Resolve migration-version history before changing a long-lived database.
2. **Required authentication and security foundation:** add real-DB and middleware/JWT tests for login, refresh, logout, replay, lock/rollback and session invalidation; address rate limits, secret handling, duplicate/no-op errors, password limits, TLS, health and safe migrations.
3. **Agree on browser session design:** decide cookie/access-token policy, CORS/CSRF, refresh coordination and error handling; build a small registration/login/profile UI once its API contract is settled.
4. **Define roles and ownership:** design customer/vendor/staff/admin authorization and shop relationships before exposing vendor and shop workflows. Then add vendor onboarding and shop management with cross-tenant tests.
5. **Build one end-to-end commerce flow:** define product/listing and inventory models; add customer browse/cart/order, atomic stock handling and a simple fulfillment/payment strategy. Add a thin UI for each completed API slice.
6. **Production readiness:** complete deployment configuration, CI with isolated dependencies, logging/metrics/tracing, backup/restore, load/security testing and staging before a controlled launch.
7. **Optional distributed-systems learning:** introduce Redis when measured read load benefits; messaging and an outbox when an actual asynchronous workflow needs reliable delivery; consider service boundaries only when independently deployable domains and operational capacity justify them. Kubernetes/GCP are deployment choices and learning goals, not substitutes for the preceding correctness work.
