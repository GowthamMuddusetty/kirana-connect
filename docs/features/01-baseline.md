# Part 01 — Verify current code and save a clean baseline

Date: 2026-12-02
Last updated: 2026-12-03

Status: merged via PR #18; closed for progression with documented limitations. Functional verification passed; isolated database regression deferred to Part 02. Individual PR check outcomes, exact commit/merge hashes and final post-package staged review evidence remain unverified. Not a production-readiness certification.

## 1. Goal and scope

Establish a reliable starting point for KiranaConnect, a hyperlocal grocery marketplace. Fix personal grocery lookup, verify ownership and existing REST behavior, reconcile documentation and preserve a reviewable Git baseline before marketplace development. No new business feature or React UI was added.

## 2. Changes by file

| File | Change |
|---|---|
| `internal/repo/grocery_list/repository.go` | Explicit SELECT columns in GetByID, UUID conversion in MySQL, direct model scan, distinguish missing rows from other database errors. |
| `internal/repo/grocery_list/repository_test.go` | Expect exact SQL, use UUID strings in mock rows, assert both returned IDs and item name, simulate missing row. |
| `Readme.md` | Compose setup, database connection, JWT secret generation, local Swagger instructions, documentation links; disabled GraphQL clarified and old examples removed. |
| `docs/PROJECT_AUDIT.md` | Preserve dated historical audit (whitespace cleanup only after audit). |
| `docs/ROADMAP.md` | V3.0 sequential plan; Part 01 checked off with documented deferrals. |
| `docs/PROJECT_STATE.md` | Current architecture, evidence, risks, Git state and next action; historical auth evidence retained. |
| `docs/database-schema.md` | Reconcile observed migration versions with audit; no SQL changes. |
| `docs/dependency-map.md` | Record lookup correction and precise runtime test sequence. |
| `docs/features/authentication.md` | Update response examples to current envelopes and record new limited runtime evidence. |
| `docs/features/openapi-swagger.md` | Record validation, route parity, live UI, selected API tests and outstanding checks. |
| `docs/decisions/001-session-authentication.md` | Existing ADR retained. |
| `docs/features/01-baseline.md` | This verification report. |

### SQL correctness and ownership

The reviewed query is:

```sql
SELECT BIN_TO_UUID(id), item_name, quantity,
       category, added_date, price, BIN_TO_UUID(user_id)
FROM grocery_list
WHERE id = UUID_TO_BIN(?) AND user_id = UUID_TO_BIN(?)
```

Scan order is ID (string), ItemName (string), Quantity (int), Category (string), AddedDate (time.Time), Price (int), UserID (string). DSN uses parseTime=true. Parameterized conditions scope lookup to the authenticated owner. sql.ErrNoRows maps to ErrGroceryItemNotFound; other errors are wrapped. The existing dbFields argument is retained for compatibility; removal is deferred. The mock's empty result does not itself prove cross-user protection; live User B testing supplies that evidence. Nullable added_date remains a potential scan risk.

## 3. Architecture and decisions

Go/Gin layered monolith with handler/service/repository separation, dependency injection, database/sql transaction manager, MySQL 8, Docker Compose and GitHub Actions. JWT access tokens and per-login sessions with hashed opaque refresh tokens remain in place. Keep REST as the active API; GraphQL startup stays disabled. No new architecture decision requiring an ADR. No React change; Swagger and cURL used for runtime checks.

## 4. Database and migrations

No migration or schema changes in Part 01. Audit inspected eight tables: users, customers, vendors, shops, grocery_list, sessions, refresh_tokens and schema_migrations. UUIDs are BINARY(16); refresh hashes BINARY(32). Applied versions 001–007 observed in development DB during audit; reused historical versions 001–004 remain an upgrade risk. Do not infer that other DBs are safe. Tests created two dedicated dummy accounts, sessions and a grocery item in the existing development database; test rows remain. Both test refresh tokens were logged out. No destructive reset or cleanup was performed. Isolated database acceptance criterion was not met; developer chose existing dev DB testing. Developer requested progression after the merge; isolated regression coverage is deferred to the reproducible test environment in Part 02. This does not satisfy the original isolated-test criterion.

## 5. Current API contracts

Base: `/api/v1`. Success: `message`, optional `data`, optional `meta` (list uses `meta.total_count`). Errors: `error.code`, `error.message`. Protected routes require Bearer access JWT and valid account/session. Refresh/logout accept refresh token in JSON. No registered user-list or user-delete route. No OpenAPI contract change in this part.

| Method and path | Access | Success | Verification scope |
|---|---|---|---|
| POST /auth/register | Public | 201 message | Two test accounts; duplicate returned 500 (known defect) |
| POST /auth/login | Public | 200 tokens in data | Both test accounts |
| POST /auth/refresh | Public | 200 rotated tokens in data | Existing historical evidence; not newly exercised |
| POST /auth/logout | Public | 200 message | Both test refresh tokens |
| GET /users/me | Bearer | 200 profile data | User B revoked session rejected with 401 |
| PATCH /users/me | Bearer | 200 message | Existing tests; no new runtime check |
| POST /groceries | Bearer | 201 message | Real MySQL create |
| GET /groceries | Bearer | 200 array and meta.total_count | Real MySQL list |
| GET /groceries/{id} | Bearer | 200 item | Real MySQL lookup; missing/other owner 404; invalid UUID 400 |
| PATCH /groceries/{id} | Bearer | 200 message | Existing tests; no new runtime check |
| DELETE /groceries/{id} | Bearer | 200 message | Existing tests; no new runtime check |

All 11 operations match OpenAPI route parity tests. Full runtime contract testing is not claimed.

## 6. Evidence and test results

Results below are based on shared command outputs/API results and the dated audit, not a new execution by this report generator.

| Command or check | Result |
|---|---|
| `go test -count=1 -v ./internal/repo/grocery_list` | Passed all five test groups |
| `go build ./...` | Passed |
| `go test -count=1 ./...` | Passed; DTO, handlers, user/grocery repositories and services, Swagger UI packages |
| `go vet ./...` | Passed |
| `git diff --check` | Passed for tracked changes; untracked docs not covered |
| `git diff --cached --check` | Initially failed on doc whitespace; passed after cleanup and README restage |
| OpenAPI 3.0.3 validator | Passed in audit; not rerun here |
| Swagger route parity | Passed in uncached suite |
| Swagger UI and YAML GET | Both 200 in local runtime |
| `git fetch origin` | Main and origin/main confirmed at a7b58c4, PR #17 |
| `git ls-files .env` | No output; file not tracked in current index |
| Preliminary documentation secret pattern check | No matches; not comprehensive |
| Previous CI run | Developer confirmed pass; no independent CI inspection |
| Part 01 PR CI | PR #18 shows four checks; individual outcomes not supplied |

### Real MySQL regression sequence

| Scenario | Expected | Observed |
|---|---|---|
| Create Test Milk (quantity 2, category Dairy, price 60) | 201 | 201 |
| List own groceries | 200, correct item and count | 200, correct item, total_count 1 |
| Get own item | 200, correct fields and UUIDs | Initially 500 on old container image; 200 after rebuild |
| Missing valid UUID | 404 | 404 GROCERY_NOT_FOUND |
| Invalid UUID (abc123) | 400 | 400 INVALID_REQUEST via cURL (Swagger client blocked invalid input) |
| User B gets User A's item | 404 | 404 GROCERY_NOT_FOUND |

Rebuild command used: `docker compose up -d --build --force-recreate --no-deps app`. Initial error was a scan-order mismatch (item_name into integer); corrected runtime returned proper fields. Create/list passed before the rebuild and were not rerun afterward; the remaining four successful lookup cases were on rebuilt image. Six scenarios passed across the sequence, not a single fresh-image isolated test run.

Additional runtime evidence: both dummy registrations and logins succeeded; both logouts returned 200. User B's protected profile request after logout returned 401 INVALID_SESSION. User A's rejection was not separately verified. Historical refresh/rollback/concurrency tests were not repeated. Hoppscotch import not retested. No load, race-detector or deterministic MySQL lock contention test run in this part.

## 7. Known risks and follow-up

- Part 02: historical migration version reuse, no checksum/locking/crash recovery proof; fresh and historical DB upgrades unverified. Add reproducible isolated test setup; repeat all six grocery scenarios against a fresh image there.
- Part 02: historical tracked .env, missing .dockerignore and build-context exposure risk; review privately and rotate exposed credentials. Current ignored .env and preliminary scan do not prove history is safe.
- Part 03: duplicate registration returns 500, no-op update false errors, bcrypt byte limit, timestamp timezone, price unit, nullable added_date and unused query argument review.
- Part 04: dedicated JWT, middleware, session/refresh repository and deterministic real-DB concurrency/rollback tests; historical results are not automated evidence.
- Part 05 onward: rate limiting, browser security, permissions, marketplace features, operations and deployment remain pending.
- Test accounts/items remain in dev DB. Do not remove unrelated rows; targeted cleanup only with explicit approval. Do not publish raw credentials or tokens. If any real secret was exposed, rotate it.

## 8. Git status and operational notes

Verified pre-Part 01 base: main and origin/main at `a7b58c4` after fetch (merge PR #17). GitHub screenshot on 2026-12-02 confirms PR #18 merged one commit from `feature/01-baseline-verification` into `main`, with 12 changed files and four checks displayed. Developer reports switching to main and pulling successfully. Exact commit/merge hashes and individual check outcomes not supplied; record from Git and PR Checks when available. Earlier staged review and whitespace check passed after cleanup; final post-package staged review not separately evidenced (PR checklist remained unchecked). Do not stage .env or other secret files. README verification section restoration and baseline report link were requested but not independently confirmed in the merged file; check during documentation review.

Rollback: no schema change to reverse. Before merge, correct the feature branch using a reviewed follow-up change. After merge, use a reviewed revert PR if needed; reverting the lookup fix may restore the known lookup error. Rebuild the app after source changes. Do not delete database volumes or rewrite shared history as a shortcut.

## 9. Acceptance and next action

- [x] Review lookup SQL, scan types, owner filtering and mock.
- [x] Real MySQL grocery cases passed across verification sequence.
- [x] Build, uncached tests, vet, OpenAPI and staged whitespace checks passed for the then-reviewed changes.
- [x] Main and origin/main fetched and checked; GraphQL disabled.
- [x] Isolated database deviation documented and deferred to Part 02 for progression, following developer request.
- [x] Commit and merge confirmed by PR #18 screenshot; main checkout and pull developer-reported.
- [ ] Verify individual PR #18 CI outcomes, exact commit/merge hashes and final post-package staged review evidence; do not claim these passed without evidence.

Next: Part 02 — Safe migrations and reproducible local environments. Provide ROADMAP.md, PROJECT_STATE.md, this report, database-schema.md, dependency-map.md, features/authentication.md, features/openapi-swagger.md and PROJECT_AUDIT.md (migration history). Use Part 02 Prompt 1. Part 01 is closed for progression with documented deferrals; confirm outstanding Git evidence and run isolated grocery regression once the Part 02 test environment is ready. No new ADR needed.
