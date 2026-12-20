# Part 04 — Automated authentication and session tests

Last updated: 2026-12-20
Status: Implemented and verified locally on branch `feature/04-auth-tests` (base commit `85bd460`); PR, CI, and merge pending. Not a production-readiness certification.
Prerequisite: Part 03 completed and merged via PR #21 (`61a1682`).
Next milestone: Part 05 — Authentication rate limiting and abuse protection.

## 1. Business goal and scope

Lock down KiranaConnect's authentication and session guarantees with automated unit tests and real PostgreSQL integration tests before adding rate limiting (Part 05) and browser auth UI (Part 06).

No production code, database schema, migration, API contract, or React UI was changed.

## 2. Changes by file

| File | Change |
|---|---|
| `pkg/jwt/jwt_test.go` (new) | Unit tests for `GenerateAccessToken`, `ValidateAccessToken`, `GenerateRefreshToken`, and `HashRefreshToken`: valid round-trip, claims check, invalid duration, empty/malformed token, wrong secret, wrong algorithm (`HS384`, `HS512`, `none`), missing/expired `exp`, future `iat`, wrong/missing/non-string `type`, randomness/encoding length, and deterministic SHA-256 digest. |
| `internal/middleware/auth_test.go` (new) | Unit tests for `AuthMiddleware` using minimal repository stubs: valid pass-through (verifying DB email overrides stale JWT email claim), missing/non-Bearer/empty header, invalid JWT, invalid/missing `user_id` and `session_id` claims, missing/revoked/wrong-owner/expired session, missing/inactive user, and session/user DB errors. Verifies downstream handlers are never called on failure. |
| `internal/service/user/service_test.go` (modified) | Appended unit tests reusing existing mocks and `configureLoginTest`: inactive login, login session/refresh/commit failures returning no tokens, refresh success capped at session expiry, unknown/expired/logout-revoked tokens (no compromise), rotation-revoked reuse (compromise), inactive user, wrong-owner/revoked/expired session, `RevokeForRotation=false` race recheck triggering compromise, replacement insert rollback, unknown-token idempotent logout, and active logout. |
| `internal/service/user/auth_integration_test.go` (new, `//go:build integration`) | Isolated PostgreSQL 17 integration suite (runs only with `-tags=integration` and `TEST_DB_DSN`). Covers full login -> rotation -> reuse compromise -> immediate access invalidation, session isolation and repeated logout, inactive account rejection, composite `(session_id, user_id)` FK violation (`23503`), expiry cap and expired-token non-compromise, scoped `BEFORE INSERT` trigger rollback and recovery, deterministic `pg_stat_activity` (`wait_event_type = 'Lock'`) proof for `SELECT ... FOR UPDATE`, and concurrent refresh/logout race test. |

Existing tests in `internal/repo/session/repository_test.go`, `internal/repo/refresh_token/repository_test.go`, `internal/infra/transaction_manager_test.go`, and `internal/middleware/request_id_test.go` were inspected and retained without duplication.

## 3. Database, migrations and API contracts

- **Database / migrations:** No schema or migration changes (versions `001`–`008` unchanged). Integration tests ran against the isolated `kirana-test-postgres` container on `127.0.0.1:5433` and cleaned up their own rows via `t.Cleanup`.
- **API contracts:** Unchanged. All 11 registered routes and `api/swagger.yaml` remain as completed in Part 03.
- **React UI:** Not applicable (no frontend yet).

## 4. Important design choices and code review findings

- **Build-tag isolation (`//go:build integration`):** Normal `go test ./...` skips `auth_integration_test.go` so CI/local unit runs stay fast with no database dependency. Passing `-tags=integration` with `TEST_DB_DSN` executes the real PostgreSQL proofs (and skips cleanly if `TEST_DB_DSN` is unset).
- **No secrets in code or logs:** `TEST_DB_DSN` was read in memory from the running test container and unset immediately after the test run.
- **Deterministic lock proof:** `TestIntegration_LockContention_FORUPDATEBarrier` holds a real `SELECT ... FOR UPDATE` lock on `sessions` in `tx1`, launches `Logout` in a goroutine, and polls `pg_stat_activity` for `wait_event_type = 'Lock'` before committing `tx1`—directly proving PostgreSQL row-level blocking rather than relying on timing sleeps alone.
- **Strict replay policy review:** Only tokens revoked with reason `rotation` trigger `compromised` revocation of the session and remaining active tokens. Tokens revoked for `logout`/`compromised` and normally expired tokens do not.
- **Owner invariant review:** Protected in PostgreSQL by composite FK `(session_id, user_id) -> sessions(id, user_id)` (verified with error `23503`) and checked in Go inside `Refresh()` and `AuthMiddleware()`.

## 5. Actual test commands and results

### Tested locally in this session (2026-12-20)

| Command | Result |
|---|---|
| `go test -count=1 -v ./pkg/jwt` | Passed (all tests and 12 invalid-token subtests). |
| `go test -count=1 -v ./internal/middleware` | Passed (success, 15 auth failure subtests, and all request ID tests). |
| `go test -count=1 -v ./internal/service/user` | Passed (all 27 tests/subtests). |
| `go test -tags=integration -count=1 -v ./internal/service/user -run TestIntegration` (with `TEST_DB_DSN` targeting isolated `kirana-test-postgres` on port `5433`) | Passed (all 8 integration tests, including `pg_stat_activity` lock-wait proof, rollback/recovery, FK `23503`, and concurrent refresh/logout). |
| `go build ./...` | Passed. |
| `go test -count=1 ./...` | Passed (16 tested packages). |
| `go vet ./...` | Passed. |
| `git status -sb` | On `feature/04-auth-tests`; only the 4 test files listed above modified/untracked. |

### Skipped / unverified / historical

- **Go race detector (`go test -race`):** Skipped locally because `go env CGO_ENABLED` returned `0` on this Windows host. Remember: `-race` checks Go memory races, not PostgreSQL row locks. Run `-race` in a Linux/Docker Go environment or CI when available.
- **PR, CI, and merge:** Not yet run or merged.
- **Historical manual checks:** Earlier manual/PowerShell/MySQL/PostgreSQL auth checks remain documented separately in `PROJECT_STATE.md` and `docs/features/authentication.md`; they are not combined with the automated evidence above.

## 6. Known risks and unresolved items

1. **Non-positive access token expiry config:** `GenerateAccessToken` parses `JWTAccessExpiry` but does not reject `<= 0` durations (`0s`, `-1m`), which would issue already-expired tokens.
2. **Defense-in-depth in `Logout` / `revokeSessionOnReuse`:** Both ignore the `session` returned by `GetByIDForUpdate` and rely on the DB composite FK `(session_id, user_id)` rather than also asserting `session.UserID == token.UserID` in Go.
3. **Strict replay trade-off:** A legitimate duplicate refresh request or lost-response retry can trigger `compromised` revocation. The future React client (Part 06) must serialize refresh calls within and across tabs.
4. **Logout with rotated/expired refresh tokens:** Current design allows old rotated or expired refresh tokens to revoke their associated session; review this policy before public launch (Part 09).
5. **Rate limiting and browser security:** Not implemented yet (Parts 05 and 06).
6. **Go `-race` coverage:** Pending a CGO-enabled Linux/CI run.

## 7. Rollback and operational notes

No database or runtime rollback required. Reverting this PR removes only test files and has zero effect on running services or stored data.