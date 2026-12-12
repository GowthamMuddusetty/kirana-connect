# ADR 001 — Session-based authentication with JWT access tokens

> Database engine choice superseded by [ADR 002](002-postgresql-migrations.md) on 2026-12-12. Session authentication design remains in force; MySQL references below describe the original decision.


- **Project:** KiranaConnect
- **Status:** Accepted for current development; production hardening pending
- **Recorded:** 2026-12-02
- **Related:** [Authentication](../features/authentication.md), [Project state](../PROJECT_STATE.md), [Roadmap](../ROADMAP.md)
- **Commit / PR:** Confirm from Git before recording the merge reference.

## 1. Context

KiranaConnect is a hyperlocal grocery marketplace. Customers, vendors and staff need secure access to protected APIs. A customer should be able to remain logged in while shopping, use multiple devices and log out from one device without affecting the others.

A single long-lived JWT makes logout and token theft difficult to handle: a stolen token may remain usable until its expiry. A single short-lived JWT without a renewal mechanism forces frequent logins.

We need a design that supports secure renewal, individual session revocation, concurrent requests and database failure recovery without adding unnecessary infrastructure.

## 2. Options considered

| Option | Benefit | Drawback |
|---|---|---|
| Single JWT | Simple; signature validation can be stateless. | No built-in immediate revocation or seamless renewal. |
| Opaque server-side session only | Straightforward revocation and session management. | Server-side session lookup is required; client transport and renewal must be designed. |
| JWT access token + refresh token without session tracking | Supports short-lived access and renewal. | Grouping rotated tokens and revoking a particular login requires additional state. |
| JWT access token + opaque refresh token + MySQL session | Supports renewal, reuse detection, per-login revocation and fixed session lifetime. | Requires database reads and transactional writes; more implementation complexity. |

## 3. Decision

Use the fourth approach: short-lived JWT access tokens, random opaque refresh tokens and server-side session records in MySQL.

This is a hybrid, stateful authentication design. Although access tokens are JWTs, protected requests consult server-side session and user state. We do not claim fully stateless authentication.

### Default lifetimes

| Setting | Default |
|---|---|
| Access token (`JWT_ACCESS_EXPIRY`) | 15 minutes |
| Refresh token (`JWT_REFRESH_EXPIRY`) | 7 days (168 hours) |
| Absolute session (`SESSION_ABSOLUTE_EXPIRY`) | 30 days (720 hours) |

These are configurable development defaults, not universal security requirements. Review them before public release.

## 4. Design decisions and reasons

### 4.1 Separate access and refresh tokens

Use access tokens for protected APIs and refresh tokens only for renewal or logout. Access JWTs use HS256 and include the user ID, email, session ID, token type, issued-at time and expiration.

**Why:** Short-lived access tokens reduce exposure, and refresh tokens let users renew access without entering credentials again. JWT signatures protect integrity, not confidentiality.

### 4.2 Store refresh token hashes

Generate refresh tokens using cryptographically secure randomness and store SHA-256 hashes in MySQL. Hash the received token before looking it up. Store password hashes using bcrypt instead.

**Why:** A leaked database hash cannot directly be replayed as a refresh token. Random high-entropy tokens do not need the same slow password-hashing approach as human-chosen passwords.

### 4.3 Create one session per successful login

Each login creates a unique session ID. Every refresh token and access JWT issued for that login refers to the same session.

**Example:** Ravi logs in on mobile (S1) and laptop (S2). Logging out of S1 does not revoke S2. Repeated logins from one device also create new sessions; device identification is not implemented.

**Why:** Session isolation supports independent login lifecycles. Login is intentionally not idempotent.

### 4.4 Rotate refresh tokens and detect reuse

A successful refresh revokes R1 with reason `rotation` and stores R2. Reusing R1 triggers revocation of its session and remaining unrevoked refresh tokens as `compromised`, while retaining earlier revocation reasons.

**Why:** A rotated token must never successfully generate a second token pair. Reuse indicates possible theft, but does not prove theft. A legitimate duplicate request or lost response can trigger the same protection and force re-login.

Tokens revoked for logout are rejected without treating logout itself as compromise. Normal expiration alone is not suspicious activity.

### 4.5 Serialize session writes using pessimistic locking

Use MySQL `SELECT ... FOR UPDATE` on the session's primary-key row inside the transaction. Refresh, logout and reuse-driven revocation follow this locking protocol. Rotation also uses a conditional token update and checks affected rows.

**Example:** If two refresh requests reach the session lock together, the second waits for the first transaction. After the first rotates R1, the second cannot rotate it successfully. If the second instead reads R1 after the first commits, it can detect reuse before entering the rotation transaction.

**Why:** Coordinate changes for one session without intentionally locking the entire sessions table. Other sessions can proceed independently, subject to normal database contention. The refresh-token update also takes database write locks.

### 4.6 Use atomic transactions

Create the session and initial refresh token together. During rotation, revoke the old token and insert its replacement together. During logout or reuse detection, revoke the session and remaining tokens together.

**Why:** If a new token insert fails, the old token revocation must roll back. Return successful token responses only after the relevant transaction commits.

The known refresh flow checks for reuse outside the failed rotation transaction when its conditional update fails. Revocation must commit independently rather than be rolled back by returning an invalid-token error inside its own transaction.

### 4.7 Combine sliding and absolute expiration

On each successful refresh, set the new refresh token expiration to the earlier of `now + refresh lifetime` and the original session expiration. Never extend the session deadline during refresh.

**Example:** A session has two days remaining. A new refresh token receives at most two days, not seven.

**Why:** Users can stay logged in through normal activity but must eventually authenticate again. Expiration checks do not need to modify the revocation reason.

### 4.8 Validate session and account on protected requests

Middleware validates the access JWT, its claims, the session's owner, revocation status and expiry, and the user's active status.

**Why:** A valid JWT must not allow further protected requests after its session has been revoked or expired. This applies to all JWTs for that session, not just the most recently issued one.

Immediate invalidation means subsequent authorization checks against committed state reject the token. It does not automatically cancel already-authorized requests in progress. Access JWT expiry itself is not currently capped at the session deadline; the middleware enforces the deadline.

### 4.9 Keep logout idempotent

A known refresh token identifies the session to revoke. Repeated requests and unknown-token logout return success when there is no infrastructure error. Conditional updates preserve previous revocation timestamps and reasons.

**Why:** Client retries should not create unnecessary errors or repeated state changes.

**Trade-off:** The current implementation also accepts older rotated or expired refresh tokens for logout. This allows someone holding an old token to disrupt that session. Review whether logout should require a currently valid credential before public release.

### 4.10 Use MySQL as the source of truth

Keep session and refresh-token state in the existing MySQL database. Retain rotated token records to support reuse detection. Do not introduce Redis solely because it is a common authentication technology.

**Why:** MySQL provides transactions and row-level locks with our current stack. A future cache must not allow stale active-session data to bypass revocation.

## 5. Consequences and trade-offs

| Advantages | Costs / limitations |
|---|---|
| Independent session revocation | Extra database lookup on protected requests. |
| Secure refresh token storage | Token history requires a retention and cleanup policy. |
| Atomic rotation and revocation | Lock contention and transaction failures must be handled. |
| Strict reuse detection | Legitimate duplicate refreshes can force logout. |
| Immediate rejection after revocation | Requires reliable access to authoritative session state. |
| Configurable maximum lifetime | Users eventually need to log in again. |

If the database cannot validate a session, fail closed rather than authorizing a request based only on the JWT. Log useful errors without recording raw tokens or credentials.

## 6. React integration (planned)

The frontend must coordinate concurrent refresh requests so that only one renewal uses a particular refresh token, including coordination across tabs where applicable. Other eligible requests should wait for the result and retry at most once. Avoid blindly replaying non-idempotent writes.

Before implementing browser authentication, decide on secure token transport and storage. Consider an HttpOnly, Secure refresh cookie with an appropriate SameSite policy and CSRF protection; this requires a reviewed backend contract change. Do not assume the current JSON-token API already implements cookies. Clear authentication state on confirmed revocation or expiry, while distinguishing infrastructure failures from authentication failures.

The backend remains responsible for authorization. React route guards are for navigation and user experience, not a security boundary.

## 7. Verification evidence

The development conversation reported passing manual tests for login, token rotation, reuse detection, session isolation, logout, expiration limits, transaction rollback and recovery, and access-token rejection after logout, compromise and absolute session expiry.

The concurrent refresh test returned one success and one rejection, with session revocation. This confirms the observed outcome, not that database lock waiting was conclusively exercised. Dedicated contention tests remain necessary.

The latest reported build, existing unit tests and Go vet passed on 2026-12-01. No fresh tests or repository audit were performed to create this record. Refer to the [feature documentation](../features/authentication.md) for scenario-level results.

## 8. Pending improvements and review triggers

- Expand automated authentication tests, including login transaction failure, reuse revocation failure, actual lock contention and refresh/logout concurrency.
- Add authentication rate limiting, RBAC and resource ownership checks, password recovery and identity verification.
- Validate duration settings at startup, review expiry boundary behaviour and consider capping access JWT expiry at the session deadline.
- Review old-token logout policy and session ownership consistency, expired-token retention and cleanup, and account deactivation behaviour.
- Review credential lookup error handling, trusted proxies, CORS, HTTPS, secret rotation and client token storage.
- Use new forward migrations for deployed databases; never reset a production database to apply a schema change.
- Revisit database lookup performance after measuring actual load. If using Redis or multiple services later, preserve revocation guarantees and define failure behaviour.

## 9. Maintaining this decision record

This ADR explains why the design was chosen, not every line of implementation. Keep API contracts, file paths and test results in the feature document. Update PROJECT_STATE.md as work progresses. If a future design replaces this one, add a new numbered ADR, link it here and mark this decision as superseded rather than silently rewriting the original reasoning.
