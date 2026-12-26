# KiranaConnect — Authentication and Session Management

Last updated: 2026-12-19
Status: Core implementation completed; manual functional tests passed as reported.
Roadmap: [ROADMAP.md](../ROADMAP.md) · [PROJECT_STATE.md](../PROJECT_STATE.md)
Git commit / PR: Part 02 merged via PR #20; Part 03 commit/PR/merge not confirmed.

## 1. Purpose

Authentication identifies the user. Session management controls how long a login remains valid and allows individual login sessions to be revoked.

KiranaConnect uses short-lived JWT access tokens, random refresh tokens and server-side sessions in PostgreSQL. This lets customers stay logged in without entering their password every 15 minutes, while allowing the backend to reject tokens after logout or suspicious reuse.

This document records the implemented design and reported tests. It is not a fresh code audit or a claim that authentication is ready for public production use.

## 2. Main features

| Feature | Behaviour |
|---|---|
| Registration | Create an account and store a bcrypt password hash. |
| Login | Validate credentials and account status; create a session and return two tokens. |
| Access token | Signed JWT, valid for 15 minutes by default. |
| Refresh token | Random opaque token, valid for up to 7 days by default. |
| Token hashing | Store SHA-256 refresh token hashes, not raw tokens. |
| Rotation | Replace the refresh token and revoke the previous one. |
| Reuse detection | Reusing a rotated token triggers revocation of its session. |
| Session isolation | Each successful login has its own session ID. |
| Pessimistic locking | Serialize authentication writes for the same session. |
| Atomic transactions | Related writes succeed together or roll back. |
| Idempotent logout | Repeated logout requests leave the session revoked. |
| Sliding expiration | Renew refresh token lifetime on successful rotation. |
| Absolute expiration | Session lifetime is fixed at 30 days by default. |
| Immediate access token invalidation | Subsequent protected requests reject revoked or expired sessions even if the JWT is still valid. |

## 3. Architecture and source files

```text
Client (Hoppscotch / future React UI)
    -> Gin routes and handlers
    -> UserService
    -> User, Session and Refresh Token repositories
    -> PostgreSQL

Protected request
    -> AuthMiddleware (JWT + session + user checks)
    -> Protected handler
```

| Path | Responsibility |
|---|---|
| `cmd/server/main.go` | Create and inject repositories, transaction manager, services and handlers. |
| `internal/handler/routes.go` | Register public and protected API routes. |
| `internal/handler/user_handler.go` | Bind requests and return HTTP responses. |
| `internal/service/user/service.go` | Register, Login, Refresh, Logout and reuse detection. |
| `internal/repo/user/` | User data access. |
| `internal/repo/session/` | Create, read, lock and revoke sessions. |
| `internal/repo/refresh_token/` | Store token hashes, look up tokens, rotate and revoke tokens. |
| `internal/infra/transaction_manager.go` | Begin, commit and roll back transactions. |
| `internal/middleware/auth.go` | Validate access JWT and associated session and user. |
| `internal/models/session.go` | Session model and revocation reasons. |
| `internal/models/refresh_token.go` | Refresh token model and revocation reasons. |
| `internal/dto/auth.go` | Login, refresh and logout DTOs. |
| `pkg/jwt/jwt.go` | Access token generation and validation. |
| `pkg/jwt/refresh_token.go` | Secure random refresh token generation and hashing. |
| `internal/config/config.go` | Authentication configuration. |

These are the known paths; check the current repository before changing code. The latest reported Go module is `github.com/GowthamMuddusetty/kirana-connect`.

## 4. Database design

Database: `kirana` (PostgreSQL 17). Native UUIDs; TIMESTAMPTZ; composite session-owner foreign key.

```text
users 1 ---- many sessions 1 ---- many refresh_tokens
```

### users

Stores account identity, name, email, phone, bcrypt password hash, active/inactive status and timestamps. Email and phone are unique; email is normalized to lowercase. Both duplicate errors map to conflicts.

### sessions

| Column | Purpose |
|---|---|
| id | Unique session UUID. |
| user_id | Account that owns the session. |
| expires_at | Fixed absolute expiry; never extended by refresh. |
| revoked_at | NULL until revoked. |
| revocation_reason | `logout`, `compromised` or `admin`. |
| created_at | Session creation time. |

### refresh_tokens

| Column | Purpose |
|---|---|
| id | Unique refresh token record UUID. |
| user_id | User associated with the token. |
| session_id | Session associated with the token. |
| token_hash | Unique SHA-256 hash (`BYTEA`, exactly 32 bytes). |
| expires_at | Refresh token expiry. |
| revoked_at | NULL until revoked. |
| revocation_reason | `rotation`, `logout` or `compromised`. |
| created_at | Token creation time. |

Refresh tokens belong to sessions, and sessions belong to users. Foreign keys restrict parent deletion in the known schema. Retaining rotated token hashes enables reuse detection.

Known migrations: `006_create_sessions_table.up.sql` and `007_create_refresh_tokens_table.up.sql`. The session migration was edited during disposable local development to add `expires_at TIMESTAMP NOT NULL` (historical MySQL change). For a deployed database, use a new forward migration with an appropriate backfill; do not delete its volume or rewrite applied migrations.

## 5. Configuration

| Environment variable | Development default / purpose |
|---|---|
| `JWT_ACCESS_EXPIRY` | `15m` |
| `JWT_REFRESH_EXPIRY` | `168h` (7 days) |
| `SESSION_ABSOLUTE_EXPIRY` | `720h` (30 days) |
| `JWT_SECRET` | Secure random signing secret; never commit. |

Validate positive durations and signing configuration. Store real credentials in a private environment file or production secret manager. Use placeholders in documentation. Do not expose the root database password to the application container.

## 6. API reference

Development base URL: `http://localhost:1711/api/v1`. JSON requests use `Content-Type: application/json`. All examples below use placeholders or dummy values, not real credentials.

### Register — POST /auth/register

```json
{
  "name": "Example Customer",
  "email": "customer@example.com",
  "phone": "9000000000",
  "password": "EXAMPLE_PASSWORD"
}
```

Expected: `201 Created`.

```json
{
  "message": "user registered successfully"
}
```

Invalid request bodies return `400 Bad Request`.

Duplicate email or phone returns `409 Conflict` with `CONFLICT`. Registration and login reject passwords above 72 UTF-8 bytes; registration requires at least 8 characters. Normalize names and phone numbers by trimming and email by trimming/lowercasing. Passwords and tokens are unchanged. Invalid JSON, unknown fields and trailing JSON return 400.

### Login — POST /auth/login

```json
{
  "email": "customer@example.com",
  "password": "EXAMPLE_PASSWORD"
}
```

Expected: `200 OK`.

```json
{
  "message": "login successful",
  "data": {
    "access_token": "ACCESS_TOKEN",
    "refresh_token": "REFRESH_TOKEN"
  }
}
```


Wrong credentials: 401. Inactive account: 403. Session/token write or commit failure: 500 without tokens. A new session is created for each successful login.

### Refresh — POST /auth/refresh

```json
{
  "refresh_token": "CURRENT_REFRESH_TOKEN"
}
```

Expected: `200 OK` with `message: "tokens refreshed successfully"` and new access and refresh tokens in `data`. No access token is required; refresh can happen before access token expiry.

Unknown, revoked or expired refresh tokens and invalid sessions return `401 Unauthorized` with error code `INVALID_TOKEN`. A database failure returns 500. The client must replace the old refresh token after a successful response.

### Logout — POST /auth/logout

```json
{
  "refresh_token": "REFRESH_TOKEN"
}
```

Expected: `200 OK` with `message: "logged out successfully"`. Repeated or unknown-token logout is designed to return success. Infrastructure failure returns 500. Malformed bodies return 400.

### Protected profile — GET /users/me

```http
Authorization: Bearer ACCESS_TOKEN
```

Expected: `200 OK` with user details in `data` when the token, session and account are valid. A revoked or expired session returns `401 Unauthorized` with the following standardized error response:

{"error":{"code":"INVALID_SESSION","message":"invalid or expired session"}}

## 7. How the authentication flows work

### Login

1. Fetch the user by email, compare the bcrypt hash and check that the account is active.
2. Generate a unique session ID, access JWT and random refresh token.
3. Set session expiry to the current time plus the configured absolute lifetime.
4. Set refresh expiry to the earlier of the normal refresh expiry and session expiry.
5. In one transaction, create the session and store the refresh token hash.
6. Return both tokens only after successful commit. If the transaction fails, return 500 without tokens.

### Refresh token rotation

1. Hash the incoming token and look up its record.
2. Reject unknown, expired or revoked tokens; invoke reuse detection for already rotated tokens.
3. Check that the account is active and prepare new tokens.
4. Begin a transaction and lock the session row with `GetByIDForUpdate()`.
5. Check session ownership, revocation and absolute expiration.
6. Conditionally revoke the old refresh token using `RevokeForRotation()`; verify `RowsAffected()`.
7. Insert the new refresh token hash in the same transaction, keeping the same session ID and capping expiry at the session deadline.
8. Commit, then return the new tokens. If rotation fails because the old token was already used, the known implementation rechecks the token and invokes reuse detection outside the failed transaction.

The original session expiry does not change. Rotation does not automatically revoke earlier access JWTs while the session is active.

### Reuse detection

If R1 was rotated into R2 and someone sends R1 again, the backend cannot know whether that person is the original user or a thief. It treats the reuse as suspicious.

`revokeSessionOnReuse()` checks that the old token was revoked for `rotation`, locks the associated session and revokes the session and its remaining refresh tokens within one transaction. R1 retains its original `rotation` reason; R2 and the previously active session receive `compromised`. Previously recorded revocation reasons are preserved by conditional updates.

A token revoked for `logout` is simply rejected, not treated as evidence of theft. Normal expiration alone is also not evidence of compromise.

### Logout

Look up the refresh token hash. If no record exists, return success. Otherwise lock the associated session, revoke it and revoke its remaining unrevoked refresh tokens in one transaction. Conditional updates preserve existing revocation timestamps and reasons. This affects only that session, not all sessions of the user.

Current design also permits an old rotated or expired refresh token to revoke its associated session. This is a deliberate policy to review before public release, since possession of an old token can cause unwanted logout.

### Protected API authorization

The access JWT includes `user_id`, `email`, `session_id`, `type`, `iat` and `exp` in the known design. Middleware validates the HS256 signature, expiry and token type, checks UUID claims, looks up the session and rejects missing, revoked, expired or wrong-owner sessions. It also checks that the user exists and is active before allowing the handler to run.

This means access tokens become unusable for new authorization checks after session revocation commits. Requests already authorized and in progress are not automatically cancelled.

## 8. System design concepts learned

| Concept | Simple example in KiranaConnect |
|---|---|
| Hashing | A stolen database token hash cannot directly be used as the original random refresh token. |
| Session isolation | Logging out on mobile does not log the customer out on their laptop. |
| Race condition | Two requests try to rotate the same refresh token simultaneously. |
| Pessimistic locking | The first transaction locks a session row using `SELECT ... FOR UPDATE`; another writer using the same lock waits. |
| Conditional update | `revoked_at IS NULL` and valid expiry prevent an already revoked/expired token from being rotated. |
| Atomicity | If inserting R2 fails, revoking R1 is rolled back. |
| Idempotency | Logging out twice has the same final state as logging out once. |
| Sliding expiration | A valid refresh normally extends refresh validity by another seven days. |
| Absolute expiration | A session still ends at its fixed deadline even if the user refreshes frequently. |
| Immediate invalidation | A valid JWT is rejected if its associated session has been revoked. |
| Dependency injection | Repositories and transaction manager are provided to services instead of constructed inside business methods. |

### Important concurrency detail

The session row is locked, not the whole sessions table. All competing session-writing operations must follow the same locking protocol. The refresh-token update itself also obtains database write locks.

Two possible duplicate refresh paths exist: the second request reads the already rotated token before entering the transaction, or both requests initially read an active token and the second fails the conditional update after the session lock becomes available. Both paths can trigger reuse detection. A successful response from the first request does not guarantee its newly issued tokens remain usable after the second request revokes the session.

## 9. Testing evidence

These tests were performed or reported in the previous development conversation. No new tests were run to create this document.

| Scenario | Result |
|---|---|
| Register and login | Passed: 201/200; session and hashed token records created. |
| Refresh rotation | Passed: 200; old token revoked, new token created, session ID unchanged. |
| Reuse detection | Passed: 401; session and new token marked compromised. |
| Refresh after compromise | Passed: 401. |
| Session isolation | Passed: logout of one login did not prevent refreshing another. |
| Concurrent refresh (PowerShell jobs) | Passed observed outcome: one 200, one 401; session compromised. Actual lock waiting not directly established. |
| Repeated logout | Both returned 200; final reason logout. Before/after timestamp comparison not recorded. |
| Refresh after logout | Rejection reported. |
| Expired refresh token | Passed: 401; no replacement; no compromise marker. |
| Unknown refresh token | Passed API response: 401. Database unchanged not independently verified. |
| Transaction rollback and recovery | Passed: temporary INSERT-failure trigger produced 500; old token stayed valid; retry returned 200 after trigger removal. |
| Session creation with absolute expiry | Passed: 30-day session and 7-day refresh lifetime. |
| Rotation preserves session expiry | Passed: session expiry unchanged. |
| Refresh expiry cap | Passed: shortened session deadline matched new refresh token expiry. |
| Expired session with otherwise valid refresh token | Passed: 401; no new token. |
| Protected profile with valid session | Passed: 200. |
| Access token after logout | Passed: 401, invalid or expired session. |
| Access tokens after reuse detection | Both old and new access tokens rejected with 401, as reported. |
| Access token after session expiry | Passed: 401, as reported. |

Latest reported verification (2026-12-01): `go build ./...`, `go test ./...` and `go vet ./...` passed. Existing tests were cached; several authentication packages reported no test files. `git diff --check` showed Windows line-ending warnings only.

To verify a fresh build and tests locally:

```powershell
go build ./...
go test -count=1 ./...
go vet ./...
git diff --check
```

Use a disposable test database and never share real tokens in logs, screenshots or committed documentation.

## 10. Pending improvements before public release

- [ ] Add full authentication middleware, JWT and service/handler session regression tests in Part 04. Session/refresh repository tests pass; Part 03 adds request ID middleware tests (not comprehensive auth tests).
- [ ] Test actual login failures at session insert, refresh insert and transaction commit: no tokens should be returned. Part 03 handler generic-500 coverage passed; real auth rollback remains pending.
- [ ] Prove actual database lock contention with coordinated transactions; test concurrent refresh/logout and reuse revocation failure.
- [x] Apply [Part 05 rate limits](05-auth-rate-limiting.md) to login, register and refresh.
- [ ] Implement RBAC and resource-level authorization (customers, vendors, administrators and staff).
- [ ] Add password reset/change, email/phone verification and account/session management.
- [ ] Review whether expired or rotated refresh tokens should be accepted for logout; verify ownership consistency and revocation policy.
- [ ] Plan cleanup of expired sessions/tokens without deleting reuse-detection evidence prematurely; document retention rules.
- [ ] Review error mapping for user lookup failures and distinguish invalid credentials from database outages.
- [ ] Review account deactivation and existing delete behaviour with restricted foreign keys.
- [ ] Add HTTPS, restricted CORS, trusted proxy settings, secure client token storage, secret rotation and redacted security logs.
- [ ] Validate duration configuration at startup and review time handling near expiry boundaries; consider capping JWT expiry to the session deadline in addition to server-side checks.
- [ ] Keep immediate invalidation guarantees if session caching is introduced; do not accept stale active-session cache entries after logout.

## 11. React integration (planned)

Build the authentication UI alongside the backend foundation, not after all business modules are complete.

- Registration, login, profile and logout screens using React + TypeScript.
- A shared API client with authentication error handling and protected routes.
- Decide secure browser token storage before implementing the UI. Prefer a reviewed HttpOnly, Secure, appropriately SameSite refresh-cookie approach (requires backend contract changes and CSRF controls where applicable); do not blindly persist raw tokens in localStorage.
- Coordinate refresh requests within and across tabs so only one rotation happens for a given token. Otherwise legitimate duplicate requests may revoke the session.
- Retry eligible failed requests at most once after successful refresh; do not create infinite retry loops or blindly replay non-idempotent writes.
- Clear authentication state on confirmed session expiration or revocation. Distinguish network/server failures from unauthorized responses.
- After RBAC, introduce role-specific navigation while keeping permission enforcement on the backend.
- Add frontend tests for login, protected routes, refresh coordination, logout and expired sessions.

No completed React authentication UI has been confirmed yet.

## 12. Completion and handoff

Core authentication is implemented and the planned manual scenarios have been exercised. Production hardening is still pending. Check the latest branch, commit and PR status before recording a merge as complete.

Part 01 additional runtime evidence (2026-12-02): registration/login for two dedicated test accounts and both logouts succeeded; User B’s protected request after logout returned 401 INVALID_SESSION. User A’s post-logout access rejection was not independently retested. Duplicate registration returned 500. These checks used the existing development database, not an isolated database. Historical refresh/concurrency checks above were not repeated. Follow roadmap V3.0: Part 02 safe migrations, Part 03 API conventions, Part 04 automated authentication tests, Part 05 rate limiting, Part 06 browser authentication and React foundation.

For a new ChatGPT conversation, provide this file, `../PROJECT_STATE.md`, `../ROADMAP.md`, and the relevant current source files. Ask the assistant to inspect the existing implementation first, explain one small step in simple words, and wait for confirmation before continuing.

## Part 02 PostgreSQL verification (2026-12-12)

Core registration, login, profile, refresh rotation, reuse rejection, compromised-session access rejection and logout were exercised locally. Logout-specific immediate access invalidation remains inconclusive; refresh after logout not reported. Session and refresh repository tests pass; deterministic auth concurrency, real rollback and JWT/middleware suites remain pending. See [Part 02 report](02-safe-migrations.md). Historical MySQL tests above remain historical.

## Part 03 update (2026-12-19)

Strict JSON, input normalization, password byte-limit and generic 500 handler tests passed. Duplicate registration email and phone returned 409 on isolated PostgreSQL; duplicate email profile PATCH returned 409 and duplicate phone CONFLICT body was observed (handler test confirms 409). Unchanged profile update returned 200. Request ID header and scoped logging are implemented and tested. Rate-limiting contract is reserved for Part 05; no limiter is active. No session workflow redesign, migration or frontend implementation. For evidence limits and next steps see [Part 03 report](03-api-conventions.md).
